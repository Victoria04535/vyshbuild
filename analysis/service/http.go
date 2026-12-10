package analysis

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"

	"vyshbuild/internal/domain"
	"vyshbuild/internal/httpx"
)

type StoreClient struct {
	client *httpx.Client
}

func NewStoreClient(client *httpx.Client) *StoreClient {
	return &StoreClient{client: client}
}

func (s *StoreClient) Submission(ctx context.Context, id string) (domain.Submission, error) {
	response, err := s.client.Call(ctx, http.MethodGet, "/submissions/"+id, "", nil)
	if err != nil {
		return domain.Submission{}, err
	}
	return httpx.Decode[domain.Submission](response)
}

func (s *StoreClient) Size(ctx context.Context, id string) (int64, error) {
	response, err := s.client.Call(ctx, http.MethodGet, "/artifacts/"+id, "", nil)
	return int64(len(response.Body)), err
}

func (s *StoreClient) Submissions(ctx context.Context, assignmentID string) ([]domain.Submission, error) {
	query := url.Values{"assignment_id": {assignmentID}}
	response, err := s.client.Call(ctx, http.MethodGet, "/submissions?"+query.Encode(), "", nil)
	if err != nil {
		return nil, err
	}
	return httpx.Decode[[]domain.Submission](response)
}

func Handler(service *Service) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /reports", func(w http.ResponseWriter, r *http.Request) {
		var request domain.AnalyzeRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil || !domain.ValidID(request.SubmissionID) {
			httpx.Reject(w, http.StatusBadRequest, "Invalid submission_id")
			return
		}
		report, err := service.Analyze(r.Context(), request.SubmissionID)
		if err != nil {
			httpx.Fail(w, err)
			return
		}
		httpx.Write(w, http.StatusCreated, report)
	})
	mux.HandleFunc("GET /reports/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if !domain.ValidID(id) {
			httpx.Reject(w, http.StatusBadRequest, "Invalid id")
			return
		}
		report, err := service.Report(id)
		if errors.Is(err, os.ErrNotExist) {
			httpx.Reject(w, http.StatusNotFound, "Report not found")
			return
		}
		if err != nil {
			httpx.Fail(w, err)
			return
		}
		httpx.Write(w, http.StatusOK, report)
	})
	mux.HandleFunc("GET /assignments/{assignment_id}/reports", func(w http.ResponseWriter, r *http.Request) {
		assignmentID := r.PathValue("assignment_id")
		if !domain.ValidAssignmentID(assignmentID) {
			httpx.Reject(w, http.StatusBadRequest, "Invalid assignment_id")
			return
		}
		summary, err := service.Summary(r.Context(), assignmentID)
		if err != nil {
			httpx.Fail(w, err)
			return
		}
		httpx.Write(w, http.StatusOK, summary)
	})
	return mux
}
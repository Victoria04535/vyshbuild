package gateway

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/url"

	"vyshbuild/internal/domain"
	"vyshbuild/internal/httpx"
)

type Gateway struct {
	store    *httpx.Client
	analysis *httpx.Client
}

func New(store, analysis *httpx.Client) *Gateway {
	return &Gateway{store: store, analysis: analysis}
}

func (g *Gateway) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /submissions", g.submit)
	mux.HandleFunc("GET /artifacts/{id}", func(w http.ResponseWriter, r *http.Request) {
		g.forward(w, r, g.store, "/artifacts/"+url.PathEscape(r.PathValue("id")))
	})
	mux.HandleFunc("GET /reports/{id}", func(w http.ResponseWriter, r *http.Request) {
		g.forward(w, r, g.analysis, "/reports/"+url.PathEscape(r.PathValue("id")))
	})
	mux.HandleFunc("GET /reports/{id}/view", g.reportView)
	mux.HandleFunc("GET /assignments/{assignment_id}/reports", func(w http.ResponseWriter, r *http.Request) {
		assignmentID := r.PathValue("assignment_id")
		if !domain.ValidAssignmentID(assignmentID) {
			httpx.Reject(w, http.StatusBadRequest, "Invalid assignment_id")
			return
		}
		path := "/assignments/" + assignmentID + "/reports"
		g.forward(w, r, g.analysis, path)
	})
	return mux
}

func (g *Gateway) submit(w http.ResponseWriter, r *http.Request) {
	response, err := g.store.Call(r.Context(), http.MethodPost, "/submissions", r.Header.Get("Content-Type"), r.Body)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	submission, err := httpx.Decode[domain.Submission](response)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	data, err := json.Marshal(domain.AnalyzeRequest{SubmissionID: submission.ID})
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	response, err = g.analysis.Call(r.Context(), http.MethodPost, "/reports", "application/json", bytes.NewReader(data))
	if err != nil {
		failure := httpx.PublicError(err)
		failure.SubmissionID = submission.ID
		httpx.Write(w, failure.Code, failure)
		return
	}
	g.respond(w, response)
}

func (g *Gateway) forward(w http.ResponseWriter, r *http.Request, client *httpx.Client, path string) {
	response, err := client.Call(r.Context(), http.MethodGet, path, "", nil)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	g.respond(w, response)
}

func (g *Gateway) respond(w http.ResponseWriter, response httpx.Response) {
	w.Header().Set("Content-Type", response.Header.Get("Content-Type"))
	if disposition := response.Header.Get("Content-Disposition"); disposition != "" {
		w.Header().Set("Content-Disposition", disposition)
	}
	w.WriteHeader(response.Status)
	w.Write(response.Body)
}
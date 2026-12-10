package analysis

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"vyshbuild/internal/domain"
)

type fakeArtifacts struct {
	submission domain.Submission
	size       int64
	err        error
}

func (f fakeArtifacts) Submission(_ context.Context, id string) (domain.Submission, error) {
	if id != f.submission.ID {
		return domain.Submission{}, errors.New("unexpected submission ID")
	}
	return f.submission, f.err
}

func (f fakeArtifacts) Size(_ context.Context, id string) (int64, error) {
	if id != f.submission.ID {
		return 0, errors.New("unexpected artifact ID")
	}
	return f.size, nil
}

func (f fakeArtifacts) Submissions(context.Context, string) ([]domain.Submission, error) {
	return []domain.Submission{f.submission}, nil
}

type fakeReports struct {
	id     string
	report domain.Report
}

func (f *fakeReports) Save(id string, report domain.Report) error {
	f.id, f.report = id, report
	return nil
}

func (f *fakeReports) Get(string) (domain.Report, error) {
	return f.report, nil
}

func TestAnalyzeUsesStoreMetadata(t *testing.T) {
	submission := domain.Submission{
		ID: "0123456789abcdef0123456789abcdef", StudentID: "real-student",
		AssignmentID: "hw-1", Filename: "main.go", SubmittedAt: time.Unix(100, 0).UTC(),
	}
	reports := &fakeReports{}
	service := NewService(fakeArtifacts{submission: submission, size: 10}, reports)

	body := `{"submission_id":"` + submission.ID + `","student_id":"forged","assignment_id":"other","filename":"wrong.go"}`
	request := httptest.NewRequest(http.MethodPost, "/reports", strings.NewReader(body))
	response := httptest.NewRecorder()
	Handler(service).ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body)
	}
	var report domain.Report
	if err := json.Unmarshal(response.Body.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	want := domain.Check(submission, 10)
	if report != want || reports.report != want || reports.id != submission.ID {
		t.Fatalf("report or saved report differs from Store data: %+v / %+v", report, reports.report)
	}
}

func TestAnalyzeDoesNotSaveWhenMetadataUnavailable(t *testing.T) {
	submission := domain.Submission{ID: "0123456789abcdef0123456789abcdef"}
	want := errors.New("Store unavailable")
	reports := &fakeReports{}
	service := NewService(fakeArtifacts{submission: submission, err: want}, reports)

	if _, err := service.Analyze(context.Background(), submission.ID); !errors.Is(err, want) {
		t.Fatalf("error = %v, want %v", err, want)
	}
	if reports.id != "" {
		t.Fatal("report was saved despite missing metadata")
	}
}
package store

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRejectInvalidMetadata(t *testing.T) {
	tests := []struct {
		name         string
		studentID    string
		assignmentID string
		filename     string
		invalidField string
	}{
		{"dot assignment", "student-1", ".", "main.go", "assignment_id"},
		{"long assignment", "student-1", strings.Repeat("a", 129), "main.go", "assignment_id"},
		{"blank student", " ", "hw-1", "main.go", "student_id"},
		{"long student", strings.Repeat("a", 129), "hw-1", "main.go", "student_id"},
		{"long filename", "student-1", "hw-1", strings.Repeat("a", 256), "filename"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var body bytes.Buffer
			form := multipart.NewWriter(&body)
			if err := form.WriteField("student_id", tt.studentID); err != nil {
				t.Fatal(err)
			}
			if err := form.WriteField("assignment_id", tt.assignmentID); err != nil {
				t.Fatal(err)
			}
			if _, err := form.CreateFormFile("file", tt.filename); err != nil {
				t.Fatal(err)
			}
			if err := form.Close(); err != nil {
				t.Fatal(err)
			}

			request := httptest.NewRequest(http.MethodPost, "/submissions", &body)
			request.Header.Set("Content-Type", form.FormDataContentType())
			response := httptest.NewRecorder()

			Handler(nil).ServeHTTP(response, request)
			if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), tt.invalidField) {
				t.Fatalf("status = %d, body = %s", response.Code, response.Body)
			}
		})
	}
}
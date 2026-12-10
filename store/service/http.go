package store

import (
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"strconv"
	"strings"

	"vyshbuild/internal/domain"
	"vyshbuild/internal/httpx"
)

const maxUpload = 32 << 20 

func Handler(repository *Repository) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /submissions", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxUpload)
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				httpx.Reject(w, http.StatusRequestEntityTooLarge, "Upload exceeds 32 MiB")
			} else {
				httpx.Reject(w, http.StatusBadRequest, "Invalid multipart form")
			}
			return
		}
		defer r.MultipartForm.RemoveAll()

		studentID := strings.TrimSpace(r.PostForm.Get("student_id"))
		assignmentID := strings.TrimSpace(r.PostForm.Get("assignment_id"))
		if !domain.ValidStudentID(studentID) {
			httpx.Reject(w, http.StatusBadRequest, "student_id must contain 1 to 128 bytes of valid UTF-8")
			return
		}
		if !domain.ValidAssignmentID(assignmentID) {
			httpx.Reject(w, http.StatusBadRequest, "assignment_id must contain 1 to 128 ASCII letters, digits, hyphens or underscores")
			return
		}
		file, header, err := r.FormFile("file")
		if err != nil {
			httpx.Reject(w, http.StatusBadRequest, "file is required")
			return
		}
		defer file.Close()
		if !domain.ValidFilename(header.Filename) {
			httpx.Reject(w, http.StatusBadRequest, "filename must contain 1 to 255 bytes of valid UTF-8")
			return
		}
		submission, err := repository.Save(studentID, assignmentID, header.Filename, file)
		if err != nil {
			httpx.Fail(w, err)
			return
		}
		httpx.Write(w, http.StatusCreated, submission)
	})
	mux.HandleFunc("GET /artifacts/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if !domain.ValidID(id) {
			httpx.Reject(w, http.StatusBadRequest, "Invalid id")
			return
		}
		submission, file, err := repository.Artifact(id)
		if errors.Is(err, os.ErrNotExist) {
			httpx.Reject(w, http.StatusNotFound, "Artifact not found")
			return
		}
		if err != nil {
			httpx.Fail(w, err)
			return
		}
		defer file.Close()
		info, err := file.Stat()
		if err != nil {
			httpx.Fail(w, err)
			return
		}
		w.Header().Set("Content-Length", strconv.FormatInt(info.Size(), 10))
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": submission.Filename}))
		if _, err := io.Copy(w, file); err != nil {
			log.Print(err)
		}
	})
	mux.HandleFunc("GET /submissions/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if !domain.ValidID(id) {
			httpx.Reject(w, http.StatusBadRequest, "Invalid id")
			return
		}
		submission, err := repository.Submission(id)
		if errors.Is(err, os.ErrNotExist) {
			httpx.Reject(w, http.StatusNotFound, "Submission not found")
			return
		}
		if err != nil {
			httpx.Fail(w, err)
			return
		}
		httpx.Write(w, http.StatusOK, submission)
	})
	mux.HandleFunc("GET /submissions", func(w http.ResponseWriter, r *http.Request) {
		assignmentID := r.URL.Query().Get("assignment_id")
		if !domain.ValidAssignmentID(assignmentID) {
			httpx.Reject(w, http.StatusBadRequest, "Invalid assignment_id")
			return
		}
		submissions, err := repository.Submissions(assignmentID)
		if err != nil {
			httpx.Fail(w, err)
			return
		}
		httpx.Write(w, http.StatusOK, submissions)
	})
	return mux
}
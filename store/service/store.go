package store

import (
	"crypto/rand"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"time"

	"vyshbuild/internal/domain"
	"vyshbuild/internal/storage"
)

type Repository struct {
	artifacts string
	metadata  *storage.JSON[domain.Submission]
}

func NewRepository(dir string) (*Repository, error) {
	artifacts := filepath.Join(dir, "artifacts")
	if err := os.MkdirAll(artifacts, 0755); err != nil {
		return nil, err
	}
	metadata, err := storage.NewJSON[domain.Submission](filepath.Join(dir, "submissions"))
	if err != nil {
		return nil, err
	}
	return &Repository{artifacts: artifacts, metadata: metadata}, nil
}

func (r *Repository) Save(studentID, assignmentID, filename string, source io.Reader) (domain.Submission, error) {
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return domain.Submission{}, err
	}
	submission := domain.Submission{
		ID: hex.EncodeToString(random[:]), StudentID: studentID, AssignmentID: assignmentID,
		Filename: filename, SubmittedAt: time.Now().UTC(),
	}
	path := filepath.Join(r.artifacts, submission.ID)
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return domain.Submission{}, err
	}
	_, err = io.Copy(file, source)
	closeErr := file.Close()
	if err == nil {
		err = closeErr
	}
	if err == nil {
		err = r.metadata.Save(submission.ID, submission)
	}
	if err != nil {
		os.Remove(path)
		return domain.Submission{}, err
	}
	return submission, nil
}

func (r *Repository) Submission(id string) (domain.Submission, error) {
	return r.metadata.Get(id)
}

func (r *Repository) Artifact(id string) (domain.Submission, *os.File, error) {
	submission, err := r.Submission(id)
	if err != nil {
		return submission, nil, err
	}
	file, err := os.Open(filepath.Join(r.artifacts, id))
	return submission, file, err
}

func (r *Repository) Submissions(assignmentID string) ([]domain.Submission, error) {
	all, err := r.metadata.All()
	if err != nil {
		return nil, err
	}
	result := make([]domain.Submission, 0)
	for _, submission := range all {
		if submission.AssignmentID == assignmentID {
			result = append(result, submission)
		}
	}
	return result, nil
}
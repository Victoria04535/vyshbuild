package domain

import (
	"encoding/hex"
	"strings"
	"time"
	"unicode/utf8"
)

type Submission struct {
	ID           string    `json:"id"`
	StudentID    string    `json:"student_id"`
	AssignmentID string    `json:"assignment_id"`
	Filename     string    `json:"filename"`
	SubmittedAt  time.Time `json:"submitted_at"`
}

const (
	Success     = "success"
	Failed      = "failed"
	NotAnalyzed = "not_analyzed"
)

type Report struct {
	Submission
	Status  string `json:"status"`
	Success bool   `json:"success"`
	Details string `json:"details"`
}

func Check(submission Submission, size int64) Report {
	if size == 0 {
		return Report{Submission: submission, Status: Failed, Details: "File is empty"}
	}
	return Report{Submission: submission, Status: Success, Success: true, Details: "File is not empty"}
}

type Summary struct {
	AssignmentID string   `json:"assignment_id"`
	Total        int      `json:"total"`
	Successful   int      `json:"successful"`
	Failed       int      `json:"failed"`
	NotAnalyzed  int      `json:"not_analyzed"`
	Reports      []Report `json:"reports"`
}

func ValidID(id string) bool {
	if len(id) != 32 {
		return false
	}
	_, err := hex.DecodeString(id)
	return err == nil
}

const (
	MaxMetadataIDLength = 128
	MaxFilenameLength   = 255
)

func ValidAssignmentID(id string) bool {
	if len(id) == 0 || len(id) > MaxMetadataIDLength {
		return false
	}
	for _, c := range id {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' ||
			c >= '0' && c <= '9' || c == '-' || c == '_') {
			return false
		}
	}
	return true
}

func ValidStudentID(id string) bool {
	return strings.TrimSpace(id) != "" && len(id) <= MaxMetadataIDLength && utf8.ValidString(id)
}

func ValidFilename(name string) bool {
	return name != "" && len(name) <= MaxFilenameLength && utf8.ValidString(name)
}

type AnalyzeRequest struct {
	SubmissionID string `json:"submission_id"`
}
package domain

import (
	"strings"
	"testing"
)

func TestValidAssignmentID(t *testing.T) {
	tests := []struct {
		name string
		id   string
		want bool
	}{
		{"valid", "HW_1-aZ09", true},
		{"empty", "", false},
		{"dot", ".", false},
		{"dot dot", "..", false},
		{"slash", "hw/1", false},
		{"percent", "hw%2F1", false},
		{"space", "hw 1", false},
		{"non ASCII", "ДЗ-1", false},
		{"control character", "hw\n1", false},
		{"max length", strings.Repeat("a", 128), true},
		{"too long", strings.Repeat("a", 129), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ValidAssignmentID(tt.id); got != tt.want {
				t.Errorf("ValidAssignmentID(%q) = %v, want %v", tt.id, got, tt.want)
			}
		})
	}
}

func TestMetadataLengths(t *testing.T) {
	tests := []struct {
		name  string
		valid func(string) bool
		value string
		want  bool
	}{
		{"empty student", ValidStudentID, "", false},
		{"blank student", ValidStudentID, " \t", false},
		{"unicode student", ValidStudentID, "Студент", true},
		{"student max length", ValidStudentID, strings.Repeat("a", 128), true},
		{"student too long", ValidStudentID, strings.Repeat("a", 129), false},
		{"student unicode too long", ValidStudentID, strings.Repeat("я", 65), false},
		{"student invalid UTF-8", ValidStudentID, "\xff", false},
		{"empty filename", ValidFilename, "", false},
		{"filename max length", ValidFilename, strings.Repeat("a", 255), true},
		{"filename too long", ValidFilename, strings.Repeat("a", 256), false},
		{"filename invalid UTF-8", ValidFilename, "\xff", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.valid(tt.value); got != tt.want {
				t.Errorf("validation = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCheck(t *testing.T) {
	submission := Submission{ID: "test", StudentID: "student-1"}
	for _, tt := range []struct {
		name    string
		size    int64
		status  string
		success bool
	}{
		{"empty", 0, Failed, false},
		{"non-empty", 1, Success, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			report := Check(submission, tt.size)
			if report.Submission != submission || report.Status != tt.status || report.Success != tt.success || report.Details == "" {
				t.Errorf("unexpected report: %+v", report)
			}
		})
	}
}
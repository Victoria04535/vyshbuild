package gateway

import (
	"bytes"
	"strings"
	"testing"

	"vyshbuild/internal/domain"
)

func TestReportTemplate(t *testing.T) {
	for _, tt := range []struct {
		name   string
		size   int64
		status string
	}{
		{"success", 1, "Успешная проверка"},
		{"failed", 0, "Неуспешная проверка"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			submission := domain.Submission{StudentID: "<script>alert(1)</script>", Filename: "main.go"}
			var page bytes.Buffer
			if err := reportTemplate.Execute(&page, domain.Check(submission, tt.size)); err != nil {
				t.Fatal(err)
			}
			html := page.String()
			if !strings.Contains(html, tt.status) || !strings.Contains(html, "main.go") {
				t.Fatal("report data or status missing")
			}
			if strings.Contains(html, "<script>") || !strings.Contains(html, "&lt;script&gt;") {
				t.Fatal("user-provided data was not escaped")
			}
		})
	}
}
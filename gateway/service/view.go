package gateway

import (
	"bytes"
	"html/template"
	"net/http"

	"vyshbuild/internal/domain"
	"vyshbuild/internal/httpx"
)

var reportTemplate = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="ru">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ВышBuild — отчёт</title>
</head>
<body style="font: 16px system-ui, sans-serif; max-width: 640px; margin: 40px auto; padding: 16px; overflow-wrap: anywhere">
<h1>ВышBuild — отчёт</h1>
{{if .Success}}
<h2 style="color: #15803d">Успешная проверка</h2>
{{else}}
<h2 style="color: #b91c1c">Неуспешная проверка</h2>
{{end}}
<p>Статус: {{.Status}}</p>
<p>Студент: {{.StudentID}}</p>
<p>Задание: {{.AssignmentID}}</p>
<p>Файл: {{.Filename}}</p>
<p>Дата сдачи: {{.SubmittedAt.Format "2006-01-02 15:04:05 MST"}}</p>
<p>Детали: {{.Details}}</p>
<p>ID: {{.ID}}</p>
<p><a href="/reports/{{.ID}}">JSON-отчёт</a> · <a href="/artifacts/{{.ID}}">Скачать файл</a></p>
</body>
</html>`))

func (g *Gateway) reportView(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !domain.ValidID(id) {
		httpx.Reject(w, http.StatusBadRequest, "Invalid id")
		return
	}
	response, err := g.analysis.Call(r.Context(), http.MethodGet, "/reports/"+id, "", nil)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	report, err := httpx.Decode[domain.Report](response)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var page bytes.Buffer
	if err := reportTemplate.Execute(&page, report); err != nil {
		httpx.Fail(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(page.Bytes())
}
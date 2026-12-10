package http_test

import (
	"html/template"
	"net/http/httptest"
	"strings"
	"testing"

	render "01.tomorrow-school.ai/git/amadiuly/forum/internal/http"
)

func TestRender(t *testing.T) {
	tmpl := template.Must(template.New("pages").Parse(`{{define "plain"}}Login{{end}}{{define "profile"}}{{.Username}}{{end}}{{define "broken"}}partial output{{.Missing.Field}}{{end}}{{define "error"}}{{.Error}}{{end}}`))
	for _, tc := range []struct {
		name     string
		data     any
		errData  *render.ErrorData
		status   int
		expected string
	}{
		{"plain", nil, nil, 200, "Login"},
		{"profile", struct{ Username string }{"alice"}, nil, 200, "alice"},
		{"broken", struct{ Username string }{"alice"}, nil, 500, "Internal Server Error\n"},
		{"absent", nil, nil, 500, "Internal Server Error\n"},
		{"plain", nil, &render.ErrorData{Error: "Not found", StatusCode: "404"}, 404, "Not found"},
	} {
		t.Run(tc.name+tc.expected, func(t *testing.T) {
			w := httptest.NewRecorder()
			render.Render(w, tc.name, tc.data, tc.errData, tmpl)
			if w.Code != tc.status || w.Body.String() != tc.expected {
				t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
			}
			if tc.status == 200 && !strings.HasPrefix(w.Header().Get("Content-Type"), "text/html") {
				t.Fatal("missing HTML content type")
			}
		})
	}
}

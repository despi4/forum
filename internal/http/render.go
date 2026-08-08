package http

import (
	"html/template"
	"net/http"
	"strconv"

	"01.tomorrow-school.ai/git/amadiuly/forum/internal/domain/post"
)

type ErrorData struct {
	Title      string
	Error      string
	StatusCode string
}

type HomePageData struct {
	Posts           []post.Post
	IsAuthenticated map[string]any
}

func Render(w http.ResponseWriter, name string, data *HomePageData, errData *ErrorData, tmpl *template.Template) {
	if errData != nil {
		tmpl.ExecuteTemplate(w, "error", errData)
		return
	}

	if data.IsAuthenticated != nil && data != nil {
		tmpl.ExecuteTemplate(w, name, data)
		return
	}

	err := tmpl.ExecuteTemplate(w, name, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)

		code := strconv.Itoa(http.StatusInternalServerError)

		data := ErrorData{
			Title:      "Error " + code,
			Error:      "Internal Server Error",
			StatusCode: code,
		}

		tmpl.ExecuteTemplate(w, "error", data)
	}

	w.WriteHeader(200)
}

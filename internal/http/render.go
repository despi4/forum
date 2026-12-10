package http

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"strconv"
)

type ErrorData struct {
	Title      string
	Error      string
	StatusCode string
}

// Render buffers the page so template failures never send a partial success response.
func Render(w http.ResponseWriter, name string, data any, errData *ErrorData, tmpl *template.Template) {
	status := http.StatusOK
	if errData != nil {
		name, data = "error", errData
		status, _ = strconv.Atoi(errData.StatusCode)
		if status < 400 || status > 599 {
			status = http.StatusInternalServerError
		}
	}
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, name, data); err != nil {
		log.Printf("render %s: %v", name, err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}

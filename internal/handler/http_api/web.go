package http_api

import (
	"embed"
	"html/template"
	"net/http"

	"github.com/BlVladimir/GolangCourse/internal/domain"
)

//go:embed templates/*.html
var templatesFS embed.FS

var (
	searchTmpl  = template.Must(template.ParseFS(templatesFS, "templates/search.html"))
	resultsTmpl = template.Must(template.ParseFS(templatesFS, "templates/results.html"))
)

func (h *Handler) SearchPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := searchTmpl.Execute(w, nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) ResultsPage(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")

	var movies []domain.Movie
	var errMsg string
	if query == "" {
		errMsg = "Введите поисковый запрос"
	} else {
		var err error
		movies, err = h.services.SearchMovies(r.Context(), query)
		if err != nil {
			errMsg = "Ошибка поиска: " + err.Error()
		}
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	data := struct {
		Query  string
		Movies []domain.Movie
		Error  string
	}{Query: query, Movies: movies, Error: errMsg}

	if err := resultsTmpl.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

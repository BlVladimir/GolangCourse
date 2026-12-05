package http_api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/BlVladimir/GolangCourse/internal/domain"
)

var sampleMovies = []domain.Movie{
	{ID: 1, Title: "Solaris", Year: 1972, Director: "Tarkovsky"},
	{ID: 2, Title: "Godzilla", Year: 1998, Director: "Emmerich"},
}

func checkErrorBody(t *testing.T, w *httptest.ResponseRecorder, substr string) {
	t.Helper()
	var er ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &er); err != nil {
		t.Fatalf("error body not JSON: %v, body=%s", err, w.Body.String())
	}
	if !strings.Contains(er.Error, substr) {
		t.Errorf("error %q does not contain %q", er.Error, substr)
	}
}

func checkContentType(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	if ct := w.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("Content-Type: got %q", ct)
	}
}

func TestHandlerLoadMovies(t *testing.T) {
	tests := []struct {
		name       string
		url        string
		svc        *fakeMovieService
		wantStatus int
		wantLen    int
		wantErrSub string
	}{
		{
			name: "success",
			url:  "/load-movies?from=1&to=2",
			svc: &fakeMovieService{
				LoadMoviesFunc: func(ctx context.Context, from, to int) ([]domain.Movie, error) {
					return sampleMovies, nil
				},
			},
			wantStatus: http.StatusOK,
			wantLen:    2,
		},
		{
			name: "success empty slice",
			url:  "/load-movies?from=5&to=5",
			svc: &fakeMovieService{
				LoadMoviesFunc: func(ctx context.Context, from, to int) ([]domain.Movie, error) {
					return []domain.Movie{}, nil
				},
			},
			wantStatus: http.StatusOK,
			wantLen:    0,
		},
		{
			name:       "missing from",
			url:        "/load-movies?to=2",
			svc:        &fakeMovieService{},
			wantStatus: http.StatusBadRequest,
			wantErrSub: "from",
		},
		{
			name:       "missing to",
			url:        "/load-movies?from=1",
			svc:        &fakeMovieService{},
			wantStatus: http.StatusBadRequest,
			wantErrSub: "to",
		},
		{
			name:       "non-numeric from",
			url:        "/load-movies?from=abc&to=2",
			svc:        &fakeMovieService{},
			wantStatus: http.StatusBadRequest,
			wantErrSub: "from",
		},
		{
			name:       "non-numeric to",
			url:        "/load-movies?from=1&to=xyz",
			svc:        &fakeMovieService{},
			wantStatus: http.StatusBadRequest,
			wantErrSub: "to",
		},
		{
			name: "service: invalid range → 400",
			url:  "/load-movies?from=1&to=2",
			svc: &fakeMovieService{
				LoadMoviesFunc: func(ctx context.Context, from, to int) ([]domain.Movie, error) {
					return nil, errors.Join(domain.ErrInvalidRange, errors.New("bad range"))
				},
			},
			wantStatus: http.StatusBadRequest,
			wantErrSub: "bad range",
		},
		{
			name: "service: upstream → 502",
			url:  "/load-movies?from=1&to=2",
			svc: &fakeMovieService{
				LoadMoviesFunc: func(ctx context.Context, from, to int) ([]domain.Movie, error) {
					return nil, domain.ErrUpstream
				},
			},
			wantStatus: http.StatusBadGateway,
			wantErrSub: "upstream",
		},
		{
			name: "service: generic error → 500",
			url:  "/load-movies?from=1&to=2",
			svc: &fakeMovieService{
				LoadMoviesFunc: func(ctx context.Context, from, to int) ([]domain.Movie, error) {
					return nil, errors.New("db down")
				},
			},
			wantStatus: http.StatusInternalServerError,
			wantErrSub: "internal error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := New(tt.svc)
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, tt.url, nil)
			h.LoadMovies(w, req)

			if w.Code != tt.wantStatus {
				t.Fatalf("status: got %d, want %d, body=%s", w.Code, tt.wantStatus, w.Body.String())
			}
			checkContentType(t, w)

			if tt.wantErrSub != "" {
				checkErrorBody(t, w, tt.wantErrSub)
				return
			}
			var got []movieDTO
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatalf("unmarshal: %v, body=%s", err, w.Body.String())
			}
			if len(got) != tt.wantLen {
				t.Fatalf("len: got %d, want %d", len(got), tt.wantLen)
			}
			if tt.wantLen > 0 && got[0].Title != "Solaris" {
				t.Errorf("got[0].Title: %q", got[0].Title)
			}
		})
	}
}

func TestHandlerGetLastMovie(t *testing.T) {
	tests := []struct {
		name       string
		svc        *fakeMovieService
		wantStatus int
		wantID     int
		wantErrSub string
	}{
		{
			name: "success",
			svc: &fakeMovieService{
				GetLastMovieFunc: func(ctx context.Context) (domain.Movie, error) {
					return domain.Movie{
						ID: 42, Title: "Solaris", Year: 1972, Director: "Tarkovsky",
						Genre: ptrStr("Sci-Fi"), Ratings: ptrF64(8.5),
					}, nil
				},
			},
			wantStatus: http.StatusOK,
			wantID:     42,
		},
		{
			name: "not found → 404",
			svc: &fakeMovieService{
				GetLastMovieFunc: func(ctx context.Context) (domain.Movie, error) {
					return domain.Movie{}, domain.ErrNotFound
				},
			},
			wantStatus: http.StatusNotFound,
			wantErrSub: "not found",
		},
		{
			name: "generic error → 500",
			svc: &fakeMovieService{
				GetLastMovieFunc: func(ctx context.Context) (domain.Movie, error) {
					return domain.Movie{}, errors.New("db down")
				},
			},
			wantStatus: http.StatusInternalServerError,
			wantErrSub: "internal error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := New(tt.svc)
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/last-movie", nil)
			h.GetLastMovie(w, req)

			if w.Code != tt.wantStatus {
				t.Fatalf("status: got %d, want %d, body=%s", w.Code, tt.wantStatus, w.Body.String())
			}
			checkContentType(t, w)

			if tt.wantErrSub != "" {
				checkErrorBody(t, w, tt.wantErrSub)
				return
			}
			var got movieDTO
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatalf("unmarshal: %v, body=%s", err, w.Body.String())
			}
			if got.ID != tt.wantID {
				t.Errorf("id: got %d, want %d", got.ID, tt.wantID)
			}
			if got.Genre == nil || *got.Genre != "Sci-Fi" {
				t.Errorf("genre: got %v", got.Genre)
			}
			if got.Ratings == nil || *got.Ratings != 8.5 {
				t.Errorf("ratings: got %v", got.Ratings)
			}
		})
	}
}
func TestHandlerSearchMovies(t *testing.T) {
	tests := []struct {
		name       string
		url        string
		svc        *fakeMovieService
		wantStatus int
		wantLen    int
		wantErrSub string
	}{
		{
			name: "success",
			url:  "/search?q=solaris",
			svc: &fakeMovieService{
				SearchMoviesFunc: func(ctx context.Context, query string) ([]domain.Movie, error) {
					if query != "solaris" {
						t.Errorf("query: got %q", query)
					}
					return sampleMovies[:1], nil
				},
			},
			wantStatus: http.StatusOK,
			wantLen:    1,
		},
		{
			name:       "empty q → 400",
			url:        "/search?q=",
			svc:        &fakeMovieService{},
			wantStatus: http.StatusBadRequest,
			wantErrSub: "q",
		},
		{
			name:       "no q param → 400",
			url:        "/search",
			svc:        &fakeMovieService{},
			wantStatus: http.StatusBadRequest,
			wantErrSub: "q",
		},
		{
			name:       "whitespace q → 400",
			url:        "/search?q=+++",
			svc:        &fakeMovieService{},
			wantStatus: http.StatusBadRequest,
			wantErrSub: "q",
		},
		{
			name: "service: invalid search → 400",
			url:  "/search?q=x",
			svc: &fakeMovieService{
				SearchMoviesFunc: func(ctx context.Context, query string) ([]domain.Movie, error) {
					return nil, domain.ErrInvalidSearchQuery
				},
			},
			wantStatus: http.StatusBadRequest,
			wantErrSub: "invalid search query",
		},
		{
			name: "service: generic → 500",
			url:  "/search?q=x",
			svc: &fakeMovieService{
				SearchMoviesFunc: func(ctx context.Context, query string) ([]domain.Movie, error) {
					return nil, errors.New("redis down")
				},
			},
			wantStatus: http.StatusInternalServerError,
			wantErrSub: "internal error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := New(tt.svc)
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, tt.url, nil)
			h.SearchMovies(w, req)

			if w.Code != tt.wantStatus {
				t.Fatalf("status: got %d, want %d, body=%s", w.Code, tt.wantStatus, w.Body.String())
			}
			checkContentType(t, w)

			if tt.wantErrSub != "" {
				checkErrorBody(t, w, tt.wantErrSub)
				return
			}
			var got []movieDTO
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatalf("unmarshal: %v, body=%s", err, w.Body.String())
			}
			if len(got) != tt.wantLen {
				t.Fatalf("len: got %d, want %d", len(got), tt.wantLen)
			}
		})
	}
}

func TestParseIntQuery(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		key     string
		want    int
		wantErr string
	}{
		{"ok", "/?from=5", "from", 5, ""},
		{"negative ok", "/?from=-3", "from", -3, ""},
		{"missing", "/", "from", 0, "required"},
		{"non-numeric", "/?from=abc", "from", 0, "integer"},
		{"float", "/?from=1.5", "from", 0, "integer"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.url, nil)
			got, err := parseIntQuery(req, tt.key)

			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tt.wantErr)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("error %q does not contain %q", err.Error(), tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

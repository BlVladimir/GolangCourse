package filmstand

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/BlVladimir/GolangCourse/internal/config"
	"github.com/BlVladimir/GolangCourse/internal/domain"
)

func newTestClient(baseURL string, timeout time.Duration) *Client {
	return &Client{
		baseURL: baseURL,
		client:  &http.Client{},
		timeout: timeout,
	}
}

func TestClient_GetMovie(t *testing.T) {
	t.Run("success: all fields", func(t *testing.T) {
		t.Parallel()
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{
				"id":42,"title":"Solaris","year":1972,"director":"Tarkovsky",
				"genre":"Sci-Fi","duration_minutes":167,"wikidata_id":"Q29658",
				"poster_image_url":"https://example.com/p.jpg","ratings":8.5
			}`)
		}))
		defer server.Close()

		c := newTestClient(server.URL, 5*time.Second)
		got, err := c.GetMovie(context.Background(), 42)
		if err != nil {
			t.Fatalf("unexpected: %v", err)
		}
		if got.ID != 42 || got.Title != "Solaris" || got.Year != 1972 || got.Director != "Tarkovsky" {
			t.Errorf("base fields: %+v", got)
		}
		if got.Genre == nil || *got.Genre != "Sci-Fi" {
			t.Errorf("genre: %v", got.Genre)
		}
		if got.DurationMinutes == nil || *got.DurationMinutes != 167 {
			t.Errorf("duration: %v", got.DurationMinutes)
		}
		if got.WikidataID == nil || *got.WikidataID != "Q29658" {
			t.Errorf("wikidata: %v", got.WikidataID)
		}
		if got.PosterImageURL == nil || *got.PosterImageURL != "https://example.com/p.jpg" {
			t.Errorf("poster: %v", got.PosterImageURL)
		}
		if got.Ratings == nil || *got.Ratings != 8.5 {
			t.Errorf("ratings: %v", got.Ratings)
		}
	})

	t.Run("success: only base fields (extras absent)", func(t *testing.T) {
		t.Parallel()
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `{"id":1,"title":"X","year":2000,"director":"Y"}`)
		}))
		defer server.Close()

		c := newTestClient(server.URL, 5*time.Second)
		got, err := c.GetMovie(context.Background(), 1)
		if err != nil {
			t.Fatalf("unexpected: %v", err)
		}
		if got.ID != 1 {
			t.Errorf("id: %d", got.ID)
		}
		if got.Genre != nil || got.DurationMinutes != nil || got.WikidataID != nil ||
			got.PosterImageURL != nil || got.Ratings != nil {
			t.Errorf("expected nil optional fields, got %+v", got)
		}
	})

	t.Run("success: extras explicit null", func(t *testing.T) {
		t.Parallel()
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `{
				"id":1,"title":"X","year":2000,"director":"Y",
				"genre":null,"duration_minutes":null,"wikidata_id":null,
				"poster_image_url":null,"ratings":null
			}`)
		}))
		defer server.Close()

		c := newTestClient(server.URL, 5*time.Second)
		got, err := c.GetMovie(context.Background(), 1)
		if err != nil {
			t.Fatalf("unexpected: %v", err)
		}
		if got.Genre != nil || got.Ratings != nil {
			t.Errorf("expected nil for explicit null, got %+v", got)
		}
	})

	t.Run("404 → ErrNotFound", func(t *testing.T) {
		t.Parallel()
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		defer server.Close()

		c := newTestClient(server.URL, 5*time.Second)
		_, err := c.GetMovie(context.Background(), 999)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("expected ErrNotFound, got %v", err)
		}
	})

	t.Run("500 → generic error", func(t *testing.T) {
		t.Parallel()
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer server.Close()

		c := newTestClient(server.URL, 5*time.Second)
		_, err := c.GetMovie(context.Background(), 1)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if errors.Is(err, domain.ErrNotFound) {
			t.Errorf("500 must not be ErrNotFound, got %v", err)
		}
		if !strings.Contains(err.Error(), "500") {
			t.Errorf("error %q does not mention 500", err.Error())
		}
	})

	t.Run("429 → generic error", func(t *testing.T) {
		t.Parallel()
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusTooManyRequests)
		}))
		defer server.Close()

		c := newTestClient(server.URL, 5*time.Second)
		_, err := c.GetMovie(context.Background(), 1)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !strings.Contains(err.Error(), "429") {
			t.Errorf("error %q does not mention 429", err.Error())
		}
	})

	t.Run("malformed JSON", func(t *testing.T) {
		t.Parallel()
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `<html>not json</html>`)
		}))
		defer server.Close()

		c := newTestClient(server.URL, 5*time.Second)
		_, err := c.GetMovie(context.Background(), 1)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
	})

	t.Run("timeout", func(t *testing.T) {
		t.Parallel()
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-time.After(500 * time.Millisecond):
			case <-r.Context().Done():
			}
		}))
		defer server.Close()

		c := newTestClient(server.URL, 50*time.Millisecond)
		_, err := c.GetMovie(context.Background(), 1)
		if err == nil {
			t.Fatal("expected timeout error, got nil")
		}
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("expected DeadlineExceeded, got %v", err)
		}
	})

	t.Run("context canceled", func(t *testing.T) {
		t.Parallel()
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `{"id":1}`)
		}))
		defer server.Close()

		c := newTestClient(server.URL, 5*time.Second)
		ctx, cancel := context.WithCancel(context.Background())
		cancel() // отменяем до вызова

		_, err := c.GetMovie(ctx, 1)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !errors.Is(err, context.Canceled) {
			t.Errorf("expected Canceled, got %v", err)
		}
	})

	t.Run("connection refused", func(t *testing.T) {
		t.Parallel()
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
		url := server.URL
		server.Close() // порт закрыт — новые соединения отвергнуты

		c := newTestClient(url, 1*time.Second)
		_, err := c.GetMovie(context.Background(), 1)
		if err == nil {
			t.Fatal("expected connection error, got nil")
		}
	})

	t.Run("URL format: /{id}/info.0.json", func(t *testing.T) {
		t.Parallel()
		var capturedPath string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			capturedPath = r.URL.Path
			fmt.Fprint(w, `{"id":42}`)
		}))
		defer server.Close()

		c := newTestClient(server.URL, 5*time.Second)
		_, _ = c.GetMovie(context.Background(), 42)
		if capturedPath != "/42/info.0.json" {
			t.Errorf("path: got %q, want %q", capturedPath, "/42/info.0.json")
		}
	})

	t.Run("invalid request URL (bad base)", func(t *testing.T) {
		t.Parallel()
		c := newTestClient("http://[::1]:namedport", 5*time.Second)
		_, err := c.GetMovie(context.Background(), 1)
		if err == nil {
			t.Fatal("expected request construction error")
		}
	})
}

func TestNewClient(t *testing.T) {
	cnf := config.Config{
		MovieBaseURL: "http://example.com",
		Timeout:      3 * time.Second,
	}
	c := NewClient(cnf)

	if c == nil {
		t.Fatal("NewClient returned nil")
	}
	if c.baseURL != "http://example.com" {
		t.Errorf("baseURL: %q", c.baseURL)
	}
	if c.timeout != 3*time.Second {
		t.Errorf("timeout: %v", c.timeout)
	}
	if c.client == nil {
		t.Error("http client is nil")
	}
}

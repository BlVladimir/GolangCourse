package grpc_api

import (
	"testing"

	"github.com/BlVladimir/GolangCourse/internal/domain"
)

func TestToProtoFilm(t *testing.T) {
	m := domain.Movie{ID: 42, Title: "Solaris", Year: 1972, Director: "Tarkovsky"}
	got := toProtoFilm(m)

	if got.GetId() != 42 || got.GetTitle() != "Solaris" ||
		got.GetYear() != 1972 || got.GetDirector() != "Tarkovsky" {
		t.Errorf("got %+v", got)
	}
}

func TestToProtoResponse(t *testing.T) {
	t.Run("nil input", func(t *testing.T) {
		got := toProtoResponse(nil)
		if got == nil {
			t.Fatal("nil response")
		}
		if len(got.GetMovies()) != 0 {
			t.Errorf("expected empty, got %v", got.GetMovies())
		}
	})

	t.Run("empty slice", func(t *testing.T) {
		got := toProtoResponse([]domain.Movie{})
		if len(got.GetMovies()) != 0 {
			t.Errorf("expected empty, got %v", got.GetMovies())
		}
	})

	t.Run("multiple", func(t *testing.T) {
		movies := []domain.Movie{
			{ID: 1, Title: "A", Year: 2000, Director: "X"},
			{ID: 2, Title: "B", Year: 2001, Director: "Y"},
		}
		got := toProtoResponse(movies)
		if len(got.GetMovies()) != 2 {
			t.Fatalf("len: %d", len(got.GetMovies()))
		}
		if got.GetMovies()[0].GetId() != 1 || got.GetMovies()[1].GetId() != 2 {
			t.Errorf("ids: %v", got.GetMovies())
		}
	})
}

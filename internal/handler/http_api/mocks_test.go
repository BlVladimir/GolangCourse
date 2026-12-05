package http_api

import (
	"context"

	"github.com/BlVladimir/GolangCourse/internal/domain"
)

type fakeMovieService struct {
	LoadMoviesFunc   func(ctx context.Context, from, to int) ([]domain.Movie, error)
	SearchMoviesFunc func(ctx context.Context, query string) ([]domain.Movie, error)
	GetLastMovieFunc func(ctx context.Context) (domain.Movie, error)
}

func (f *fakeMovieService) LoadMovies(ctx context.Context, from, to int) ([]domain.Movie, error) {
	if f.LoadMoviesFunc == nil {
		panic("fakeMovieService: LoadMoviesFunc not set")
	}
	return f.LoadMoviesFunc(ctx, from, to)
}

func (f *fakeMovieService) SearchMovies(ctx context.Context, query string) ([]domain.Movie, error) {
	if f.SearchMoviesFunc == nil {
		panic("fakeMovieService: SearchMoviesFunc not set")
	}
	return f.SearchMoviesFunc(ctx, query)
}

func (f *fakeMovieService) GetLastMovie(ctx context.Context) (domain.Movie, error) {
	if f.GetLastMovieFunc == nil {
		panic("fakeMovieService: GetLastMovieFunc not set")
	}
	return f.GetLastMovieFunc(ctx)
}

func ptrStr(s string) *string   { return &s }
func ptrInt(i int) *int         { return &i }
func ptrF64(f float64) *float64 { return &f }

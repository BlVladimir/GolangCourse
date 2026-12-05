package grpc_api

import (
	"context"

	"github.com/BlVladimir/GolangCourse/internal/domain"
)

type fakeFilmService struct {
	LoadMoviesFunc   func(ctx context.Context, from, to int) ([]domain.Movie, error)
	GetLastMovieFunc func(ctx context.Context) (domain.Movie, error)
}

func (f *fakeFilmService) LoadMovies(ctx context.Context, from, to int) ([]domain.Movie, error) {
	if f.LoadMoviesFunc == nil {
		panic("fakeFilmService: LoadMoviesFunc not set")
	}
	return f.LoadMoviesFunc(ctx, from, to)
}

func (f *fakeFilmService) GetLastMovie(ctx context.Context) (domain.Movie, error) {
	if f.GetLastMovieFunc == nil {
		panic("fakeFilmService: GetLastMovieFunc not set")
	}
	return f.GetLastMovieFunc(ctx)
}

func ptrStr(s string) *string   { return &s }
func ptrInt(i int) *int         { return &i }
func ptrF64(f float64) *float64 { return &f }

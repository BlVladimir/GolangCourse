package usecase

import (
	"context"
	"fmt"
	"sync"

	"github.com/BlVladimir/GolangCourse/internal/domain"
)

type fakeProvider struct {
	GetMovieFunc func(ctx context.Context, id int) (domain.Movie, error)
}

func (f *fakeProvider) GetMovie(ctx context.Context, id int) (domain.Movie, error) {
	if f.GetMovieFunc == nil {
		panic("fakeProvider: GetMovieFunc not set")
	}
	return f.GetMovieFunc(ctx, id)
}

func standProvider(lastID int) *fakeProvider {
	return &fakeProvider{
		GetMovieFunc: func(ctx context.Context, id int) (domain.Movie, error) {
			if id <= 0 || id > lastID {
				return domain.Movie{}, domain.ErrNotFound
			}
			return domain.Movie{ID: id, Title: fmt.Sprintf("Film %d", id)}, nil
		},
	}
}

type fakeRepository struct {
	GetMovieFunc       func(ctx context.Context, id int) (domain.Movie, error)
	GetMoviesByIDsFunc func(ctx context.Context, ids []int) ([]domain.Movie, error)
	LastMovieFunc      func(ctx context.Context) (domain.Movie, error)
	ExistIDsFunc       func(ctx context.Context) (map[int]struct{}, error)
	UpsertMovieFunc    func(ctx context.Context, movie domain.Movie) error

	mu       sync.Mutex
	upserted []domain.Movie
}

func (f *fakeRepository) GetMovie(ctx context.Context, id int) (domain.Movie, error) {
	if f.GetMovieFunc == nil {
		return domain.Movie{}, domain.ErrNotFound
	}
	return f.GetMovieFunc(ctx, id)
}

func (f *fakeRepository) GetMoviesByIDs(ctx context.Context, ids []int) ([]domain.Movie, error) {
	if f.GetMoviesByIDsFunc == nil {
		panic("fakeRepository: GetMoviesByIDsFunc not set")
	}
	return f.GetMoviesByIDsFunc(ctx, ids)
}

func (f *fakeRepository) LastMovie(ctx context.Context) (domain.Movie, error) {
	if f.LastMovieFunc == nil {
		return domain.Movie{}, domain.ErrNotFound
	}
	return f.LastMovieFunc(ctx)
}

func (f *fakeRepository) ExistIDs(ctx context.Context) (map[int]struct{}, error) {
	if f.ExistIDsFunc == nil {
		return map[int]struct{}{}, nil
	}
	return f.ExistIDsFunc(ctx)
}

func (f *fakeRepository) UpsertMovie(ctx context.Context, m domain.Movie) error {
	f.mu.Lock()
	f.upserted = append(f.upserted, m)
	f.mu.Unlock()
	if f.UpsertMovieFunc != nil {
		return f.UpsertMovieFunc(ctx, m)
	}
	return nil
}

func (f *fakeRepository) upsertedIDs() []int {
	f.mu.Lock()
	defer f.mu.Unlock()
	ids := make([]int, len(f.upserted))
	for i, m := range f.upserted {
		ids[i] = m.ID
	}
	return ids
}

type fakeSearcher struct {
	IndexMovieFunc func(ctx context.Context, movie domain.Movie) error
	SearchFunc     func(ctx context.Context, words []string) ([]int, error)
	ClearFunc      func(ctx context.Context) error
	GetCachedFunc  func(ctx context.Context, query string) ([]domain.Movie, bool, error)
	SetCachedFunc  func(ctx context.Context, query string, movies []domain.Movie) error
}

func (f *fakeSearcher) IndexMovie(ctx context.Context, m domain.Movie) error {
	if f.IndexMovieFunc == nil {
		panic("fakeSearcher: IndexMovieFunc not set")
	}
	return f.IndexMovieFunc(ctx, m)
}

func (f *fakeSearcher) Search(ctx context.Context, words []string) ([]int, error) {
	if f.SearchFunc == nil {
		panic("fakeSearcher: SearchFunc not set")
	}
	return f.SearchFunc(ctx, words)
}

func (f *fakeSearcher) Clear(ctx context.Context) error {
	if f.ClearFunc == nil {
		panic("fakeSearcher: ClearFunc not set")
	}
	return f.ClearFunc(ctx)
}

func (f *fakeSearcher) GetCached(ctx context.Context, q string) ([]domain.Movie, bool, error) {
	if f.GetCachedFunc == nil {
		return nil, false, nil
	}
	return f.GetCachedFunc(ctx, q)
}

func (f *fakeSearcher) SetCached(ctx context.Context, q string, movies []domain.Movie) error {
	if f.SetCachedFunc == nil {
		panic("fakeSearcher: SetCachedFunc not set")
	}
	return f.SetCachedFunc(ctx, q, movies)
}

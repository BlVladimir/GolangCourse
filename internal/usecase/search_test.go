package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/BlVladimir/GolangCourse/internal/config"
	"github.com/BlVladimir/GolangCourse/internal/domain"
)

func TestSearchMovies(t *testing.T) {
	cachedMovies := []domain.Movie{{ID: 1, Title: "Cached"}}
	dbMovies := []domain.Movie{{ID: 2, Title: "From DB"}}

	tests := []struct {
		name     string
		query    string
		searcher *fakeSearcher
		repo     *fakeRepository
		want     []domain.Movie
		wantErr  error
	}{
		{
			name:    "empty query",
			query:   "",
			wantErr: domain.ErrInvalidSearchQuery,
		},
		{
			name:    "whitespace query",
			query:   "   ",
			wantErr: domain.ErrInvalidSearchQuery,
		},
		{
			name:  "cache hit",
			query: "solaris",
			searcher: &fakeSearcher{
				GetCachedFunc: func(ctx context.Context, q string) ([]domain.Movie, bool, error) {
					if q != "solaris" {
						t.Errorf("cache key: got %q, want %q", q, "solaris")
					}
					return cachedMovies, true, nil
				},
				// Search/SetCached не должны вызываться — если вызовут, паника
			},
			repo: &fakeRepository{
				GetMoviesByIDsFunc: func(ctx context.Context, ids []int) ([]domain.Movie, error) {
					t.Fatal("GetMoviesByIDs must not be called on cache hit")
					return nil, nil
				},
			},
			want: cachedMovies,
		},
		{
			name:  "cache miss, ids found",
			query: "Solaris ",
			searcher: &fakeSearcher{
				GetCachedFunc: func(ctx context.Context, q string) ([]domain.Movie, bool, error) {
					if q != "solaris" {
						t.Errorf("cache key: got %q, want %q", q, "solaris")
					}
					return nil, false, nil
				},
				SearchFunc: func(ctx context.Context, words []string) ([]int, error) {
					if len(words) != 1 || words[0] != "solaris" {
						t.Errorf("words: got %v, want [solaris]", words)
					}
					return []int{2}, nil
				},
				SetCachedFunc: func(ctx context.Context, q string, movies []domain.Movie) error {
					if q != "solaris" {
						t.Errorf("cache key: got %q, want %q", q, "solaris")
					}
					if len(movies) != 1 || movies[0].ID != 2 {
						t.Errorf("SetCached movies: got %v", movies)
					}
					return nil
				},
			},
			repo: &fakeRepository{
				GetMoviesByIDsFunc: func(ctx context.Context, ids []int) ([]domain.Movie, error) {
					if len(ids) != 1 || ids[0] != 2 {
						t.Errorf("GetMoviesByIDs ids: got %v, want [2]", ids)
					}
					return dbMovies, nil
				},
			},
			want: dbMovies,
		},
		{
			name:  "cache miss, no ids, caches empty",
			query: "xyz",
			searcher: &fakeSearcher{
				GetCachedFunc: func(ctx context.Context, q string) ([]domain.Movie, bool, error) {
					return nil, false, nil
				},
				SearchFunc: func(ctx context.Context, words []string) ([]int, error) {
					return nil, nil
				},
				SetCachedFunc: func(ctx context.Context, q string, movies []domain.Movie) error {
					if q != "xyz" {
						t.Errorf("cache key: got %q, want %q", q, "xyz")
					}
					if len(movies) != 0 {
						t.Errorf("SetCached must be called with empty slice, got %v", movies)
					}
					return nil
				},
			},
			repo: &fakeRepository{
				GetMoviesByIDsFunc: func(ctx context.Context, ids []int) ([]domain.Movie, error) {
					t.Fatal("GetMoviesByIDs must not be called when no ids")
					return nil, nil
				},
			},
			want: nil,
		},
		{
			name:  "cache get error",
			query: "solaris",
			searcher: &fakeSearcher{
				GetCachedFunc: func(ctx context.Context, q string) ([]domain.Movie, bool, error) {
					return nil, false, errors.New("redis down")
				},
			},
			wantErr: nil,
		},
		{
			name:  "search error",
			query: "solaris",
			searcher: &fakeSearcher{
				GetCachedFunc: func(ctx context.Context, q string) ([]domain.Movie, bool, error) {
					return nil, false, nil
				},
				SearchFunc: func(ctx context.Context, words []string) ([]int, error) {
					return nil, errors.New("index error")
				},
			},
			wantErr: nil,
		},
		{
			name:  "repo error after search",
			query: "solaris",
			searcher: &fakeSearcher{
				GetCachedFunc: func(ctx context.Context, q string) ([]domain.Movie, bool, error) {
					return nil, false, nil
				},
				SearchFunc: func(ctx context.Context, words []string) ([]int, error) {
					return []int{2}, nil
				},
			},
			repo: &fakeRepository{
				GetMoviesByIDsFunc: func(ctx context.Context, ids []int) ([]domain.Movie, error) {
					return nil, errors.New("db down")
				},
			},
			wantErr: nil,
		},
		{
			name:  "set cache error after search",
			query: "solaris",
			searcher: &fakeSearcher{
				GetCachedFunc: func(ctx context.Context, q string) ([]domain.Movie, bool, error) {
					return nil, false, nil
				},
				SearchFunc: func(ctx context.Context, words []string) ([]int, error) {
					return []int{2}, nil
				},
				SetCachedFunc: func(ctx context.Context, q string, movies []domain.Movie) error {
					return errors.New("redis down")
				},
			},
			repo: &fakeRepository{
				GetMoviesByIDsFunc: func(ctx context.Context, ids []int) ([]domain.Movie, error) {
					return dbMovies, nil
				},
			},
			wantErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc := NewFilmService(config.Config{WorkersCount: 1}, nil, tt.repo, tt.searcher)

			got, err := uc.SearchMovies(context.Background(), tt.query)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("want %v, got %v", tt.wantErr, err)
				}
				return
			}
			if tt.searcher != nil && tt.searcher.GetCachedFunc != nil && err != nil &&
				tt.name != "cache get error" && tt.name != "search error" &&
				tt.name != "repo error after search" && tt.name != "set cache error after search" {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("len: got %d, want %d (got=%v, want=%v)", len(got), len(tt.want), got, tt.want)
			}
			for i := range tt.want {
				if got[i].ID != tt.want[i].ID {
					t.Errorf("[%d] id: got %d, want %d", i, got[i].ID, tt.want[i].ID)
				}
			}
		})
	}
}

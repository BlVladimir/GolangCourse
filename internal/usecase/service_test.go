package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/BlVladimir/GolangCourse/internal/config"
	"github.com/BlVladimir/GolangCourse/internal/domain"
)

func TestLoadMovies(t *testing.T) {
	movie := func(id int) domain.Movie { return domain.Movie{ID: id} }

	tests := []struct {
		name       string
		from       int
		to         int
		repo       func(t *testing.T, ids []int) ([]domain.Movie, error)
		want       []domain.Movie
		wantIDs    []int
		wantErr    error
		wantAnyErr bool
	}{
		{
			name: "single movie",
			from: 5, to: 5,
			repo: func(t *testing.T, ids []int) ([]domain.Movie, error) {
				return []domain.Movie{movie(5)}, nil
			},
			want:    []domain.Movie{movie(5)},
			wantIDs: []int{5},
		},
		{
			name: "range 1..3",
			from: 1, to: 3,
			repo: func(t *testing.T, ids []int) ([]domain.Movie, error) {
				return []domain.Movie{movie(1), movie(2), movie(3)}, nil
			},
			want:    []domain.Movie{movie(1), movie(2), movie(3)},
			wantIDs: []int{1, 2, 3},
		},
		{
			name: "invalid: from > to",
			from: 3, to: 1,
			repo: func(t *testing.T, ids []int) ([]domain.Movie, error) {
				t.Fatal("GetMoviesByIDs must not be called for invalid range")
				return nil, nil
			},
			wantErr: domain.ErrInvalidRange,
		},
		{
			name: "invalid: from = 0",
			from: 0, to: 3,
			repo: func(t *testing.T, ids []int) ([]domain.Movie, error) {
				t.Fatal("GetMoviesByIDs must not be called")
				return nil, nil
			},
			wantErr: domain.ErrInvalidRange,
		},
		{
			name: "repo error",
			from: 1, to: 3,
			repo: func(t *testing.T, ids []int) ([]domain.Movie, error) {
				return nil, errors.New("db down")
			},
			wantAnyErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var capturedIDs []int
			repo := &fakeRepository{
				GetMoviesByIDsFunc: func(ctx context.Context, ids []int) ([]domain.Movie, error) {
					capturedIDs = append([]int(nil), ids...)
					return tt.repo(t, ids)
				},
			}
			uc := NewFilmService(config.Config{WorkersCount: 1}, nil, repo, nil)

			got, err := uc.LoadMovies(context.Background(), tt.from, tt.to)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("want error %v, got %v", tt.wantErr, err)
				}
				return
			}

			if tt.wantAnyErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(got) != len(tt.want) {
				t.Fatalf("len mismatch: got %d, want %d", len(got), len(tt.want))
			}
			for i := range tt.want {
				if got[i].ID != tt.want[i].ID {
					t.Errorf("[%d] id: got %d, want %d", i, got[i].ID, tt.want[i].ID)
				}
			}
			if len(capturedIDs) != len(tt.wantIDs) {
				t.Fatalf("GetMoviesByIDs called with %v, want %v", capturedIDs, tt.wantIDs)
			}
			for i := range tt.wantIDs {
				if capturedIDs[i] != tt.wantIDs[i] {
					t.Errorf("id[%d]: got %d, want %d", i, capturedIDs[i], tt.wantIDs[i])
				}
			}
		})
	}
}

func TestGetLastMovie(t *testing.T) {
	tests := []struct {
		name    string
		repo    func(ctx context.Context) (domain.Movie, error)
		want    domain.Movie
		wantErr error
	}{
		{
			name: "success",
			repo: func(ctx context.Context) (domain.Movie, error) {
				return domain.Movie{ID: 42, Title: "Solaris"}, nil
			},
			want: domain.Movie{ID: 42, Title: "Solaris"},
		},
		{
			name: "not found",
			repo: func(ctx context.Context) (domain.Movie, error) {
				return domain.Movie{}, domain.ErrNotFound
			},
			wantErr: domain.ErrNotFound,
		},
		{
			name: "repo error",
			repo: func(ctx context.Context) (domain.Movie, error) {
				return domain.Movie{}, errors.New("db down")
			},
			wantErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepository{LastMovieFunc: tt.repo}
			uc := NewFilmService(config.Config{WorkersCount: 1}, nil, repo, nil)

			got, err := uc.GetLastMovie(context.Background())

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("want %v, got %v", tt.wantErr, err)
				}
				return
			}
			if tt.want.ID == 0 && tt.want.Title == "" {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.ID != tt.want.ID || got.Title != tt.want.Title {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

package postgres

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/BlVladimir/GolangCourse/internal/domain"
)

func TestRepositoryGetMovie(t *testing.T) {
	repo := requireRepo(t)
	ctx := context.Background()

	t.Run("found", func(t *testing.T) {
		truncate(t)
		if err := repo.UpsertMovie(ctx, domain.Movie{
			ID: 1, Title: "Solaris", Year: 1972, Director: "Tarkovsky",
		}); err != nil {
			t.Fatalf("seed: %v", err)
		}

		got, err := repo.GetMovie(ctx, 1)
		if err != nil {
			t.Fatalf("GetMovie: %v", err)
		}
		if got.ID != 1 || got.Title != "Solaris" || got.Year != 1972 || got.Director != "Tarkovsky" {
			t.Errorf("got %+v", got)
		}
	})

	t.Run("not found → ErrNotFound", func(t *testing.T) {
		truncate(t)
		_, err := repo.GetMovie(ctx, 999)
		if !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("want ErrNotFound, got %v", err)
		}
	})

	t.Run("all optional fields populated", func(t *testing.T) {
		truncate(t)
		want := domain.Movie{
			ID: 42, Title: "Solaris", Year: 1972, Director: "Tarkovsky",
			Genre:           ptrStr("Sci-Fi"),
			DurationMinutes: ptrInt(167),
			WikidataID:      ptrStr("Q29658"),
			PosterImageURL:  ptrStr("https://example.com/p.jpg"),
			Ratings:         ptrF64(8.5),
		}
		if err := repo.UpsertMovie(ctx, want); err != nil {
			t.Fatalf("seed: %v", err)
		}

		got, err := repo.GetMovie(ctx, 42)
		if err != nil {
			t.Fatal(err)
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

	t.Run("nil optional fields", func(t *testing.T) {
		truncate(t)
		if err := repo.UpsertMovie(ctx, testMovie(1, "X")); err != nil {
			t.Fatal(err)
		}
		got, err := repo.GetMovie(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		if got.Genre != nil || got.DurationMinutes != nil || got.WikidataID != nil ||
			got.PosterImageURL != nil || got.Ratings != nil {
			t.Errorf("expected nil optional fields, got %+v", got)
		}
	})
}

func TestRepositoryGetMoviesByIDs(t *testing.T) {
	repo := requireRepo(t)
	ctx := context.Background()

	t.Run("empty ids → nil, nil", func(t *testing.T) {
		got, err := repo.GetMoviesByIDs(ctx, nil)
		if err != nil {
			t.Errorf("unexpected: %v", err)
		}
		if got != nil {
			t.Errorf("want nil, got %v", got)
		}
	})

	t.Run("empty slice → nil, nil", func(t *testing.T) {
		got, err := repo.GetMoviesByIDs(ctx, []int{})
		if err != nil || got != nil {
			t.Errorf("got %v, %v", got, err)
		}
	})

	t.Run("multiple ids", func(t *testing.T) {
		truncate(t)
		for i := 1; i <= 3; i++ {
			if err := repo.UpsertMovie(ctx, testMovie(i, fmt.Sprintf("M%d", i))); err != nil {
				t.Fatal(err)
			}
		}

		got, err := repo.GetMoviesByIDs(ctx, []int{1, 3})
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 2 {
			t.Fatalf("len: %d", len(got))
		}
		if got[0].ID != 1 || got[1].ID != 3 {
			t.Errorf("ids: %v, %v", got[0].ID, got[1].ID)
		}
	})

	t.Run("missing ids ignored", func(t *testing.T) {
		truncate(t)
		if err := repo.UpsertMovie(ctx, testMovie(1, "X")); err != nil {
			t.Fatal(err)
		}
		got, err := repo.GetMoviesByIDs(ctx, []int{1, 99, 100})
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || got[0].ID != 1 {
			t.Errorf("got %+v", got)
		}
	})

	t.Run("all ids missing → empty result", func(t *testing.T) {
		truncate(t)
		got, err := repo.GetMoviesByIDs(ctx, []int{7, 8, 9})
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 0 {
			t.Errorf("want empty, got %v", got)
		}
	})
}
func TestRepositoryLastMovie(t *testing.T) {
	repo := requireRepo(t)
	ctx := context.Background()

	t.Run("empty table → ErrNotFound", func(t *testing.T) {
		truncate(t)
		_, err := repo.LastMovie(ctx)
		if !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("want ErrNotFound, got %v", err)
		}
	})

	t.Run("returns max id (not insertion order)", func(t *testing.T) {
		truncate(t)
		for _, id := range []int{3, 1, 2} { // не по порядку
			if err := repo.UpsertMovie(ctx, testMovie(id, "X")); err != nil {
				t.Fatal(err)
			}
		}

		got, err := repo.LastMovie(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if got.ID != 3 {
			t.Errorf("want id=3, got %d", got.ID)
		}
	})

	t.Run("single movie", func(t *testing.T) {
		truncate(t)
		if err := repo.UpsertMovie(ctx, testMovie(5, "Only")); err != nil {
			t.Fatal(err)
		}
		got, err := repo.LastMovie(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if got.ID != 5 {
			t.Errorf("want 5, got %d", got.ID)
		}
	})
}

func TestRepositoryExistIDs(t *testing.T) {
	repo := requireRepo(t)
	ctx := context.Background()

	t.Run("empty table → empty map", func(t *testing.T) {
		truncate(t)
		got, err := repo.ExistIDs(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if got == nil {
			t.Fatal("want non-nil empty map, got nil")
		}
		if len(got) != 0 {
			t.Errorf("want empty, got %v", got)
		}
	})

	t.Run("multiple ids", func(t *testing.T) {
		truncate(t)
		want := []int{1, 5, 42}
		for _, id := range want {
			if err := repo.UpsertMovie(ctx, testMovie(id, "X")); err != nil {
				t.Fatal(err)
			}
		}

		got, err := repo.ExistIDs(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != len(want) {
			t.Fatalf("len: got %d, want %d", len(got), len(want))
		}
		for _, id := range want {
			if _, ok := got[id]; !ok {
				t.Errorf("missing id=%d in %v", id, got)
			}
		}
	})

	t.Run("set membership semantics", func(t *testing.T) {
		truncate(t)
		_ = repo.UpsertMovie(ctx, testMovie(1, "X"))
		got, _ := repo.ExistIDs(ctx)
		if _, ok := got[1]; !ok {
			t.Error("expected 1 in map")
		}
		if _, ok := got[2]; ok {
			t.Error("did not expect 2 in map")
		}
	})
}

func TestRepositoryUpsertMovie(t *testing.T) {
	repo := requireRepo(t)
	ctx := context.Background()

	t.Run("insert new row", func(t *testing.T) {
		truncate(t)
		if err := repo.UpsertMovie(ctx, domain.Movie{
			ID: 1, Title: "Solaris", Year: 1972, Director: "Tarkovsky",
		}); err != nil {
			t.Fatalf("upsert: %v", err)
		}

		got, err := repo.GetMovie(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		if got.Title != "Solaris" || got.Year != 1972 || got.Director != "Tarkovsky" {
			t.Errorf("got %+v", got)
		}
	})

	t.Run("update existing — overwrites base fields", func(t *testing.T) {
		truncate(t)
		if err := repo.UpsertMovie(ctx, domain.Movie{ID: 1, Title: "Old", Year: 1900, Director: "Old D"}); err != nil {
			t.Fatal(err)
		}

		upd := domain.Movie{ID: 1, Title: "New", Year: 2025, Director: "New D"}
		if err := repo.UpsertMovie(ctx, upd); err != nil {
			t.Fatal(err)
		}

		got, err := repo.GetMovie(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		if got.Title != "New" || got.Year != 2025 || got.Director != "New D" {
			t.Errorf("base fields not updated: %+v", got)
		}
	})

	t.Run("update existing — sets optional fields", func(t *testing.T) {
		truncate(t)
		_ = repo.UpsertMovie(ctx, domain.Movie{ID: 1, Title: "X"})

		upd := domain.Movie{
			ID: 1, Title: "X", Year: 2000,
			Genre:           ptrStr("Drama"),
			DurationMinutes: ptrInt(120),
			WikidataID:      ptrStr("Q1"),
			PosterImageURL:  ptrStr("https://x/p.jpg"),
			Ratings:         ptrF64(9.5),
		}
		if err := repo.UpsertMovie(ctx, upd); err != nil {
			t.Fatal(err)
		}

		got, err := repo.GetMovie(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		if got.Genre == nil || *got.Genre != "Drama" {
			t.Errorf("genre: %v", got.Genre)
		}
		if got.Ratings == nil || *got.Ratings != 9.5 {
			t.Errorf("ratings: %v", got.Ratings)
		}
	})

	t.Run("update existing — clears optional fields via nil", func(t *testing.T) {
		truncate(t)
		with := domain.Movie{
			ID: 1, Title: "X", Year: 2000,
			Genre:           ptrStr("Drama"),
			DurationMinutes: ptrInt(120),
			WikidataID:      ptrStr("Q1"),
			PosterImageURL:  ptrStr("https://x/p.jpg"),
			Ratings:         ptrF64(9.5),
		}
		if err := repo.UpsertMovie(ctx, with); err != nil {
			t.Fatal(err)
		}

		without := testMovie(1, "X")
		if err := repo.UpsertMovie(ctx, without); err != nil {
			t.Fatal(err)
		}

		got, err := repo.GetMovie(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		if got.Genre != nil || got.DurationMinutes != nil || got.WikidataID != nil ||
			got.PosterImageURL != nil || got.Ratings != nil {
			t.Errorf("optional fields should be nil, got %+v", got)
		}
	})

	t.Run("duplicate id does not create second row", func(t *testing.T) {
		truncate(t)
		for i := 0; i < 5; i++ {
			if err := repo.UpsertMovie(ctx, testMovie(7, fmt.Sprintf("T%d", i))); err != nil {
				t.Fatalf("upsert %d: %v", i, err)
			}
		}

		var count int
		if err := repo.pool.QueryRow(ctx, "SELECT COUNT(*) FROM movies WHERE id = $1", 7).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Errorf("want 1 row with id=7, got %d", count)
		}

		// Последняя запись должна победить
		got, _ := repo.GetMovie(ctx, 7)
		if got.Title != "T4" {
			t.Errorf("want T4, got %q", got.Title)
		}
	})

	t.Run("duration minutes conversion int → int32 and back", func(t *testing.T) {
		truncate(t)
		m := domain.Movie{ID: 1, Title: "X", Year: 2000, DurationMinutes: ptrInt(167)}
		if err := repo.UpsertMovie(ctx, m); err != nil {
			t.Fatal(err)
		}
		got, err := repo.GetMovie(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		if got.DurationMinutes == nil || *got.DurationMinutes != 167 {
			t.Errorf("got %v", got.DurationMinutes)
		}
	})

	t.Run("duration = 0 preserved as non-nil", func(t *testing.T) {
		truncate(t)
		m := domain.Movie{ID: 1, Title: "X", Year: 2000, DurationMinutes: ptrInt(0)}
		if err := repo.UpsertMovie(ctx, m); err != nil {
			t.Fatal(err)
		}
		got, err := repo.GetMovie(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		if got.DurationMinutes == nil {
			t.Fatal("duration should be non-nil pointer to 0")
		}
		if *got.DurationMinutes != 0 {
			t.Errorf("want 0, got %d", *got.DurationMinutes)
		}
	})

	t.Run("ratings precision preserved", func(t *testing.T) {
		truncate(t)
		m := domain.Movie{ID: 1, Title: "X", Year: 2000, Ratings: ptrF64(8.5)}
		if err := repo.UpsertMovie(ctx, m); err != nil {
			t.Fatal(err)
		}
		got, err := repo.GetMovie(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		if got.Ratings == nil || *got.Ratings != 8.5 {
			t.Errorf("want 8.5, got %v", got.Ratings)
		}
	})
}

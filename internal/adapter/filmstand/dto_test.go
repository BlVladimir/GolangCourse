package filmstand

import (
	"reflect"
	"testing"

	"github.com/BlVladimir/GolangCourse/internal/domain"
)

func TestStandMovieToDomain(t *testing.T) {
	ptrStr := func(s string) *string { return &s }
	ptrInt := func(i int) *int { return &i }
	ptrF64 := func(f float64) *float64 { return &f }

	t.Run("all fields", func(t *testing.T) {
		t.Parallel()
		stand := standMovie{
			ID: 1, Title: "Solaris", Year: 1972, Director: "Tarkovsky",
			Genre:           ptrStr("Sci-Fi"),
			DurationMinutes: ptrInt(167),
			WikidataID:      ptrStr("Q29658"),
			PosterImageURL:  ptrStr("https://example.com/p.jpg"),
			Ratings:         ptrF64(8.5),
		}
		want := domain.Movie{
			ID: 1, Title: "Solaris", Year: 1972, Director: "Tarkovsky",
			Genre:           ptrStr("Sci-Fi"),
			DurationMinutes: ptrInt(167),
			WikidataID:      ptrStr("Q29658"),
			PosterImageURL:  ptrStr("https://example.com/p.jpg"),
			Ratings:         ptrF64(8.5),
		}
		got := stand.toDomain()
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})

	t.Run("only base fields — nil extras", func(t *testing.T) {
		t.Parallel()
		stand := standMovie{ID: 1, Title: "Solaris", Year: 1972, Director: "Tarkovsky"}
		got := stand.toDomain()
		want := domain.Movie{ID: 1, Title: "Solaris", Year: 1972, Director: "Tarkovsky"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
		if got.Genre != nil || got.DurationMinutes != nil || got.WikidataID != nil ||
			got.PosterImageURL != nil || got.Ratings != nil {
			t.Errorf("expected nil optional fields, got %+v", got)
		}
	})
}

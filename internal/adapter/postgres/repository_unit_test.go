package postgres

import (
	"testing"

	"github.com/BlVladimir/GolangCourse/internal/adapter/postgres/sqlc"
	"github.com/BlVladimir/GolangCourse/internal/domain"
)

func ptrStr(s string) *string   { return &s }
func ptrInt(i int) *int         { return &i }
func ptrInt32(i int32) *int32   { return &i }
func ptrF64(f float64) *float64 { return &f }

func TestPtrInt32ToPtrInt(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		if got := ptrInt32ToPtrInt(nil); got != nil {
			t.Errorf("want nil, got %v", got)
		}
	})
	t.Run("value", func(t *testing.T) {
		v := int32(167)
		got := ptrInt32ToPtrInt(&v)
		if got == nil || *got != 167 {
			t.Errorf("want 167, got %v", got)
		}
		if _, ok := any(got).(*int); !ok {
			t.Errorf("want *int, got %T", got)
		}
	})
}

func TestPtrIntToPtrInt32(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		if got := ptrIntToPtrInt32(nil); got != nil {
			t.Errorf("want nil, got %v", got)
		}
	})
	t.Run("value", func(t *testing.T) {
		v := 167
		got := ptrIntToPtrInt32(&v)
		if got == nil || *got != 167 {
			t.Errorf("want 167, got %v", got)
		}
	})
	t.Run("zero value preserved", func(t *testing.T) {
		v := 0
		got := ptrIntToPtrInt32(&v)
		if got == nil || *got != 0 {
			t.Errorf("want 0, got %v", got)
		}
	})
}

func TestToDomain(t *testing.T) {
	t.Run("all fields", func(t *testing.T) {
		row := sqlc.Movie{
			ID: 42, Title: "Solaris", Year: 1972, Director: "Tarkovsky",
			Genre:           ptrStr("Sci-Fi"),
			DurationMinutes: ptrInt32(167),
			WikidataID:      ptrStr("Q29658"),
			PosterImageUrl:  ptrStr("https://example.com/p.jpg"),
			Ratings:         ptrF64(8.5),
		}
		got := toDomain(row)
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

	t.Run("nil extras", func(t *testing.T) {
		row := sqlc.Movie{ID: 1, Title: "X", Year: 2000, Director: "Y"}
		got := toDomain(row)
		if got.Genre != nil || got.DurationMinutes != nil || got.WikidataID != nil ||
			got.PosterImageURL != nil || got.Ratings != nil {
			t.Errorf("expected nil optional fields: %+v", got)
		}
	})
}

var _ = func() domain.Movie { return toDomain(sqlc.Movie{}) }

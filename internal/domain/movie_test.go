package domain

import "testing"

func TestMovie_String(t *testing.T) {
	ptrStr := func(s string) *string { return &s }
	ptrInt := func(i int) *int { return &i }
	ptrF64 := func(f float64) *float64 { return &f }

	tests := []struct {
		name  string
		movie Movie
		want  string
	}{
		{
			name: "only base fields",
			movie: Movie{
				ID: 1, Title: "Solaris", Year: 1972, Director: "Andrei Tarkovsky",
			},
			want: "1 - Solaris - 1972 - Andrei Tarkovsky",
		},
		{
			name: "all fields present",
			movie: Movie{
				ID: 1, Title: "Solaris", Year: 1972, Director: "Andrei Tarkovsky",
				Genre:           ptrStr("Sci-Fi"),
				DurationMinutes: ptrInt(167),
				WikidataID:      ptrStr("Q29658"),
				PosterImageURL:  ptrStr("https://example.com/poster.jpg"),
				Ratings:         ptrF64(8.5),
			},
			want: "1 - Solaris - 1972 - Andrei Tarkovsky [genre=Sci-Fi, duration=167min, wikidata=Q29658, poster=https://example.com/poster.jpg, ratings=8.5]",
		},
		{
			name: "only genre",
			movie: Movie{
				ID: 1, Title: "Solaris", Year: 1972, Director: "Andrei Tarkovsky",
				Genre: ptrStr("Sci-Fi"),
			},
			want: "1 - Solaris - 1972 - Andrei Tarkovsky [genre=Sci-Fi]",
		},
		{
			name: "only ratings",
			movie: Movie{
				ID: 1, Title: "Solaris", Year: 1972, Director: "Andrei Tarkovsky",
				Ratings: ptrF64(9.0),
			},
			want: "1 - Solaris - 1972 - Andrei Tarkovsky [ratings=9.0]",
		},
		{
			name: "partial: genre + ratings",
			movie: Movie{
				ID: 1, Title: "Solaris", Year: 1972, Director: "Andrei Tarkovsky",
				Genre:   ptrStr("Sci-Fi"),
				Ratings: ptrF64(8.5),
			},
			want: "1 - Solaris - 1972 - Andrei Tarkovsky [genre=Sci-Fi, ratings=8.5]",
		},
		{
			name: "pointer to zero value is not nil — should appear",
			movie: Movie{
				ID: 1, Title: "Solaris", Year: 1972, Director: "Andrei Tarkovsky",
				DurationMinutes: ptrInt(0),
				Ratings:         ptrF64(0),
			},
			want: "1 - Solaris - 1972 - Andrei Tarkovsky [duration=0min, ratings=0.0]",
		},
		{
			name: "empty strings in pointers — appear as is",
			movie: Movie{
				ID: 1, Title: "Solaris", Year: 1972, Director: "Andrei Tarkovsky",
				Genre:      ptrStr(""),
				WikidataID: ptrStr(""),
			},
			want: "1 - Solaris - 1972 - Andrei Tarkovsky [genre=, wikidata=]",
		},
		{
			name: "all five extras with rounding",
			movie: Movie{
				ID: 2, Title: "Godzilla", Year: 1998, Director: "Roland Emmerich",
				Genre:           ptrStr("Action"),
				DurationMinutes: ptrInt(139),
				WikidataID:      ptrStr("Q193326"),
				PosterImageURL:  ptrStr("https://example.com/godzilla.jpg"),
				Ratings:         ptrF64(6.1),
			},
			want: "2 - Godzilla - 1998 - Roland Emmerich [genre=Action, duration=139min, wikidata=Q193326, poster=https://example.com/godzilla.jpg, ratings=6.1]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.movie.String()
			if got != tt.want {
				t.Errorf("String() mismatch\n  got:  %q\n  want: %q", got, tt.want)
			}
		})
	}
}

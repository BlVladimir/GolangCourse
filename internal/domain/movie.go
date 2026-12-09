package domain

import (
	"fmt"
	"strings"
)

type Movie struct {
	ID       int
	Title    string
	Year     int
	Director string

	Genre           *string
	DurationMinutes *int
	WikidataID      *string
	PosterImageURL  *string
	Ratings         *float64
}

func (movie Movie) String() string {
	base := fmt.Sprintf("%d - %s - %d - %s",
		movie.ID, movie.Title, movie.Year, movie.Director)

	extras := make([]string, 0, 5)
	if movie.Genre != nil {
		extras = append(extras, "genre="+*movie.Genre)
	}
	if movie.DurationMinutes != nil {
		extras = append(extras, fmt.Sprintf("duration=%dmin", *movie.DurationMinutes))
	}
	if movie.WikidataID != nil {
		extras = append(extras, "wikidata="+*movie.WikidataID)
	}
	if movie.PosterImageURL != nil {
		extras = append(extras, "poster="+*movie.PosterImageURL)
	}
	if movie.Ratings != nil {
		extras = append(extras, fmt.Sprintf("ratings=%.1f", *movie.Ratings))
	}

	if len(extras) == 0 {
		return base
	}

	return base + " [" + strings.Join(extras, ", ") + "]"
}

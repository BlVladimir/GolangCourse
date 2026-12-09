package http_api

import (
	"github.com/BlVladimir/GolangCourse/internal/domain"
)

type movieDTO struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Year     int    `json:"year"`
	Director string `json:"director"`

	Genre           *string  `json:"genre,omitempty"`
	DurationMinutes *int     `json:"duration_minutes,omitempty"`
	WikidataID      *string  `json:"wikidata_id,omitempty"`
	PosterImageURL  *string  `json:"poster_image_url,omitempty"`
	Ratings         *float64 `json:"ratings,omitempty"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func oneToMoviesDTO(movie domain.Movie) movieDTO {
	return movieDTO{
		ID:              movie.ID,
		Title:           movie.Title,
		Year:            movie.Year,
		Director:        movie.Director,
		Genre:           movie.Genre,
		DurationMinutes: movie.DurationMinutes,
		WikidataID:      movie.WikidataID,
		PosterImageURL:  movie.PosterImageURL,
		Ratings:         movie.Ratings,
	}
}

func manyToMoviesDTO(movies []domain.Movie) []movieDTO {
	out := make([]movieDTO, len(movies))
	for idx, movie := range movies {
		out[idx] = oneToMoviesDTO(movie)
	}
	return out
}

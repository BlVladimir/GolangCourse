package filmstand

import "github.com/BlVladimir/GolangCourse/internal/domain"

type standMovie struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Year     int    `json:"year"`
	Director string `json:"director"`

	Genre           *string  `json:"genre"`
	DurationMinutes *int     `json:"duration_minutes"`
	WikidataID      *string  `json:"wikidata_id"`
	PosterImageURL  *string  `json:"poster_image_url"`
	Ratings         *float64 `json:"ratings"`
}

func (stand standMovie) toDomain() domain.Movie {
	return domain.Movie{
		ID:              stand.ID,
		Title:           stand.Title,
		Year:            stand.Year,
		Director:        stand.Director,
		Genre:           stand.Genre,
		DurationMinutes: stand.DurationMinutes,
		WikidataID:      stand.WikidataID,
		PosterImageURL:  stand.PosterImageURL,
		Ratings:         stand.Ratings,
	}
}

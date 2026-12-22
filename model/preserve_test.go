package model

import (
	"testing"
	"time"

	"github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"gorm.io/datatypes"
)

func TestMovieInfo_PreserveFrom(t *testing.T) {
	existing := MovieInfo{
		ID:                 "id",
		Number:             "ABC-001",
		Title:              "title",
		Summary:            "summary",
		Provider:           "provider",
		Homepage:           "homepage",
		Director:           "director",
		Actors:             pq.StringArray{"actor"},
		ThumbURL:           "thumb",
		BigThumbURL:        "big-thumb",
		CoverURL:           "cover",
		BigCoverURL:        "big-cover",
		PreviewVideoURL:    "video",
		PreviewVideoHLSURL: "hls",
		PreviewImages:      pq.StringArray{"image"},
		Maker:              "maker",
		Label:              "label",
		Series:             "series",
		Genres:             pq.StringArray{"genre"},
		Score:              4.5,
		Runtime:            120,
		ReleaseDate:        datatypes.Date(time.Date(2024, 2, 13, 0, 0, 0, 0, time.UTC)),
	}

	// empty optional fields are filled.
	info := MovieInfo{
		ID:       "id",
		Number:   "ABC-001",
		Title:    "title",
		Provider: "provider",
		Homepage: "homepage",
		CoverURL: "cover",
		Actors:   pq.StringArray{},
	}
	info.PreserveFrom(&existing)
	assert.Equal(t, existing, info)

	// non-empty and required fields are kept.
	info = MovieInfo{Title: "new", Summary: "new", Score: 3, Actors: pq.StringArray{"new"}}
	info.PreserveFrom(&existing)
	assert.Equal(t, "new", info.Title)
	assert.Equal(t, "new", info.Summary)
	assert.Equal(t, 3.0, info.Score)
	assert.Equal(t, pq.StringArray{"new"}, info.Actors)
	assert.Empty(t, info.ID)
}

func TestActorInfo_PreserveFrom(t *testing.T) {
	existing := ActorInfo{
		ID:           "id",
		Name:         "name",
		Provider:     "provider",
		Homepage:     "homepage",
		Summary:      "summary",
		Hobby:        "hobby",
		Skill:        "skill",
		BloodType:    "A",
		CupSize:      "C",
		Measurements: "measurements",
		Nationality:  "nationality",
		Height:       165,
		Aliases:      pq.StringArray{"alias"},
		Images:       pq.StringArray{"image"},
		Birthday:     datatypes.Date(time.Date(1995, 1, 1, 0, 0, 0, 0, time.UTC)),
		DebutDate:    datatypes.Date(time.Date(2015, 6, 1, 0, 0, 0, 0, time.UTC)),
	}

	// empty optional fields are filled.
	info := ActorInfo{ID: "id", Name: "name", Provider: "provider", Homepage: "homepage"}
	info.PreserveFrom(&existing)
	assert.Equal(t, existing, info)

	// non-empty and required fields are kept.
	info = ActorInfo{Name: "new", Height: 170, Images: pq.StringArray{"new"}}
	info.PreserveFrom(&existing)
	assert.Equal(t, "new", info.Name)
	assert.Equal(t, 170, info.Height)
	assert.Equal(t, pq.StringArray{"new"}, info.Images)
	assert.Empty(t, info.ID)
}

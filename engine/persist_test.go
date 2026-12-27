package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/text/language"

	"github.com/metatube-community/metatube-sdk-go/database"
	"github.com/metatube-community/metatube-sdk-go/model"
	mt "github.com/metatube-community/metatube-sdk-go/provider"
)

type fakeMovieProvider struct{ mt.MovieProvider }

func (fakeMovieProvider) Name() string { return "fake" }

type fakeActorProvider struct{ mt.ActorProvider }

func (fakeActorProvider) Name() string           { return "fake" }
func (fakeActorProvider) Language() language.Tag { return language.English }

func newTestEngine(t *testing.T) *Engine {
	db, err := database.Open(&database.Config{
		DSN: "file:" + t.Name() + "?mode=memory&cache=shared",
	})
	require.NoError(t, err)
	e := New(db)
	require.NoError(t, e.DBAutoMigrate(true))
	return e
}

func TestEngine_MovieInfoAutoSave(t *testing.T) {
	e, p := newTestEngine(t), fakeMovieProvider{}

	// An empty summary keeps the stored one, a non-empty one replaces it.
	for _, tt := range []struct{ summary, want string }{
		{"old", "old"},
		{"", "old"},
		{"new", "new"},
	} {
		info, err := e.getMovieInfoWithCallback(p, "id", false, func() (*model.MovieInfo, error) {
			return &model.MovieInfo{
				ID: "id", Number: "ABC-001", Title: "title", Summary: tt.summary,
				Provider: p.Name(), Homepage: "homepage", CoverURL: "cover",
			}, nil
		})
		require.NoError(t, err)
		assert.Equal(t, tt.want, info.Summary)

		stored, err := e.getMovieInfoFromDB(p, "id")
		require.NoError(t, err)
		assert.Equal(t, tt.want, stored.Summary)
	}
}

func TestEngine_ActorInfoAutoSave(t *testing.T) {
	e, p := newTestEngine(t), fakeActorProvider{}

	// An empty summary keeps the stored one, a non-empty one replaces it.
	for _, tt := range []struct{ summary, want string }{
		{"old", "old"},
		{"", "old"},
		{"new", "new"},
	} {
		info, err := e.getActorInfoWithCallback(p, "id", false, func() (*model.ActorInfo, error) {
			return &model.ActorInfo{
				ID: "id", Name: "name", Summary: tt.summary,
				Provider: p.Name(), Homepage: "homepage",
			}, nil
		})
		require.NoError(t, err)
		assert.Equal(t, tt.want, info.Summary)

		stored, err := e.getActorInfoFromDB(p, "id")
		require.NoError(t, err)
		assert.Equal(t, tt.want, stored.Summary)
	}
}

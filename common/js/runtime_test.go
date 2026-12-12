package js

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestRuntime(t *testing.T) {
	ctx := context.Background()
	r := NewRuntime()
	assert.NoError(t, r.Set(ctx, "movie_id", 1000))
	assert.NoError(t, r.Run(ctx, `var movie = {id: movie_id}`))

	var movie struct {
		ID int `json:"id"`
	}
	assert.NoError(t, r.Unmarshal(ctx, "movie", &movie))
	assert.Equal(t, 1000, movie.ID)

	// Later scripts reuse what earlier ones defined.
	assert.NoError(t, r.Run(ctx, `movie.id += 1`))
	var id int
	assert.NoError(t, r.Unmarshal(ctx, "movie.id", &id))
	assert.Equal(t, 1001, id)

	// An interrupted call leaves the runtime usable.
	timeoutCtx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	assert.ErrorIs(t, r.Run(timeoutCtx, `while (true) {}`), context.DeadlineExceeded)
	assert.NoError(t, r.Unmarshal(ctx, "movie.id", &id))
	assert.Equal(t, 1001, id)

	// Interrupts outside scripts, e.g., in getters while marshaling.
	timeoutCtx, cancel = context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	assert.NoError(t, r.Run(ctx, `var x = {get y() { while (true) {} }}`))
	assert.ErrorIs(t, r.Unmarshal(timeoutCtx, "x", new(any)), context.DeadlineExceeded)

	canceledCtx, cancel := context.WithCancel(ctx)
	cancel()
	assert.ErrorIs(t, r.Run(canceledCtx, `1`), context.Canceled)

	// Other panics are returned as errors.
	assert.NoError(t, r.Set(ctx, "boom", func() { panic("boom") }))
	assert.EqualError(t, r.Run(ctx, `boom()`), "js: script panicked: boom")
}

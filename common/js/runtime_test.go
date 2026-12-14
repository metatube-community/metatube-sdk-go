package js

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type RuntimeTestSuite struct {
	suite.Suite

	ctx context.Context
	r   *Runtime
}

func TestRuntimeTestSuite(t *testing.T) {
	suite.Run(t, new(RuntimeTestSuite))
}

func (s *RuntimeTestSuite) SetupTest() {
	s.ctx = s.T().Context()
	s.r = NewRuntime()
}

func (s *RuntimeTestSuite) TestSet() {
	s.Require().NoError(s.r.Set(s.ctx, "movie_id", 1000))

	var id int
	s.NoError(s.r.Unmarshal(s.ctx, "movie_id", &id))
	s.Equal(1000, id)
}

func (s *RuntimeTestSuite) TestRun() {
	s.Require().NoError(s.r.Run(s.ctx, `var movie = {id: 1000}`))

	var movie struct {
		ID int `json:"id"`
	}
	s.NoError(s.r.Unmarshal(s.ctx, "movie", &movie))
	s.Equal(1000, movie.ID)

	// Later scripts reuse what earlier ones defined.
	s.Require().NoError(s.r.Run(s.ctx, `movie.id += 1`))
	var id int
	s.NoError(s.r.Unmarshal(s.ctx, "movie.id", &id))
	s.Equal(1001, id)
}

func (s *RuntimeTestSuite) TestInterrupt() {
	ctx, cancel := context.WithTimeout(s.ctx, 20*time.Millisecond)
	defer cancel()

	err := s.r.Run(ctx, `var n = 0; while (true) { n++ }`)
	s.Require().ErrorIs(err, context.DeadlineExceeded)

	// The loop ran and the runtime stays usable.
	var n int
	s.Require().NoError(s.r.Unmarshal(s.ctx, "n", &n))
	s.Positive(n)
}

func (s *RuntimeTestSuite) TestInterruptInGetter() {
	s.Require().NoError(s.r.Set(s.ctx, "waitForTimeout", waitForTimeout))
	s.Require().NoError(s.r.Run(s.ctx, `var x = {get y() { waitForTimeout() }}`))
	synctest.Test(s.T(), func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), scriptTimeout)
		defer cancel()
		assert.ErrorIs(t, s.r.Unmarshal(ctx, "x", new(any)), context.DeadlineExceeded)
	})
}

func (s *RuntimeTestSuite) TestCanceled() {
	ctx, cancel := context.WithCancel(s.ctx)
	cancel()
	s.ErrorIs(s.r.Run(ctx, `1`), context.Canceled)
}

func (s *RuntimeTestSuite) TestPanic() {
	s.Require().NoError(s.r.Set(s.ctx, "boom", func() { panic("boom") }))
	s.EqualError(s.r.Run(s.ctx, `boom()`), "js: script panicked: boom")
}

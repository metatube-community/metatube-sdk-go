package js

import (
	"context"
	"testing"
	"testing/synctest"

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

func (s *RuntimeTestSuite) assertInterrupted(run func(context.Context) error) {
	s.Require().NoError(s.r.Set(s.ctx, "waitForTimeout", waitForTimeout))
	synctest.Test(s.T(), func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), scriptTimeout)
		defer cancel()
		assert.ErrorIs(t, run(ctx), context.DeadlineExceeded)
	})
}

func (s *RuntimeTestSuite) TestInterrupt() {
	s.Require().NoError(s.r.Run(s.ctx, `var id = 1000`))
	s.assertInterrupted(func(ctx context.Context) error {
		return s.r.Run(ctx, `waitForTimeout()`)
	})

	// The runtime stays usable.
	var id int
	s.NoError(s.r.Unmarshal(s.ctx, "id", &id))
	s.Equal(1000, id)
}

func (s *RuntimeTestSuite) TestInterruptInGetter() {
	s.Require().NoError(s.r.Run(s.ctx, `var x = {get y() { waitForTimeout() }}`))
	s.assertInterrupted(func(ctx context.Context) error {
		return s.r.Unmarshal(ctx, "x", new(any))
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

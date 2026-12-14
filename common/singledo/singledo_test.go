package singledo

import (
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/atomic"
)

func TestBasic(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		single := NewSingle(0) // Only in-flight calls can be shared.
		calls := 0
		call := func() (any, error) {
			calls++
			synctest.Wait() // Let the other callers block in Do.
			return nil, nil
		}

		var wg sync.WaitGroup
		sharedCount := atomic.NewInt32(0)
		for range 5 {
			wg.Go(func() {
				if _, _, shared := single.Do(call); shared {
					sharedCount.Inc()
				}
			})
		}

		wg.Wait()
		assert.Equal(t, 1, calls)
		assert.Equal(t, int32(4), sharedCount.Load())
	})
}

func TestTimer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const ttl = time.Second
		single := NewSingle(ttl)
		calls := 0
		call := func() (any, error) {
			calls++
			return nil, nil
		}

		single.Do(call)
		synctest.Sleep(ttl - time.Nanosecond)
		_, _, shared := single.Do(call)
		assert.Equal(t, 1, calls)
		assert.True(t, shared)

		synctest.Sleep(time.Nanosecond)
		_, _, shared = single.Do(call)
		assert.Equal(t, 2, calls)
		assert.False(t, shared)
	})
}

func TestReset(t *testing.T) {
	single := NewSingle(time.Millisecond * 30)
	foo := 0
	call := func() (any, error) {
		foo++
		return nil, nil
	}

	single.Do(call)
	single.Reset()
	single.Do(call)

	assert.Equal(t, 2, foo)
}

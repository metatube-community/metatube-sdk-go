package js

import (
	"context"
	"errors"
	"time"

	"github.com/grafana/sobek"

	"github.com/metatube-community/metatube-sdk-go/collection/maps"
)

// Unmarshal runs code and unmarshals the JSON value of expr into v.
func Unmarshal[T ~string | ~[]byte](code T, expr string, v any, opts ...Option) error {
	if len(code) == 0 {
		return errors.New("js: empty code")
	}

	o := options{timeout: 5 * time.Second, vars: maps.NewOrderedMap[string, any]()}
	for _, opt := range opts {
		opt(&o)
	}

	ctx, cancel := context.WithTimeout(context.Background(), o.timeout)
	defer cancel()

	r := NewRuntime()
	for name, val := range o.vars.AllFromFront() {
		if err := r.Set(ctx, name, val); err != nil {
			return err
		}
	}
	runErr := r.Run(ctx, string(code))
	if _, ok := errors.AsType[*sobek.InterruptedError](runErr); ok {
		return runErr
	}
	// Scripts often fail after defining what expr needs, e.g., on browser APIs.
	if err := r.Unmarshal(ctx, expr, v); err != nil {
		return errors.Join(err, runErr)
	}
	return nil
}

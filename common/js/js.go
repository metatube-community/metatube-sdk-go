package js

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/grafana/sobek"
)

// Runtime is a JS runtime for running untrusted scripts.
type Runtime struct {
	vm *sobek.Runtime
}

// NewRuntime returns a new Runtime.
func NewRuntime() *Runtime {
	return &Runtime{vm: sobek.New()}
}

// Set sets the global variable name to v.
func (r *Runtime) Set(ctx context.Context, name string, v any) error {
	return r.do(ctx, func() error { return r.vm.Set(name, v) })
}

// Run runs the script code.
func (r *Runtime) Run(ctx context.Context, code string) error {
	return r.do(ctx, func() error {
		_, err := r.vm.RunString(code)
		return err
	})
}

// Unmarshal unmarshals the JSON value of expr, a trusted expression, into v.
func (r *Runtime) Unmarshal(ctx context.Context, expr string, v any) error {
	return r.do(ctx, func() error {
		val, err := r.vm.RunString(expr)
		if err != nil {
			return err
		}
		var b []byte
		if o, ok := val.(*sobek.Object); ok {
			b, err = o.MarshalJSON() // same as JSON.stringify
		} else {
			b, err = json.Marshal(val.Export())
		}
		if err != nil {
			return err
		}
		return json.Unmarshal(b, v)
	})
}

// do calls fn, interrupting the scripts it runs once ctx is done.
func (r *Runtime) do(ctx context.Context, fn func() error) (err error) {
	if err := ctx.Err(); err != nil {
		return err
	}

	interrupted := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		r.vm.Interrupt(ctx.Err())
		close(interrupted)
	})
	defer func() {
		if !stop() {
			<-interrupted
			r.vm.ClearInterrupt() // keep the VM usable for later calls
		}
	}()

	defer func() {
		if p := recover(); p != nil {
			if ie, ok := p.(*sobek.InterruptedError); ok {
				err = ie // unwraps to ctx.Err()
			} else {
				err = fmt.Errorf("js: script panicked: %v", p)
			}
		}
	}()

	return fn()
}

// Unmarshal runs code and unmarshals the JSON value of expr into v.
func Unmarshal[T ~string | ~[]byte](code T, expr string, v any) error {
	if len(code) == 0 {
		return errors.New("js: empty code")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	r := NewRuntime()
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

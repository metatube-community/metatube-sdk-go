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

// SetVar sets the global variable name to v.
func (r *Runtime) SetVar(ctx context.Context, name string, v any) error {
	return r.do(ctx, func() error { return r.vm.Set(name, v) })
}

// Run runs the script code.
func (r *Runtime) Run(ctx context.Context, code string) error {
	_, err := r.run(ctx, code)
	return err
}

// UnmarshalObject unmarshals the global variable name into v.
func (r *Runtime) UnmarshalObject(ctx context.Context, name string, v any) error {
	return r.do(ctx, func() error {
		o := r.vm.Get(name)
		if o == nil {
			return fmt.Errorf("js: %s is not defined", name)
		}
		return unmarshalValue(o, v)
	})
}

func (r *Runtime) run(ctx context.Context, code string) (v sobek.Value, err error) {
	err = r.do(ctx, func() error {
		v, err = r.vm.RunString(code)
		return err
	})
	return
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

// RunVM calls fn with a new VM, interrupting the scripts it runs once ctx
// is done.
func RunVM(ctx context.Context, fn func(vm *sobek.Runtime) error) error {
	r := NewRuntime()
	return r.do(ctx, func() error { return fn(r.vm) })
}

// UnmarshalObject runs jsCode and unmarshals the global variable objName, or
// the script's result if objName is empty, into i.
func UnmarshalObject[T ~string | ~[]byte](jsCode T, objName string, i any) error {
	if len(jsCode) == 0 {
		return errors.New("empty JS code snippet")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	r := NewRuntime()
	v, err := r.run(ctx, string(jsCode))
	if _, ok := errors.AsType[*sobek.InterruptedError](err); objName != "" && !ok {
		return r.UnmarshalObject(ctx, objName, i)
	}
	if err != nil {
		return err
	}
	return r.do(ctx, func() error { return unmarshalValue(v, i) })
}

func unmarshalValue(v sobek.Value, i any) (err error) {
	var b []byte
	if o, ok := v.(*sobek.Object); ok {
		b, err = o.MarshalJSON() // same as JSON.stringify
	} else {
		b, err = json.Marshal(v.Export())
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(b, i)
}

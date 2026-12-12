package js

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/dlclark/regexp2/v2"
	"github.com/grafana/sobek"
)

// RunVM calls fn with a new VM, interrupting the scripts it runs once ctx
// is done.
func RunVM(ctx context.Context, fn func(vm *sobek.Runtime) error) (err error) {
	vm := sobek.New()

	stop := context.AfterFunc(ctx, func() { vm.Interrupt(ctx.Err()) })
	defer stop()

	defer func() {
		if r := recover(); r != nil {
			if ie, ok := r.(*sobek.InterruptedError); ok {
				err = ie // unwraps to ctx.Err()
			} else {
				err = fmt.Errorf("js: script panicked: %v", r)
			}
		}
	}()

	return fn(vm)
}

func UnmarshalObject[T ~string | ~[]byte](jsCode T, objName string, i any) error {
	if len(jsCode) == 0 {
		return errors.New("empty JS code snippet")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return RunVM(ctx, func(vm *sobek.Runtime) error {
		v, err := vm.RunString(string(jsCode))
		if _, ok := errors.AsType[*sobek.InterruptedError](err); objName != "" && !ok {
			// Other errors are ignored, as the rest of the script may need browser APIs.
			v, err = vm.Get(objName), nil
		}
		if err != nil {
			return err
		}
		if v == nil {
			return fmt.Errorf("js: %s is not defined", objName)
		}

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
	})
}

func init() {
	// sobek can't interrupt a regexp match, so bound each match instead.
	regexp2.DefaultMatchTimeout = time.Second
}

package js

import (
	"time"

	"github.com/metatube-community/metatube-sdk-go/collection/maps"
)

// Option configures Unmarshal.
type Option func(*options)

type options struct {
	timeout time.Duration
	vars    *maps.OrderedMap[string, any]
}

// WithTimeout limits how long the code may run, 5 seconds by default.
func WithTimeout(d time.Duration) Option {
	return func(o *options) { o.timeout = d }
}

// WithVar sets the global variable name to v before the code runs.
func WithVar(name string, v any) Option {
	return func(o *options) { o.vars.Set(name, v) }
}

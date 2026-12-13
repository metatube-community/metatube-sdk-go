package provider

import (
	"fmt"
	"sync"
)

type (
	MovieFactory = func() MovieProvider
	ActorFactory = func() ActorProvider
)

var (
	// Factory RW Mutex
	factoryMu sync.RWMutex
	// Actor/Movie Factories
	movieFactories = make(map[string]MovieFactory)
	actorFactories = make(map[string]ActorFactory)
)

func Register[T Provider](name string, factory func() T) {
	factoryMu.Lock()
	defer factoryMu.Unlock()

	provider := *new(T)
	registered := false

	if _, ok := any(provider).(ActorProvider); ok {
		actorFactories[name] = func() ActorProvider { return any(factory()).(ActorProvider) }
		registered = true
	}

	if _, ok := any(provider).(MovieProvider); ok {
		movieFactories[name] = func() MovieProvider { return any(factory()).(MovieProvider) }
		registered = true
	}

	if !registered {
		panic(fmt.Sprintf("invalid provider factory: func() %T", provider))
	}
}

func RangeMovieFactory(yield func(string, MovieFactory) bool) {
	rangeFactories(movieFactories, yield)
}

func RangeActorFactory(yield func(string, ActorFactory) bool) {
	rangeFactories(actorFactories, yield)
}

func rangeFactories[T any](factories map[string]T, yield func(string, T) bool) {
	factoryMu.RLock()
	defer factoryMu.RUnlock()
	for name, factory := range factories {
		if !yield(name, factory) {
			return
		}
	}
}

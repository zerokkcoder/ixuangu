package strategy

import "fmt"

var factories = map[string]func(Params) Strategy{}

// Register adds a strategy factory under a name.
func Register(name string, factory func(Params) Strategy) {
	factories[name] = factory
}

// Resolve builds a strategy from a registered factory and its parameters.
func Resolve(name string, params Params) (Strategy, error) {
	factory, exists := factories[name]
	if !exists {
		return nil, fmt.Errorf("strategy %q is not registered", name)
	}
	return factory(params), nil
}

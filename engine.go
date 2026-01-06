package flow

import "fmt"

type Engine[T any] struct {
	routes map[string]NodeBuilder[T] // Map from node tag to builder
}

func MakeEngine[T any](cfg *Config) *Engine[T] {
	return &Engine[T]{
		routes: make(map[string]NodeBuilder[T]),
	}
}

// Register a node route. Will panic on error.
func (e *Engine[T]) Register(tag string, builder NodeBuilder[T]) {
	if len(tag) == 0 {
		panic("can't register with empty tag")
	}
	if builder == nil {
		panic("can't register with nil builder")
	}
	e.routes[tag] = builder
}

func (e *Engine[T]) BuildFlow(nodeJSON NodeJSON[T]) (Node[T], error) {
	builder, ok := e.routes[nodeJSON.Tag]
	if !ok {
		return nil, fmt.Errorf("invalid node tag: %s", nodeJSON.Tag)
	}
	subNodes := make([]Node[T], 0)
	for _, v := range nodeJSON.SubNodes {
		n, err := e.BuildFlow(v)
		if err != nil {
			return nil, err
		}
		subNodes = append(subNodes, n)
	}
	node, err := builder.Build(nodeJSON.Config, subNodes)
	if err != nil {
		return nil, err
	}
	return node, nil
}

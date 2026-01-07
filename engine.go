package flow

import "fmt"

type Engine[T any] struct {
	routes map[string]NodeBuilder[T] // Map from node tag to builder
}

const (
	ReturnNodeTag   = "return"
	ExitNodeTag     = "exit"
	SequenceNodeTag = "sequence"
)

func MakeEngine[T any](cfg *Config) *Engine[T] {
	e := &Engine[T]{
		routes: make(map[string]NodeBuilder[T]),
	}

	// Register built-in nodes
	e.Register(ReturnNodeTag, ReturnBuilder[T]{})
	e.Register(ExitNodeTag, ExitBuilder[T]{})
	e.Register(SequenceNodeTag, SequenceBuilder[T]{})
	return e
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

func (e *Engine[T]) BuildFlow(cfg []NodeConfig[T]) (*Flow[T], error) {
	seq := NodeConfig[T]{
		Tag:    SequenceNodeTag,
		Subseq: cfg,
	}
	entry, err := e.build(seq)
	if err != nil {
		return nil, err
	}
	return &Flow[T]{
		entry: entry,
	}, nil
}

// Recursively build the flow tree
func (e *Engine[T]) build(cfg NodeConfig[T]) (Node[T], error) {
	builder, ok := e.routes[cfg.Tag]
	if !ok {
		return nil, fmt.Errorf("invalid node tag: %s", cfg.Tag)
	}
	subseq := make([]Node[T], 0)
	// Only build subseq if builder reports support
	if builder.HasSubseq() {
		for _, v := range cfg.Subseq {
			n, err := e.build(v)
			if err != nil {
				return nil, err
			}
			subseq = append(subseq, n)
		}
	}
	node, err := builder.Build(cfg.Params, subseq)
	if err != nil {
		return nil, err
	}
	return node, nil
}

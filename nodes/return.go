package nodes

import "github.com/HT4w5/flow"

// Return is a node that terminates the current Seq node
type ReturnBuilder[T any] struct{}

func (b *ReturnBuilder[T]) Build(cfg flow.NodeConfig[T], subNodes []flow.Node[T]) (flow.Node[T], error) {
	return &Return[T]{}, nil
}

type ReturnConfig[T any] struct{}

type Return[T any] struct{}

func (l *Return[T]) Process(target *T) error {
	return ErrReturn
}

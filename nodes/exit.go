package nodes

import "github.com/HT4w5/flow"

// Exit is a node that terminates the entire flow
type ExitBuilder[T any] struct{}

func (b *ExitBuilder[T]) Build(cfg flow.NodeConfig[T], subNodes []flow.Node[T]) (flow.Node[T], error) {
	return &Exit[T]{}, nil
}

type ExitConfig[T any] struct{}

type Exit[T any] struct{}

func (l *Exit[T]) Process(target *T) error {
	return ErrExit
}

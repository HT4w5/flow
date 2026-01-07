package flow

import "encoding/json"

// -- Node interfaces --

type NodeBuilder[T any] interface {
	Build(params json.RawMessage, subseq NodeSlice[T]) (Node[T], error)
	HasSubseq() bool
}

type NodeConfig[T any] struct {
	Tag    string          `json:"tag"`
	Params json.RawMessage `json:"params"`
	Subseq []NodeConfig[T] `json:"subseq"`
}

type Node[T any] interface {
	Process(target *T) error
}

type NodeSlice[T any] []Node[T]

func (nodes NodeSlice[T]) Process(target *T) error {
	for _, v := range nodes {
		err := v.Process(target)
		if err != nil {
			if err == ErrReturn {
				return nil
			}
			return err
		}
	}
	return nil
}

// -- Built-in nodes --

// Sequence is a node that simply runs its subseq
type SequenceBuilder[T any] struct{}

func (b SequenceBuilder[T]) Build(params json.RawMessage, subseq NodeSlice[T]) (Node[T], error) {
	return &Sequence[T]{
		subseq: subseq,
	}, nil
}

func (b SequenceBuilder[T]) HasSubseq() bool {
	return true
}

type SequenceConfig struct{}

type Sequence[T any] struct {
	subseq NodeSlice[T]
}

func (n *Sequence[T]) Process(target *T) error {
	return n.subseq.Process(target)
}

// Return is a node that terminates the current sequence of nodes
type ReturnBuilder[T any] struct{}

func (b ReturnBuilder[T]) Build(params json.RawMessage, subseq NodeSlice[T]) (Node[T], error) {
	return &Return[T]{}, nil
}

func (b ReturnBuilder[T]) HasSubseq() bool {
	return false
}

type ReturnConfig struct{}

type Return[T any] struct{}

func (n *Return[T]) Process(target *T) error {
	return ErrReturn
}

// Exit is a node that terminates the entire flow
type ExitBuilder[T any] struct{}

func (b ExitBuilder[T]) Build(params json.RawMessage, subseq NodeSlice[T]) (Node[T], error) {
	return &Exit[T]{}, nil
}

func (b ExitBuilder[T]) HasSubseq() bool {
	return false
}

type ExitConfig struct{}

type Exit[T any] struct{}

func (n *Exit[T]) Process(target *T) error {
	return ErrExit
}

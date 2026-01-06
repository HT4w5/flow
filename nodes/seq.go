package nodes

import "github.com/HT4w5/flow"

// Seq is a node that contains a sequence of nodes
type SeqBuilder[T any] struct{}

func (b *SeqBuilder[T]) Build(cfg flow.NodeConfig[T], subNodes []flow.Node[T]) (flow.Node[T], error) {
	// seqCfg := cfg.(SeqConfig[T])
	return &Seq[T]{
		nodes: subNodes,
	}, nil
}

type SeqConfig[T any] struct{}

type Seq[T any] struct {
	nodes []flow.Node[T]
}

func (l *Seq[T]) Process(target *T) error {
	for _, v := range l.nodes {
		err := v.Process(target)
		if err != nil {
			if err == ErrExit {
			}
			return err
		}
	}
	return nil
}

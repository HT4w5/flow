package flow

type NodeBuilder[T any] interface {
	Build(cfg NodeConfig[T], subNodes []Node[T]) (Node[T], error)
}

type NodeJSON[T any] struct {
	Tag      string        `json:"tag"`
	Config   NodeConfig[T] `json:"config"`
	SubNodes []NodeJSON[T] `json:"sub_nodes"`
}

type NodeConfig[T any] interface{}

type Node[T any] interface {
	Process(target *T) error
}

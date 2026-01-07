package example

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/HT4w5/flow"
)

// ToUpper
type ToUpperBuilder struct{}

func (b ToUpperBuilder) Build(params json.RawMessage, subseq flow.NodeSlice[string]) (flow.Node[string], error) {
	return &ToUpper{}, nil
}

func (b ToUpperBuilder) HasSubseq() bool {
	return false
}

type ToUpperConfig struct{}

type ToUpper struct{}

func (n *ToUpper) Process(target *string) error {
	*target = strings.ToUpper(*target)
	return nil
}

// ToLower
type ToLowerBuilder struct{}

func (b ToLowerBuilder) Build(params json.RawMessage, subseq flow.NodeSlice[string]) (flow.Node[string], error) {
	return &ToLower{}, nil
}

func (b ToLowerBuilder) HasSubseq() bool {
	return false
}

type ToLowerConfig struct{}

type ToLower struct{}

func (n *ToLower) Process(target *string) error {
	*target = strings.ToLower(*target)
	return nil
}

// StripPrefix
type StripPrefixBuilder struct{}

func (b StripPrefixBuilder) Build(params json.RawMessage, subseq flow.NodeSlice[string]) (flow.Node[string], error) {
	var p StripPrefixConfig
	err := json.Unmarshal(params, &p)
	if err != nil {
		return nil, fmt.Errorf("bad params: %w", err)
	}
	return &StripPrefix{
		prefix: p.Prefix,
	}, nil
}

func (b StripPrefixBuilder) HasSubseq() bool {
	return false
}

type StripPrefixConfig struct {
	Prefix string `json:"prefix"`
}

type StripPrefix struct {
	prefix string
}

func (n *StripPrefix) Process(target *string) error {
	*target = strings.TrimPrefix(*target, n.prefix)
	return nil
}

// IfEquals
type IfEqualsBuilder struct{}

func (b IfEqualsBuilder) Build(params json.RawMessage, subseq flow.NodeSlice[string]) (flow.Node[string], error) {
	var p IfEqualsConfig
	err := json.Unmarshal(params, &p)
	if err != nil {
		return nil, fmt.Errorf("bad params: %w", err)
	}
	return &IfEquals{
		str:    p.Str,
		subseq: subseq,
	}, nil
}

func (b IfEqualsBuilder) HasSubseq() bool {
	return true
}

type IfEqualsConfig struct {
	Str string `json:"str"`
}

type IfEquals struct {
	str    string
	subseq flow.NodeSlice[string]
}

func (n *IfEquals) Process(target *string) error {
	if *target == n.str {
		return n.subseq.Process(target)
	} else {
		return nil
	}
}

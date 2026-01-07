package example

import (
	"encoding/json"
	"testing"

	"github.com/HT4w5/flow"
)

const flowConfig = `
[
    {
        "tag": "strip_prefix",
        "params": {
            "prefix": "prefix_"
        }
    },
    {
        "tag": "if_equals",
        "params": {
            "str": "upper"
        },
        "subseq": [
            {
                "tag": "to_upper"
            },
            {
                "tag": "exit"
            }
        ]
    },
    {
        "tag": "to_lower"
    }
]
`

func setupFlow(t *testing.T) *flow.Flow[string] {
	engine := flow.MakeEngine[string](&flow.Config{})

	// Register nodes
	engine.Register("to_upper", ToUpperBuilder{})
	engine.Register("to_lower", ToLowerBuilder{})
	engine.Register("strip_prefix", StripPrefixBuilder{})
	engine.Register("if_equals", IfEqualsBuilder{})

	var cfg []flow.NodeConfig[string]

	json.Unmarshal([]byte(flowConfig), &cfg)
	flow, err := engine.BuildFlow(cfg)
	if err != nil {
		t.Errorf("failed to build flow: %v", err)
	}
	return flow
}

func TestToLower(t *testing.T) {
	f := setupFlow(t)

	str := "LOWER"
	f.Process(&str)
	if str != "lower" {
		t.Error("to lower failed")
	}
}

func TestToUpper(t *testing.T) {
	f := setupFlow(t)

	str := "upper"
	f.Process(&str)
	if str != "UPPER" {
		t.Error("to upper failed")
	}
}

func TestStripPrefix(t *testing.T) {
	f := setupFlow(t)

	str := "prefix_upper"
	f.Process(&str)
	if str != "UPPER" {
		t.Error("strip prefix failed")
	}
}

package step_utils

import (
	"github.com/mitchellh/mapstructure"
)

// parse argument of step into the structure of the given interface
func ParseStepArguments[T interface{}](args map[string]interface{}) (*CommandOutput, *T, bool) {
	out := new(T)
	err := mapstructure.Decode(args, out)
	if err != nil {
		return GetEmptyCommandOutput(), out, false
	}

	return nil, out, true
}

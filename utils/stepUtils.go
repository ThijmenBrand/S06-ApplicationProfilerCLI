package utils

import (
	"github.com/mitchellh/mapstructure"
	ct "sue.com/application-profiler/steprunner/steps/commandtypes"
)

// parse argument of step into the structure of the given interface
func ParseStepArguments[T interface{}](args map[string]interface{}) (*ct.CommandOutput, *T, bool) {
	out := new(T)
	err := mapstructure.Decode(args, out)
	if err != nil {
		return ct.GetEmptyCommandOutput(), out, false
	}

	return nil, out, true
}

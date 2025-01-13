package step_utils

import (
	"strings"

	"github.com/fatih/structs"
	"sue.com/application-profiler/utils"
)

type CommandOutput struct {
	RawOutput      string
	OutputObject   interface{}
	FailureMessage string
}

// template for empty command output
func GetEmptyCommandOutput() *CommandOutput {
	return &CommandOutput{
		RawOutput:      "",
		OutputObject:   struct{}{},
		FailureMessage: "",
	}
}

func trimCallback(key any, value string, structure any) error {
	trimmedValue := strings.Trim(value, "\n")
	return utils.ReplaceVarInOriginStructure(key, trimmedValue, structure)
}

func CreateCommandOutput(rawOutput string, outputObject any, failureMessage string) *CommandOutput {
	//struct to map[string]interface{}

	var out interface{}
	var err error

	switch v := outputObject.(type) {
	case string:
		out = strings.Trim(v, "\n")
	case []string:
		out = utils.HandleValue(nil, v, v, trimCallback)
	default:
		out = structs.Map(v)
		err = utils.ItterateMapRecursive(out.(map[string]interface{}), trimCallback)
	}

	if err != nil {
		return GetEmptyCommandOutput()
	}

	return &CommandOutput{
		RawOutput:      rawOutput,
		OutputObject:   out,
		FailureMessage: failureMessage,
	}
}

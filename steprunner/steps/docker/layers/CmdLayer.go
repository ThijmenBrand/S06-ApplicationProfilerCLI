package layers

import (
	"strings"

	"github.com/mitchellh/mapstructure"
)

type CmdLayerFormat struct {
	Command string
}

func BuildCmdLayer(args *map[string]interface{}, config map[string]interface{}) (*Layer, error) {
	cmdArgs := &CmdLayerFormat{}
	err := mapstructure.Decode(args, cmdArgs)
	if err != nil {
		return nil, err
	}

	splitArgs := strings.Split(cmdArgs.Command, " ")
	for i, arg := range splitArgs {
		splitArgs[i] = "\"" + arg + "\""
	}

	layer := Layer{}
	layer.LayerName = "CMD"
	layer.Layer = layer.LayerName + " [" + strings.Join(splitArgs, ", ") + "]"

	return &layer, nil
}

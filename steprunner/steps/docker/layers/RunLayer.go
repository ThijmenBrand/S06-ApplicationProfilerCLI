package layers

import (
	"github.com/mitchellh/mapstructure"
)

type RunLayerFormat struct {
	Cmd string
}

func BuildRunLayer(args *map[string]interface{}, config map[string]interface{}) (*Layer, error) {
	runArgs := &RunLayerFormat{}
	err := mapstructure.Decode(args, runArgs)
	if err != nil {
		return nil, err
	}

	layer := Layer{}
	layer.LayerName = "RUN"
	layer.Layer = layer.LayerName + " " + runArgs.Cmd

	return &layer, nil
}

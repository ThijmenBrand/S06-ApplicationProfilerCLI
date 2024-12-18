package layers

import (
	"github.com/mitchellh/mapstructure"
)

type runLayerFormat struct {
	cmd string
}

func BuildRunLayer(args *map[string]interface{}, config map[string]interface{}) (*Layer, error) {
	runArgs := &runLayerFormat{}
	err := mapstructure.Decode(args, runArgs)
	if err != nil {
		return nil, err
	}

	layer := Layer{}
	layer.LayerName = "RUN"
	layer.Layer = layer.LayerName + " " + runArgs.cmd

	return &layer, nil
}

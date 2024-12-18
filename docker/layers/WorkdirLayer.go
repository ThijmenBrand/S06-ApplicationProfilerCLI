package layers

import (
	"github.com/mitchellh/mapstructure"
)

type WorkdirLayerFormat struct {
	Directory string
}

func BuildWorkdirLayer(args *map[string]interface{}, config map[string]interface{}) (*Layer, error) {
	workdirArgs := &WorkdirLayerFormat{}
	err := mapstructure.Decode(args, workdirArgs)
	if err != nil {
		return nil, err
	}

	layer := Layer{}
	layer.LayerName = "WORKDIR"
	layer.Layer = layer.LayerName + " " + workdirArgs.Directory

	return &layer, nil
}

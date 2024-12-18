package layers

import (
	"github.com/mitchellh/mapstructure"
)

type UserLayerFormat struct {
	Username string
}

func BuildUserLayer(args *map[string]interface{}, config map[string]interface{}) (*Layer, error) {
	userArgs := &UserLayerFormat{}
	err := mapstructure.Decode(args, userArgs)
	if err != nil {
		return nil, err
	}

	layer := Layer{}
	layer.LayerName = "USER"
	layer.Layer = layer.LayerName + " " + userArgs.Username

	return &layer, nil
}

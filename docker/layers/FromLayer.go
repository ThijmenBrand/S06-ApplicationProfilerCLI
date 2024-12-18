package layers

import (
	"github.com/mitchellh/mapstructure"
)

type FromLayerFormat struct {
	Image   string
	Version string
}

func BuildFromLayer(args *map[string]interface{}, config map[string]interface{}) (*Layer, error) {
	fromArgs := &FromLayerFormat{}
	err := mapstructure.Decode(args, fromArgs)
	if err != nil {
		return nil, err
	}

	layer := Layer{}
	layer.LayerName = "FROM"
	layer.Layer = "FROM " + fromArgs.Image + ":" + fromArgs.Version

	return &layer, nil
}

package layers

import (
	"github.com/mitchellh/mapstructure"
)

type ExposeLayerFormat struct {
	Port string
}

func BuildExposeLayer(args *map[string]interface{}, config map[string]interface{}) (*Layer, error) {
	exposeArgs := &ExposeLayerFormat{}
	err := mapstructure.Decode(args, exposeArgs)
	if err != nil {
		return nil, err
	}

	layer := Layer{}
	layer.LayerName = "EXPOSE"
	layer.Layer = "EXPOSE " + exposeArgs.Port

	return &layer, nil
}

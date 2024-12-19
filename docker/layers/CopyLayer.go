package layers

import (
	"github.com/mitchellh/mapstructure"
)

type CopyLayerFormat struct {
	From  string
	To    string
	Owner string
}

func BuildCopyLayer(args *map[string]interface{}, config map[string]interface{}) (*Layer, error) {
	copyArgs := &CopyLayerFormat{}
	err := mapstructure.Decode(args, copyArgs)
	if err != nil {
		return nil, err
	}

	if copyArgs.Owner == "" {
		copyArgs.Owner = "root"
	}

	layer := Layer{}
	layer.LayerName = "COPY"
	layer.Layer = layer.LayerName + " " + "--chown=" + copyArgs.Owner + " " + copyArgs.From + " " + copyArgs.To

	return &layer, nil
}

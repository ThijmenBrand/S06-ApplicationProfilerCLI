package layers

type Layer struct {
	LayerName string
	Layer     string
}

type LayerFunc func(*map[string]interface{}, map[string]interface{}) (*Layer, error)

var Layers = map[string]LayerFunc{
	"layers.from": BuildFromLayer,
	"layers.run":  BuildRunLayer,
}

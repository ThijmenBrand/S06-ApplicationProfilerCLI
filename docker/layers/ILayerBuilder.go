package layers

type ILayerBuilder interface {
	AddArguments(args []string)
	AddArgument(arg string)
	AddOptions(options []string)
	AddOption(option string)
	Build() string
}

type LayerBuilder struct {
	layerName string
	arguments []string
	options   []string
}

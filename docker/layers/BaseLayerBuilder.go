package layers

import "strings"

func GetBaseLayerBuilder() ILayerBuilder {
	return baseLayerBuilder()
}

func baseLayerBuilder() *LayerBuilder {
	return &LayerBuilder{
		layerName: "FROM",
	}
}

func (b *LayerBuilder) AddArguments(args []string) {
	b.arguments = append(b.arguments, args...)
}

func (b *LayerBuilder) AddArgument(arg string) {
	b.arguments = append(b.arguments, arg)
}

func (b *LayerBuilder) AddOptions(options []string) {
	b.options = append(b.options, options...)
}

func (b *LayerBuilder) AddOption(option string) {
	b.options = append(b.options, option)
}

func (b *LayerBuilder) Build() string {
	return b.layerName + " " + strings.Join(b.arguments, " ") + " " + strings.Join(b.options, " ")
}

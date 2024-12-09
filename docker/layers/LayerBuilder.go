package layers

import (
	"strings"
)

func LayerBuilder[T any]() *Layer[T] {
	return &Layer[T]{
		LayerRequired: false,
	}
}

func (b *Layer[T]) addArguments(args []string) {
	b.arguments = append(b.arguments, args...)
}

func (b *Layer[T]) addArgument(arg string) {
	b.arguments = append(b.arguments, arg)
}

func (b *Layer[T]) addOptions(options []string) {
	b.options = append(b.options, options...)
}

func (b *Layer[T]) addOption(option string) {
	b.options = append(b.options, option)
}

func (b *Layer[T]) Build() string {
	if b.result != "" {
		return b.result
	}

	return b.LayerName + " " + strings.Join(b.arguments, " ") + " " + strings.Join(b.options, " ")
}

package commandbuilder

import (
	"strings"
)

type CommandBuilder struct {
	name      string
	command   string
	arguments []string
}

func newCommandBuilder() *CommandBuilder {
	return &CommandBuilder{}
}

func (cb *CommandBuilder) SetCommandName(name string) {
	cb.name = name
}

func (cb *CommandBuilder) SetCommand(command string) {
	cb.command = command
}

func (cb *CommandBuilder) AddParameter(parameter string, values ...interface{}) {
	if len(values) > 0 {
		for _, value := range values {
			parameter = strings.Replace(parameter, "%s", value.(string), 1)
		}
	}
	cb.arguments = append(cb.arguments, parameter)
}

func (cb *CommandBuilder) SetParameters(parameters []string) {
	cb.arguments = append(cb.arguments, parameters...)
}

func (cb *CommandBuilder) AddPipe() {
	cb.arguments = append(cb.arguments, "|")
}

func (cb *CommandBuilder) Build() string {
	base := cb.command
	for _, arg := range cb.arguments {
		base += " " + arg
	}

	return base
}

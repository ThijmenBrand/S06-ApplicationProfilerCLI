package commandbuilder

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

func (cb *CommandBuilder) AddParameter(parameter string) {
	cb.arguments = append(cb.arguments, parameter)
}

func (cb *CommandBuilder) SetParameters(parameters []string) {
	cb.arguments = append(cb.arguments, parameters...)
}

func (cb *CommandBuilder) Build() string {
	base := cb.command
	for _, arg := range cb.arguments {
		base += " " + arg
	}

	return base
}

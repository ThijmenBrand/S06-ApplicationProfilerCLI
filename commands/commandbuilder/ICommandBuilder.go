package commandbuilder

type ICommandBuilder interface {
	SetCommandName(string)
	SetCommand(string)
	AddParameter(string)
	SetParameters([]string)
	Build() string
}

func GetCommandBuilder() ICommandBuilder {
	return newCommandBuilder()
}

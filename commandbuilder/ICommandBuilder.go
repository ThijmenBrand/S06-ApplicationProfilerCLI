package commandbuilder

type ICommandBuilder interface {
	SetCommandName(string)
	SetCommand(string)
	AddParameter(string, ...interface{})
	SetParameters([]string)
	AddPipe()
	Build() string
}

func GetCommandBuilder() ICommandBuilder {
	return newCommandBuilder()
}

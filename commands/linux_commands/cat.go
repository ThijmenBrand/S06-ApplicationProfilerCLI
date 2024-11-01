package linux_commands

import "sue.com/application-profiler/commands/commandbuilder"

func Cat() {
	commandBuilder := commandbuilder.GetCommandBuilder()
	commandBuilder.SetCommandName("cat")
	commandBuilder.SetCommand("cat")
	commandBuilder.AddParameter("{file}")
}

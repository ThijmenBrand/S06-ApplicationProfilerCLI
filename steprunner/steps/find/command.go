package find

import (
	"fmt"
	"strings"

	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/commands/commandbuilder"
	"sue.com/application-profiler/utils"
)

type FindStepFormat struct {
	ScanLocations []string
	ScanFlag      string
	ScanPattern   string
	TargetTypes   []string
}

func Execute(args map[string]interface{}, client commands.SudoClient) (string, error) {
	findStepArgs := &FindStepFormat{}
	err := utils.FillStruct(args, findStepArgs)
	if err != nil {
		return "", err
	}

	command := BuildFindCommand(findStepArgs.ScanLocations, findStepArgs.ScanFlag, findStepArgs.ScanPattern, findStepArgs.TargetTypes)

	output, err := client.RunCommand(command)
	if err != nil {
		return "", err
	}

	fmt.Println(output)

	return output, nil
}

func BuildFindCommand(ScanLocations []string, ScanFlag string, ScanPattern string, TargetTypes []string) string {
	builder := commandbuilder.GetCommandBuilder()
	builder.SetCommandName("find")
	builder.SetCommand("find")

	// Locations Params
	builder.AddParameter("'" + strings.Join(ScanLocations, "' '") + "'")

	// Scanning Pattern Params
	builder.AddParameter(ScanFlag + " " + ScanPattern)

	//Scan Target Params
	builder.AddParameter("-type " + strings.Join(TargetTypes, ","))

	return builder.Build()
}

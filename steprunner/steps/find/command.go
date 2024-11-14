package find

import (
	"fmt"
	"strings"

	"github.com/go-viper/mapstructure/v2"

	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/commands/commandbuilder"
)

type FindStepFormat struct {
	ScanLocations []string
	ScanFlag      string
	ScanPattern   string
	TargetTypes   []string
}

func Execute(args map[string]interface{}, client commands.SudoClient) (string, error) {
	findStepArgs := &FindStepFormat{}
	err := mapstructure.Decode(args, findStepArgs)
	if err != nil {
		fmt.Print(err.Error())
		return "", err
	}

	fmt.Println(findStepArgs)

	combinedOutput := ""
	for _, location := range findStepArgs.ScanLocations {
		command := BuildFindCommand(location, findStepArgs.ScanFlag, findStepArgs.ScanPattern, findStepArgs.TargetTypes)
		fmt.Println(command)

		output, err := client.RunCommand(command)
		if err != nil {
			fmt.Println(err.Error())
			continue
		}

		combinedOutput += output + "\n"
	}

	fmt.Println(combinedOutput)

	return combinedOutput, nil
}

func BuildFindCommand(ScanLocation string, ScanFlag string, ScanPattern string, TargetTypes []string) string {
	builder := commandbuilder.GetCommandBuilder()
	builder.SetCommandName("find")
	builder.SetCommand("find")

	// Locations Params
	builder.AddParameter("'" + ScanLocation + "'")

	// Scanning Pattern Params
	builder.AddParameter(ScanFlag + " '" + ScanPattern + "'")

	//Scan Target Params
	builder.AddParameter("-type " + strings.Join(TargetTypes, ","))

	//Ignore and remove warnings
	builder.AddParameter("2>/dev/null")

	return builder.Build()
}

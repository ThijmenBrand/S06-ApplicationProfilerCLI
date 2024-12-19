package find

import (
	"fmt"
	"strings"

	log "github.com/sirupsen/logrus"

	"github.com/go-viper/mapstructure/v2"

	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/commands/commandbuilder"
	ct "sue.com/application-profiler/steprunner/steps/commandtypes"
	"sue.com/application-profiler/utils"
)

type FindStepFormat struct {
	ScanLocations     []string
	ScanFlag          string
	ScanPattern       string
	TargetTypes       []string
	PruneFinds        bool
	PostProcessFilter string
}

type FindOutput struct {
	PathList []string
}

func ExecuteFindCommand(args map[string]interface{}, client commands.ISudoClient, config map[string]interface{}) (*ct.CommandOutput, error) {
	findStepArgs := &FindStepFormat{}
	err := mapstructure.Decode(args, findStepArgs)
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
	}

	combinedOutput := ""
	firstPassed := false
	var failedToScan []string
	for _, location := range findStepArgs.ScanLocations {
		command := BuildFindCommand(location, findStepArgs.ScanFlag, findStepArgs.ScanPattern, findStepArgs.PruneFinds, findStepArgs.TargetTypes)
		output, err := client.RunCommand(command)
		if err != nil {
			log.Warnf("skipping path due to failure to run scan on '%s'. %s\n", location, err.Error())
			failedToScan = append(failedToScan, location)
			continue
		}

		if output != "" {
			if !firstPassed {
				firstPassed = true
			} else {
				combinedOutput += "\n"
			}
			combinedOutput += output
		}
	}

	if findStepArgs.PostProcessFilter != "" {
		rawOutputs := strings.Split(combinedOutput, "\n")
		combinedOutput = ""
		for _, row := range rawOutputs {
			isMatch, err := utils.CheckRegexMatch(row, findStepArgs.PostProcessFilter)
			if err != nil {
				return ct.GetEmptyCommandOutput(), fmt.Errorf("failed process filter regex: %s", err.Error())
			}
			if isMatch {
				combinedOutput += row + "\n"
			}
		}
	}

	failureMessage := ""
	if len(failedToScan) > 0 {
		failureMessage = "failed to scan the following paths:\n - "
		failureMessage += strings.Join(failedToScan, "\n - ")
		failureMessage += "\n see logs for details."
	}

	return &ct.CommandOutput{
		RawOutput: combinedOutput,
		OutputObject: &FindOutput{
			PathList: strings.Split(combinedOutput, "\n"),
		},
		FailureMessage: failureMessage,
	}, nil
}

func BuildFindCommand(ScanLocation string, ScanFlag string, ScanPattern string, PruneFinds bool, TargetTypes []string) string {
	builder := commandbuilder.GetCommandBuilder()
	builder.SetCommandName("find")
	builder.SetCommand("find")

	// Locations Params
	builder.AddParameter("'" + ScanLocation + "'")

	// Scanning Pattern Params
	builder.AddParameter(ScanFlag + " '" + ScanPattern + "'")

	// Add prune flag if configured
	if PruneFinds {
		builder.AddParameter("-prune")
	}

	//Scan Target Params
	builder.AddParameter("-type " + strings.Join(TargetTypes, ","))

	//Ignore and remove warnings
	builder.AddParameter("2>/dev/null")

	return builder.Build()
}

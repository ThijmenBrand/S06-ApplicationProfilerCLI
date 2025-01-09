package builtin

import (
	"fmt"
	"strings"

	log "github.com/sirupsen/logrus"

	"sue.com/application-profiler/commandbuilder"
	"sue.com/application-profiler/connectionmodule"
	ct "sue.com/application-profiler/steprunner/steps/commandtypes"
	"sue.com/application-profiler/utils"
)

type findStepFormat struct {
	ScanLocations     []string
	ScanFlag          string
	ScanPattern       string
	TargetTypes       []string
	PruneFinds        bool
	PostProcessFilter string
}

type findOutput struct {
	PathList []string
}

func ExecuteFindCommand(args map[string]interface{}, client connectionmodule.SudoClient, config map[string]interface{}) (*ct.CommandOutput, error) {
	cmdOutput, findStepArgs, ok := utils.ParseStepArguments[findStepFormat](args)
	if !ok {
		return cmdOutput, nil
	}

	combinedOutput := ""      // declare the output in string, as slice arent support for stepFunc
	firstPassed := false      // debouncer
	var failedToScan []string // paths or locations where scanning fails
	for _, location := range findStepArgs.ScanLocations {
		// splits scan locations into seperate find commands due to issue when combined.
		command := buildFindCommand(location, findStepArgs.ScanFlag, findStepArgs.ScanPattern, findStepArgs.PruneFinds, findStepArgs.TargetTypes)
		output, err := client.RunCommand(command)
		if err != nil {
			log.Warnf("skipping path due to failure to run scan on '%s'. %s\n", location, err.Error())
			failedToScan = append(failedToScan, location)
			continue
		}

		// adds new line for every other new finds except for the first line.
		if output != "" {
			if !firstPassed {
				firstPassed = true
			} else {
				combinedOutput += "\n"
			}
			combinedOutput += output
		}
	}

	// regex filtering to the output if needed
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

	// generate failure message is there is any locations that failed to be scanned
	failureMessage := ""
	if len(failedToScan) > 0 {
		failureMessage = "failed to scan the following paths:\n - "
		failureMessage += strings.Join(failedToScan, "\n - ")
		failureMessage += "\n see logs for details."
	}

	return &ct.CommandOutput{
		RawOutput: combinedOutput,
		OutputObject: &findOutput{
			PathList: strings.Split(combinedOutput, "\n"),
		},
		FailureMessage: failureMessage,
	}, nil
}

// builds the find command
// -> find '[Scan Location]' [Scan Flag] '[Scan Pattern]' -prune -type [Target Types] 2>/dev/null
func buildFindCommand(ScanLocation string, ScanFlag string, ScanPattern string, PruneFinds bool, TargetTypes []string) string {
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

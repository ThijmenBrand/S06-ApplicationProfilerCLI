package builtin

import (
	"strings"

	log "github.com/sirupsen/logrus"

	"sue.com/application-profiler/commandbuilder"
	"sue.com/application-profiler/connectionmodule"
	step_utils "sue.com/application-profiler/steprunner/steps/utils"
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

func ExecuteFindCommand(args map[string]interface{}, client connectionmodule.SudoClient, config map[string]interface{}) (*step_utils.CommandOutput, error) {
	cmdOutput, findStepArgs, ok := step_utils.ParseStepArguments[findStepFormat](args)
	if !ok {
		return cmdOutput, nil
	}

	combinedOutput, failedToScan := runFindCommands(findStepArgs, client)

	combinedOutput = applyPostProcessFilter(combinedOutput, findStepArgs.PostProcessFilter)

	failureMessage := generateFailureMessage(failedToScan)

	return step_utils.CreateCommandOutput(combinedOutput, strings.Split(combinedOutput, "\n"), failureMessage), nil
}

func runFindCommands(findStepArgs *findStepFormat, client connectionmodule.SudoClient) (string, []string) {
	combinedOutput := ""
	firstPassed := false
	var failedToScan []string
	for _, location := range findStepArgs.ScanLocations {
		command := buildFindCommand(location, findStepArgs.ScanFlag, findStepArgs.ScanPattern, findStepArgs.PruneFinds, findStepArgs.TargetTypes)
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
	return combinedOutput, failedToScan
}

func applyPostProcessFilter(combinedOutput, postProcessFilter string) string {
	if postProcessFilter == "" {
		return combinedOutput
	}

	rawOutputs := strings.Split(combinedOutput, "\n")
	combinedOutput = ""
	for _, row := range rawOutputs {
		isMatch, err := utils.CheckRegexMatch(row, postProcessFilter)
		if err != nil {
			log.Errorf("failed process filter regex: %s", err.Error())
			return ""
		}
		if isMatch {
			combinedOutput += row + "\n"
		}
	}
	return combinedOutput
}

func generateFailureMessage(failedToScan []string) string {
	if len(failedToScan) == 0 {
		return ""
	}
	failureMessage := "failed to scan the following paths:\n - "
	failureMessage += strings.Join(failedToScan, "\n - ")
	failureMessage += "\n see logs for details."
	return failureMessage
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

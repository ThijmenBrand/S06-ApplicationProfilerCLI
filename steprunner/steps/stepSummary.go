package steps

import (
	"fmt"
	"strings"

	"github.com/fatih/color"
	"github.com/rodaine/table"
	log "github.com/sirupsen/logrus"
)

func BuildSummary(output []*StepOutput) error {
	isDebug := (log.GetLevel() == log.DebugLevel)
	fmt.Printf("\n")
	fmt.Println("[ Step Output & Summary ]")

	var tbl table.Table
	if !isDebug {
		tbl = table.New("Step", "Name", "Output", "Status")
	} else {
		tbl = table.New("Step", "Name", "Type", "Output", "Status")
	}
	headerFmt := color.New(color.FgHiCyan, color.Underline).SprintfFunc()
	tbl.WithHeaderFormatter(headerFmt)

	for index, step := range output {
		if !isDebug {
			tbl.AddRow(index+1, step.StepName, strings.TrimSpace(step.Output.RawOutput), formatByStatus(step.Output.FailureMessage, step.StepStatus, true))
		} else {
			tbl.AddRow(index+1, step.StepName, step.StepType, strings.TrimSpace(step.Output.RawOutput), formatByStatus(step.Output.FailureMessage, step.StepStatus, true))
		}
	}

	tbl.Print()

	return nil
}

func formatByStatus(text string, status RunStatus, addIcon bool) string {
	icon := ""
	switch status {
	case SuccessStatus:
		if addIcon {
			icon = "[✓] "
		}
		if text == "" {
			text = "successful"
		}
		printer := color.New(color.FgHiGreen).SprintfFunc()
		return printer(icon + text)
	case SomeFailureStatus:
		if addIcon {
			icon = "[!] "
		}
		if text == "" {
			text = "some failure(s) occured. see logs."
		}
		printer := color.New(color.FgHiYellow).SprintfFunc()
		return printer(icon + text)
	default:
		if addIcon {
			icon = "[X] "
		}
		if text == "" {
			text = "failure(s) occured. see logs."
		}
		printer := color.New(color.FgHiRed).SprintfFunc()
		return printer(icon + text)
	}
}

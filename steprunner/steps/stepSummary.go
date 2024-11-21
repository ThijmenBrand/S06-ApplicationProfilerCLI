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
	_ = isDebug
	fmt.Println()
	fmt.Println("---- [ Printing Step Outputs ] ----")

	var tbl table.Table
	if !isDebug {
		tbl = table.New("", "name", "output", "status")
	} else {
		tbl = table.New("", "name", "type", "output", "status")
	}
	headerFmt := color.New(color.FgHiCyan, color.Underline).SprintfFunc()
	tbl.WithHeaderFormatter(headerFmt)

	for index, step := range output {
		if !isDebug {
			tbl.AddRow(index+1, step.StepName, strings.TrimSpace(step.Output), formatByStatus(step.FailureSummary, step.StepStatus, true))
		} else {
			tbl.AddRow(index+1, step.StepName, step.StepType, strings.TrimSpace(step.Output), formatByStatus(step.FailureSummary, step.StepStatus, true))
		}
	}

	tbl.Print()

	return nil
}

func formatByStatus(text string, status StepStatus, addIcon bool) string {
	icon := ""
	switch status {
	case SuccessStatus:
		if addIcon {
			icon = "[✓] "
		}
		printer := color.New(color.FgHiGreen).SprintfFunc()
		return printer(icon + text)
	case SomeFailureStatus:
		if addIcon {
			icon = "[!] "
		}
		printer := color.New(color.FgHiYellow).SprintfFunc()
		return printer(icon + text)
	default:
		if addIcon {
			icon = "[X] "
		}
		printer := color.New(color.FgHiRed).SprintfFunc()
		return printer(icon + text)
	}
}

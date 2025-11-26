package steps

import (
	"fmt"
	"strings"

	"github.com/fatih/color"
	"github.com/rodaine/table"
	log "github.com/sirupsen/logrus"
)

// build and display the output summary of the program after running
func BuildSummary(output []*StepOutput) {
	isDebug := (log.GetLevel() == log.DebugLevel)
	fmt.Printf("\n")
	fmt.Println("[ Step Output & Summary ]")

	// declare the table to be displayed and their columns
	var tbl table.Table
	if !isDebug {
		tbl = table.New("Step", "Name", "Output", "Status")
	} else {
		tbl = table.New("Step", "Name", "Type", "Output", "Status")
	}
	headerFmt := color.New(color.FgHiCyan, color.Underline).SprintfFunc()
	tbl.WithHeaderFormatter(headerFmt)

	// declare the rows for the table
	for index, step := range output {
		printString := cutString(strings.TrimSpace(step.Output.RawOutput), 20)

		if !isDebug {
			tbl.AddRow(index+1, step.StepName, printString, formatByStatus(step.Output.FailureMessage, step.StepStatus, true))
		} else {
			tbl.AddRow(index+1, step.StepName, step.StepType, printString, formatByStatus(step.Output.FailureMessage, step.StepStatus, true))
		}
	}

	tbl.Print() // print table
}

// format the summary message icon and color based on status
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

func cutString(str string, length int) string {
	if len(str) > length {
		return str[:length] + "..."
	}
	return str
}

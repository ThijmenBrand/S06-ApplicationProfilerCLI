package steps

import (
	"github.com/melbahja/goph"
	"sue.com/application-profiler/steprunner/steps/cat"
)

type StepFunc func(map[string]interface{}, *goph.Client) (string, error)

var NameCommandMap = map[string]StepFunc{
	"builtin.steps.cat": cat.Execute,
}

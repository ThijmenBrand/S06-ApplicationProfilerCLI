package steps

import step_utils "sue.com/application-profiler/steprunner/steps/utils"

type RunStatus int

const (
	SuccessStatus     RunStatus = 0
	SomeFailureStatus RunStatus = 1
	FailureStatus     RunStatus = 2
)

type StepOutput struct {
	StepId     string
	StepName   string
	StepType   string
	StepStatus RunStatus
	Output     step_utils.CommandOutput
}

type StepFile struct {
	OS    string               `yaml:"os"`
	Steps []BaseStepDefinition `yaml:"steps"`
}

type BaseStepDefinition struct {
	Name        string                 `yaml:"name"`
	Step        map[string]interface{} `yaml:",inline"`
	Output      string                 `yaml:"out"`
	Condition   string                 `yaml:"condition"`
	FailOnError bool                   `yaml:"failOnError"`
}

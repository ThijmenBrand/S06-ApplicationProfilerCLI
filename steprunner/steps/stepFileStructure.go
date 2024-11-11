package steps

type StepFile struct {
	OS    string               `yaml:"os"`
	Steps []BaseStepDefinition `yaml:"steps"`
}

type BaseStepDefinition struct {
	Name      string                 `yaml:"name"`
	Step      map[string]interface{} `yaml:",inline"`
	Output    string                 `yaml:"out"`
	Condition string                 `yaml:"condition"`
}

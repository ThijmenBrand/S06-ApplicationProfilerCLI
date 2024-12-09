package docker

import (
	"fmt"

	"sue.com/application-profiler/configuration"
	"sue.com/application-profiler/docker/layers"
	"sue.com/application-profiler/steprunner/steps"
	determinelangue "sue.com/application-profiler/steprunner/steps/determineLangue"

	log "github.com/sirupsen/logrus"
)

func BuildImage(output []*steps.StepOutput, config map[string]interface{}) error {
	fmt.Println("Building image")

	languageStepOutput := steps.GetOutputByStepname(steps.DetermineLanguageCommand, output)
	if languageStepOutput == nil {
		return fmt.Errorf("could not find language step output")
	}

	languageConfig, err := configuration.GetLanguageConfig(languageStepOutput.Output.OutputObject.(*determinelangue.DetermineLanguageOutput).Language)
	if err != nil {
		return fmt.Errorf("could not get language config for %s", languageStepOutput.Output.OutputObject.(*determinelangue.DetermineLanguageOutput).Language)
	}

	for _, layer := range layers.Layers {
		if !layer.TestRequirements(output, languageConfig) {
			if layer.LayerRequired {
				return fmt.Errorf("layer %s is required but requirements are not met", layer.LayerName)
			}

			log.Warnf("Skipping layer %s as requirements are not met, this could cause problems for the image", layer.LayerName)
		}

		result := layer.CreateLayer().Build()
		fmt.Println(result)
	}

	return nil

}

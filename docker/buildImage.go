package docker

import (
	"fmt"

	"sue.com/application-profiler/configuration"
	"sue.com/application-profiler/docker/layers"
	"sue.com/application-profiler/steprunner/steps"
	determinelangue "sue.com/application-profiler/steprunner/steps/determineLangue"
	"sue.com/application-profiler/utils"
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

	imageConfig, err := configuration.LoadDockerfileTemplate(languageConfig.Language)
	if err != nil {
		return fmt.Errorf("could not load dockerfile template for %s", languageConfig.Language)
	}

	// Build the dockerfile
	for _, layerConfig := range imageConfig.Layers {
		for name, args := range layerConfig {

			layerFunc, ok := layers.Layers[name]
			if !ok {
				return fmt.Errorf("layer %s not found", name)
			}

			err := utils.SubstituteStepVariables(&args, config)
			if err != nil {
				return fmt.Errorf("error substituting variables in layer %s: %s", name, err)
			}

			layer, err := layerFunc(&args, config)
			if err != nil {
				return fmt.Errorf("error building layer %s: %s", name, err)
			}

			fmt.Println(layer.Layer)

		}
	}

	return nil

}

package docker

import (
	"fmt"

	log "github.com/sirupsen/logrus"
	"sue.com/application-profiler/configurationmodule"
	"sue.com/application-profiler/connectionmodule"
	"sue.com/application-profiler/steprunner/steps/builtin/docker/layers"
	"sue.com/application-profiler/utils"

	ct "sue.com/application-profiler/steprunner/steps/commandtypes"
)

type constructDockerfileParams struct {
	Language string
	Output   string
	Config   map[string]interface{}
}

type determineLanguageOutput struct {
	NumLayers int
}

func BuildDockerfileCommand(args map[string]interface{}, sudoClient connectionmodule.SudoClient, config map[string]interface{}) (*ct.CommandOutput, error) {
	cmdOutput, parameters, ok := utils.ParseStepArguments[constructDockerfileParams](args)
	if !ok {
		return cmdOutput, nil
	}

	// load the docker file template
	imageConfig, err := configurationmodule.LoadDockerfileTemplate(parameters.Language)
	if err != nil {
		return ct.GetEmptyCommandOutput(), fmt.Errorf("could not load dockerfile template for %s", parameters.Language)
	}

	// delete existing Dockerfile to be overwitten
	utils.DeleteFile(parameters.Output + "/Dockerfile")

	// Build the dockerfile
	layerCount := 0
	for _, layerConfig := range imageConfig.Layers {
		for name, args := range layerConfig {

			// check if said layer function is defined in the layer config
			layerFunc, ok := layers.Layers[name]
			if !ok {
				log.Errorf("layer %s not found", name)
				continue
			}

			// subtitute string in the layer config as defined in the user config
			err := utils.SubstituteStepVariables(&args, config)
			if err != nil {
				log.Errorf("error building layer %s: %s", name, err)
				continue
			}

			log.Debugf("Building layer %s", name)

			// Run said layer function
			layer, err := layerFunc(&args, config)
			if err != nil {
				log.Errorf("error building layer %s: %s", name, err)
				continue
			}

			// Write built layer into the Dockerfile file
			utils.WriteToFile(parameters.Output+"/Dockerfile", layer.Layer)
			layerCount++
		}
	}

	// construct the failure message if any warn or fails occured
	failureMessage := ""
	if layerCount == 0 {
		failureMessage = "No layers built"
	}
	if layerCount != len(imageConfig.Layers) {
		failureMessage = fmt.Sprintf("Only %d layers built", layerCount)
	}

	return &ct.CommandOutput{
		RawOutput: fmt.Sprint(layerCount) + " from " + fmt.Sprint(len(imageConfig.Layers)) + " layers built",
		OutputObject: &determineLanguageOutput{
			NumLayers: layerCount,
		},
		FailureMessage: failureMessage,
	}, nil
}

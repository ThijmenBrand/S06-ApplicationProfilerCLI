package docker

import (
	"fmt"

	log "github.com/sirupsen/logrus"
	"sue.com/application-profiler/configurationmodule"
	"sue.com/application-profiler/connectionmodule"
	"sue.com/application-profiler/steprunner/steps/builtin/docker/layers"
	step_utils "sue.com/application-profiler/steprunner/steps/utils"
	"sue.com/application-profiler/utils"
)

type constructDockerfileParams struct {
	Language string
	Output   string
	Config   map[string]interface{}
}

type determineLanguageOutput struct {
	NumLayers int
}

func BuildDockerfileCommand(args map[string]interface{}, sudoClient connectionmodule.SudoClient, config map[string]interface{}) (*step_utils.CommandOutput, error) {
	cmdOutput, parameters, ok := step_utils.ParseStepArguments[constructDockerfileParams](args)
	if !ok {
		return cmdOutput, nil
	}

	// load the docker file template
	imageConfig, err := configurationmodule.LoadDockerfileTemplate(parameters.Language)
	if err != nil {
		return step_utils.GetEmptyCommandOutput(), fmt.Errorf("could not load dockerfile template for %s", parameters.Language)
	}

	// delete existing Dockerfile to be overwitten
	utils.DeleteFile(parameters.Output + "/Dockerfile")

	// Build the dockerfile
	layerCount := buildDockerfileLayers(imageConfig.Layers, config, parameters.Output)

	// construct the failure message if any warn or fails occured
	failureMessage := constructFailureMessage(layerCount, len(imageConfig.Layers))

	return step_utils.CreateCommandOutput(fmt.Sprint(layerCount)+" from "+fmt.Sprint(len(imageConfig.Layers))+" layers built", &determineLanguageOutput{
		NumLayers: layerCount,
	}, failureMessage), nil
}

func buildDockerfileLayers(layersConfig []map[string]map[string]interface{}, config map[string]interface{}, outputPath string) int {
	layerCount := 0
	for _, layerConfig := range layersConfig {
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
			utils.WriteToFile(outputPath+"/Dockerfile", layer.Layer)
			layerCount++
		}
	}
	return layerCount
}

func constructFailureMessage(layerCount, totalLayers int) string {
	if layerCount == 0 {
		return "No layers built"
	}
	if layerCount != totalLayers {
		return fmt.Sprintf("Only %d layers built", layerCount)
	}
	return ""
}

package docker

import (
	"fmt"

	"github.com/mitchellh/mapstructure"
	log "github.com/sirupsen/logrus"
	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/configuration"
	"sue.com/application-profiler/steprunner/steps/docker/layers"
	"sue.com/application-profiler/utils"

	ct "sue.com/application-profiler/steprunner/steps/commandtypes"
)

type constructDockerfileParams struct {
	Language string
	Output   string
	Config   map[string]interface{}
}

type DetermineLanguageOutput struct {
	NumLayers int
}

func BuildDockerfileCommand(args map[string]interface{}, sudoClient commands.SudoClient, config map[string]interface{}) (*ct.CommandOutput, error) {
	parameters := &constructDockerfileParams{}
	err := mapstructure.Decode(args, parameters)
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
	}

	imageConfig, err := configuration.LoadDockerfileTemplate(parameters.Language)
	if err != nil {
		return ct.GetEmptyCommandOutput(), fmt.Errorf("could not load dockerfile template for %s", parameters.Language)
	}

	utils.DeleteFile(parameters.Output + "/Dockerfile")

	// Build the dockerfile
	layerCount := 0
	for _, layerConfig := range imageConfig.Layers {
		for name, args := range layerConfig {

			layerFunc, ok := layers.Layers[name]
			if !ok {
				return ct.GetEmptyCommandOutput(), fmt.Errorf("layer %s not found", name)
			}

			err := utils.SubstituteStepVariables(&args, config)
			if err != nil {
				return ct.GetEmptyCommandOutput(), fmt.Errorf("error substituting variables in layer %s: %s", name, err)
			}

			log.Debugf("Building layer %s", name)

			layer, err := layerFunc(&args, config)
			if err != nil {
				return ct.GetEmptyCommandOutput(), fmt.Errorf("error building layer %s: %s", name, err)
			}

			utils.WriteToFile(parameters.Output+"/Dockerfile", layer.Layer)
			layerCount++
		}
	}

	failureMessage := ""
	if layerCount == 0 {
		failureMessage = "No layers built"
	}
	if layerCount != len(imageConfig.Layers) {
		failureMessage = fmt.Sprintf("Only %d layers built", layerCount)
	}

	return &ct.CommandOutput{
		RawOutput: fmt.Sprint(layerCount) + " from " + fmt.Sprint(len(imageConfig.Layers)) + " layers built",
		OutputObject: &DetermineLanguageOutput{
			NumLayers: layerCount,
		},
		FailureMessage: failureMessage,
	}, nil
}

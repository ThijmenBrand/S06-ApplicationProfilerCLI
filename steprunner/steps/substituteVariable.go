package steps

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/go-viper/mapstructure/v2"
	"sue.com/application-profiler/utils"
)

func SubstituteStepVariables(step BaseStepDefinition, config map[string]interface{}) (BaseStepDefinition, error) {
	var test = map[string]interface{}{}
	mapstructure.Decode(step, &test)

	err := substituteVariablesInMapRecursive(test, config)
	if err != nil {
		return BaseStepDefinition{}, err
	}

	mapstructure.Decode(test, &step)

	return step, nil
}

func substituteVariablesInMapRecursive(vars map[string]interface{}, config map[string]interface{}) error {
	for key, value := range vars {
		switch v := value.(type) {
		case string:
			modifiedStr, err := replaceVariable(v, config)
			if err != nil {
				return err
			}
			vars[key] = modifiedStr
		case map[string]interface{}:
			if err := substituteVariablesInMapRecursive(v, config); err != nil {
				return err
			}
		case []interface{}:
			for i, item := range v {
				if str, ok := item.(string); ok {
					modifiedStr, err := replaceVariable(str, config)
					if err != nil {
						return err
					}
					v[i] = modifiedStr
				} else if nestedMap, ok := item.(map[string]interface{}); ok {
					if err := substituteVariablesInMapRecursive(nestedMap, config); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}

func replaceVariable(str string, config map[string]interface{}) (string, error) {
	re := regexp.MustCompile(`{{\s*([^{}\s]+)\s*}}`)
	matches := re.FindAllStringSubmatch(str, -1)

	for _, match := range matches {
		if len(match) < 2 {
			continue
		}

		varName := match[1]
		varValue, err := utils.GetValueFromPath(config, varName)
		if err != nil {
			return "", fmt.Errorf("Failed to replace variable in config: %v", varName)
		}

		str = strings.ReplaceAll(str, match[0], fmt.Sprintf("%v", varValue))
	}

	return str, nil
}

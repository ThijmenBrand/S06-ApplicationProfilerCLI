package utils

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/go-viper/mapstructure/v2"
)

func SubstituteStepVariables[T interface{}](step *T, config map[string]interface{}) error {
	var tempMap = map[string]interface{}{}
	mapstructure.Decode(step, &tempMap)

	err := substituteVariablesInMapRecursive(tempMap, config)
	if err != nil {
		return err
	}

	mapstructure.Decode(tempMap, &step)

	return nil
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

func replaceVariable(str string, config map[string]interface{}) (interface{}, error) {
	re := regexp.MustCompile(`{{\s*([^{}\s]+)\s*}}`)
	matches := re.FindAllStringSubmatch(str, -1)

	if len(matches) == 0 {
		return str, nil
	}

	var returnValue interface{} = str

	for _, match := range matches {
		if len(match) < 2 {
			continue
		}

		varName := match[1]
		varValue, err := GetValueFromPath(config, varName)
		if err != nil {
			return "", fmt.Errorf("failed to replace variable in config: %v", varName)
		}

		if strings.Trim(str, "\"") != strings.Trim(match[0], "\"") {
			returnValue = strings.ReplaceAll(returnValue.(string), match[0], fmt.Sprintf("%v", varValue))
		} else {
			returnValue = varValue.Interface()

		}
	}

	return returnValue, nil
}

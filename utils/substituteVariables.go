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

	ItterateMapRecursive(tempMap, func(key any, value string, structure any) error {
		return replaceVariable(key, value, structure, config)
	})

	mapstructure.Decode(tempMap, &step)

	return nil
}

func replaceVariable(key any, value string, originStructure any, config map[string]interface{}) error {
	//find all variable names in the string
	re := regexp.MustCompile(`{{\s*([^{}\s]+)\s*}}`)
	matches := re.FindAllStringSubmatch(value, -1)

	//if there are no variables in the string, return
	if len(matches) == 0 {
		return nil
	}

	var returnValue interface{} = value

	//loop over the individual variables in the string
	for _, match := range matches {
		//a match has the full {{varname}} and the varname in an array
		//if this is not the case, if there is only one or is empty, continue
		//this should not happen, but just in case
		if len(match) < 2 {
			continue
		}

		varName := match[1]
		//Get the corresponding variable value from the config
		varValue, err := GetValueFromPath(config, varName)
		if err != nil {
			return fmt.Errorf("failed to replace variable in config: %v", varName)
		}

		//if the variable is inside a larger string, like a sentance or a path, replace it as string in that longer string
		if strings.Trim(value, "\"") != strings.Trim(match[0], "\"") {
			returnValue = strings.ReplaceAll(returnValue.(string), match[0], fmt.Sprintf("%v", varValue))
			//else, keep the variable value as the type it is.
		} else {
			returnValue = varValue.Interface()
		}
	}

	return ReplaceVarInOriginStructure(key, returnValue, originStructure)
}

func ReplaceVarInOriginStructure(key any, value any, originStructure interface{}) error {
	//originstructure is an interface with inside a map or an array, so we need to get that inner map or array

	if originMap, ok := originStructure.(map[string]interface{}); ok {
		originMap[key.(string)] = value
		return nil
	}

	// check if originStructure is an array
	if originArray, ok := originStructure.([]interface{}); ok {
		originArray[key.(int)] = value
		return nil
	}

	return fmt.Errorf("originStructure is not a map or an array")
}

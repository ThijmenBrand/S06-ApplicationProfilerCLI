package steps

import (
	"fmt"
	"regexp"
	"strings"

	"sue.com/application-profiler/utils"
)

// Function that substitutes variables in the form {{ variable}} in the input map of vars with a static string
func SubstituteVariables(vars map[string]interface{}, config map[string]interface{}) error {
	re := regexp.MustCompile(`{{\s*([^{}\s]+)\s*}}`)

	//Iterate over the map of vars
	for key, value := range vars {
		//If the value is a string and contains a variable, replace the variable with the input string
		str, ok := value.(string)
		if !ok {
			continue
		}

		matches := re.FindAllStringSubmatch(str, -1)
		for _, match := range matches {
			if len(match) < 2 {
				continue
			}

			varName := match[1]
			varValue, err := utils.GetValueFromPath(config, varName)
			if err != nil {
				return fmt.Errorf("could not find variable %s in config", varName)
			}

			str = strings.ReplaceAll(str, match[0], fmt.Sprintf("%v", varValue))
		}

		vars[key] = str
	}

	return nil
}

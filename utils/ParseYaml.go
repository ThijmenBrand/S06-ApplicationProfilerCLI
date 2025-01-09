package utils

import (
	"fmt"
	"os"
	"reflect"
	"strings"

	"gopkg.in/yaml.v3"
)

func GetValueFromPath(data map[string]interface{}, path string) (reflect.Value, error) {
	keys := strings.Split(path, ".")

	for i, key := range keys {
		keys[i] = strings.ToLower(key)
	}

	//get the value out of the data struct by following the path
	current := reflect.ValueOf(data)
	for _, key := range keys {
		// return data element if its a pointer
		if current.Kind() == reflect.Ptr {
			current = current.Elem()
		}

		// if its a map type then
		if current.Kind() == reflect.Map {
			found := false
			for _, mapKey := range current.MapKeys() {
				// check for matching keys
				if strings.ToLower(mapKey.String()) == key {
					current = current.MapIndex(mapKey)
					found = true
					break
				}
			}

			// if no matching keys are found
			if !found {
				return reflect.Value{}, fmt.Errorf("could not find key %s in map", key)
			}

			// set current map if not empty or invalid
			if current.Kind() != reflect.Invalid {
				current = current.Elem()
				continue
			}

			return current, fmt.Errorf("could not find key %s in map", key)
		}
	}

	return current, nil
}

func ParseYamlFromFile(filePath string, targetStruct interface{}) {
	yamlFile, err := os.ReadFile(filePath)
	if err != nil {
		panic("Could not read file on path: " + filePath)
	}

	// set yaml file content into the target struct structure
	err = yaml.Unmarshal(yamlFile, targetStruct)
	if err != nil {
		panic("Could not parse yaml")
	}
}

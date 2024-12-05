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

	//get the value out of the data struct by following the path
	current := reflect.ValueOf(data)
	for _, key := range keys {
		if current.Kind() == reflect.Ptr {
			current = current.Elem()
		}

		if current.Kind() == reflect.Map {
			current = current.MapIndex(reflect.ValueOf(key))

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

	err = yaml.Unmarshal(yamlFile, targetStruct)
	if err != nil {
		panic("Could not parse yaml")
	}
}

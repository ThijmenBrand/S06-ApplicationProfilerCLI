package utils

import (
	"os"
	"reflect"
	"strings"

	"gopkg.in/yaml.v3"
)

func GetValueFromPath(data map[string]interface{}, path string) (interface{}, error) {
	keys := strings.Split(path, ".")

	//get the value out of the data struct by following the path
	current := reflect.ValueOf(data)
	for _, key := range keys {
		if current.Kind() == reflect.Ptr {
			current = current.Elem()
		}

		if current.Kind() == reflect.Map {
			current = current.MapIndex(reflect.ValueOf(key))
			current = current.Elem()

			continue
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

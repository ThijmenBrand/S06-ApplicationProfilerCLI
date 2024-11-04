package utils

import (
	"errors"
	"fmt"
	"reflect"
)

func SetField(obj interface{}, name string, value interface{}) error {
	structValue := reflect.ValueOf(obj)
	if structValue.Kind() == reflect.Ptr {
		structValue = structValue.Elem()
	}
	structFieldValue := structValue.FieldByName(name)

	if !structFieldValue.IsValid() {
		return fmt.Errorf("no such field: %s in obj", name)
	}

	if !structFieldValue.CanSet() {
		return fmt.Errorf("cannot set %s field value", name)
	}

	structFieldType := structFieldValue.Type()
	val := reflect.ValueOf(value)
	if structFieldType != val.Type() {
		return errors.New("provided value type didn't match obj field type")
	}

	structFieldValue.Set(val)
	return nil
}

func FillStruct(argumentMap map[string]interface{}, targetStruct interface{}) error {
	for key, value := range argumentMap {
		key = ToCamelCase(key)
		err := SetField(targetStruct, key, value)
		if err != nil {
			return err
		}
	}

	return nil
}

func ToCamelCase(name string) string {
	if name == "" {
		return ""
	}

	runes := []rune(name)
	runes[0] = []rune(string(runes[0]))[0] - 32
	return string(runes)
}

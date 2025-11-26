package utils

func ItterateMapRecursive(vars map[string]interface{}, callback func(key any, value string, structure any) error) error {
	for key, value := range vars {
		if err := HandleValue(key, value, vars, callback); err != nil {
			return err
		}
	}
	return nil
}

func HandleValue(key, value, structure any, callback func(key any, value string, structure any) error) error {
	switch v := value.(type) {
	case string:
		return callback(key, v, structure)
	case map[string]interface{}:
		return ItterateMapRecursive(v, callback)
	case []interface{}:
		return handleSlice(v, callback)
	}
	return nil
}

func handleSlice(slice []interface{}, callback func(key any, value string, structure any) error) error {
	for i, item := range slice {
		if str, ok := item.(string); ok {
			if err := callback(i, str, slice); err != nil {
				return err
			}
		} else if nestedMap, ok := item.(map[string]interface{}); ok {
			if err := ItterateMapRecursive(nestedMap, callback); err != nil {
				return err
			}
		}
	}
	return nil
}

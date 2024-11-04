package utils

import "os"

func FindFile(path string) error {
	//get the value out of the data struct by following the path
	_, err := os.Stat(path)
	if err != nil {
		return err
	}

	return nil
}

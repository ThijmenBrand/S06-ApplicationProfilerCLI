package packagemanager

import (
	"fmt"

	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/utils"
)

type PackageManagerArgs struct {
	Os string
}

func Execute(args map[string]interface{}, sudoClient commands.SudoClient) (string, error) {
	packagemanagerArgs := &PackageManagerArgs{}
	err := utils.FillStruct(args, packagemanagerArgs)
	if err != nil {
		return "", err
	}

	fmt.Println("running package manager for: ", packagemanagerArgs.Os)

	return "", nil
}

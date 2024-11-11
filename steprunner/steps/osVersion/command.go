package osversion

import (
	"fmt"

	"sue.com/application-profiler/commands"
)

func Execute(args map[string]interface{}, sudoClient commands.SudoClient) (string, error) {
	fmt.Println("Executing osVersion command")

	return "ubuntu", nil
}

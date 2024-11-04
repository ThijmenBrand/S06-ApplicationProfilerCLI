package commands

import (
	"github.com/melbahja/goph"
)

func RunCommand(client *goph.Client, command string) (string, error) {
	output, err := client.Run(command)

	if err != nil {
		return "", err
	}

	return string(output), nil
}

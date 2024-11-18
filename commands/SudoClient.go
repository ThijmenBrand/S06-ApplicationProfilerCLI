package commands

import (
	"fmt"

	log "github.com/sirupsen/logrus"

	"github.com/melbahja/goph"
)

type SudoClient struct {
	*goph.Client
	sudoPassword string
}

func (s *SudoClient) SetPassword(password string) {
	s.sudoPassword = password
}

func (g *SudoClient) RunCommand(command string) (string, error) {
	if g.sudoPassword != "" {
		command = fmt.Sprintf(`echo %s | sudo --prompt="" -S %s`, g.sudoPassword, command)
	}

	log.Debugf("Running command: %s", command)

	output, err := g.Run(command)

	if err != nil {
		return "", err
	}

	return string(output), nil
}

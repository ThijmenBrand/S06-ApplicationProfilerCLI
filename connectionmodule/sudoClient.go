package connectionmodule

import (
	"fmt"
	"strings"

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
	if g.sudoPassword == "" && !g.checkPasswordlessSudo() {
		return "", fmt.Errorf("sudo password is empty, and sudo is not passwordless")
	}

	// a way to run sudo command non-interactively
	command = fmt.Sprintf(`echo %s | sudo --prompt="" -S %s`, g.sudoPassword, command)

	log.Debugf("Running command: %s", command)

	output, err := g.Run(command)
	trimmedOutput := strings.Replace(string(output), "\n", "", -1)

	if err != nil {
		return "", err
	}

	return trimmedOutput, nil
}

func (client *SudoClient) GrantPasswordlessSudo(username string) error {
	if client.checkPasswordlessSudo() {
		return nil
	}

	command := fmt.Sprintf("sh -c 'echo \"%s ALL=(ALL) NOPASSWD:ALL\" >> /etc/sudoers.d/%s'", username, username)
	_, err := client.RunCommand(command)
	return err
}

func (client *SudoClient) RemovePasswordlessSudo(username string) error {
	if !client.checkPasswordlessSudo() {
		return nil
	}

	command := fmt.Sprintf("sudo rm /etc/sudoers.d/%s", username)
	_, err := client.RunCommand(command)
	return err
}

func (client *SudoClient) checkPasswordlessSudo() bool {
	_, err := client.Run("sudo -n true")
	if err != nil {
		log.Warn("sudo is not passwordless")
		return false
	}
	return true
}

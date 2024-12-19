package commands

import (
	"fmt"
	"strings"

	"golang.org/x/crypto/ssh"

	log "github.com/sirupsen/logrus"

	"github.com/melbahja/goph"
)

type ISudoClient interface {
	SetClient(client *goph.Client)
	SetPassword(password string)

	GetSSHClient() *ssh.Client
	GetClientUser() string
	GetNewSession() (*ssh.Session, error)
	CloseClient()

	RunCommand(command string) (string, error)
	GrantPasswordlessSudo(username string) error
	RemovePasswordlessSudo(username string) error
}

type SudoClient struct {
	*goph.Client
	sudoPassword string
}

func (sc *SudoClient) SetClient(client *goph.Client) {
	sc.Client = client
}

func (sc *SudoClient) SetPassword(password string) {
	sc.sudoPassword = password
}

func (sc *SudoClient) GetSSHClient() *ssh.Client {
	return sc.Client.Client
}

func (sc *SudoClient) GetClientUser() string {
	return sc.Client.User()
}

func (sc *SudoClient) GetNewSession() (*ssh.Session, error) {
	return sc.Client.NewSession()
}

func (sc *SudoClient) CloseClient() {
	err := sc.Close()
	if err != nil {
		log.Errorf("error closing client: %s", err)
	}
}

func (sc *SudoClient) RunCommand(command string) (string, error) {
	if sc.sudoPassword == "" && !sc.checkPasswordlessSudo() {
		return "", fmt.Errorf("sudo password is empty, and sudo is not passwordless")
	}

	command = fmt.Sprintf(`echo %s | sudo --prompt="" -S %s`, sc.sudoPassword, command)

	log.Debugf("Running command: %s", command)



	output, err := sc.Run(command)
	trimmedOutput := strings.Replace(string(output), "\n", "", -1)


	if err != nil {
		return "", err
	}

	return trimmedOutput, nil
}

func (sc *SudoClient) GrantPasswordlessSudo(username string) error {
	if sc.checkPasswordlessSudo() {
		return nil
	}

	command := fmt.Sprintf("sh -c 'echo \"%s ALL=(ALL) NOPASSWD:ALL\" >> /etc/sudoers.d/%s'", username, username)
	_, err := sc.RunCommand(command)
	return err
}

func (sc *SudoClient) RemovePasswordlessSudo(username string) error {
	if !sc.checkPasswordlessSudo() {
		return nil
	}

	command := fmt.Sprintf("sudo rm /etc/sudoers.d/%s", username)
	_, err := sc.RunCommand(command)
	return err
}

func (sc *SudoClient) checkPasswordlessSudo() bool {
	_, err := sc.Run("sudo -n true")
	if err != nil {
		log.Warn("sudo is not passwordless")
		return false
	}
	return true
}

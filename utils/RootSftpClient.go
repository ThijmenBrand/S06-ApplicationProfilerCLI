package utils

import (
	"github.com/pkg/sftp"
	"sue.com/application-profiler/commands"
)

func CreateRootSftpClient(client *commands.SudoClient) (*sftp.Client, error) {
	client.GrantPasswordlessSudo(client.Client.User())

	session, err := client.NewSession()
	if err != nil {
		return nil, err
	}

	stdin, err := session.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := session.StdoutPipe()
	if err != nil {
		return nil, err
	}

	err = session.Start("sudo /usr/lib/openssh/sftp-server")
	if err != nil {
		return nil, err
	}

	sftpClient, err := sftp.NewClientPipe(stdout, stdin)
	if err != nil {
		return nil, err
	}

	client.RemovePasswordlessSudo(client.Client.User())

	return sftpClient, nil
}

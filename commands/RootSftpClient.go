package commands

import (
	"github.com/pkg/sftp"
)

func CreateRootSftpClient(client ISudoClient) (*sftp.Client, error) {
	err := client.GrantPasswordlessSudo(client.GetClientUser())
	if err != nil {
		return nil, err
	}

	session, err := client.GetNewSession()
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

	return sftpClient, nil
}

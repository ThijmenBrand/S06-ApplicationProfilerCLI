package connectionmodule

import (
	"github.com/melbahja/goph"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

func Connect(username string, ipAddr string, usePassword bool, privateKeyPath string, privateKeyPhrase string) SudoClient {
	authMethod, err := getAuthMethod(usePassword, privateKeyPath, privateKeyPhrase)
	if err != nil {
		log.Fatalf("error getting authentication method: %s", err)
	}

	var client SudoClient
	client.SetPassword(viper.GetString("server.password"))
	client.Client, err = goph.New(username, ipAddr, authMethod)
	if err != nil {
		log.Fatalf("authentication method failed: %s", err)
	}

	log.Info("connected successfully")

	return client
}

func CloseConnection(client *goph.Client) {
	err := client.Close()
	if err != nil {
		log.Errorf("error closing client: %s", err)
	}
}

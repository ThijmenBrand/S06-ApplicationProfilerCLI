package connectionmodule

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/melbahja/goph"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

func getAuthMethod(usePassword bool, privateKeyPath string, privateKeyPhrase string) (goph.Auth, error) {
	// get password from the ENV
	if usePassword {
		password := os.Getenv(viper.GetString("env.password"))
		if password != "" {
			return goph.Password(password), nil
		}

		log.Warn("no password found in environment variable, trying other methods")
	}

	expandedKeyPath := getKeyPath(privateKeyPath)

	// set ssh key
	if expandedKeyPath != "" {
		auth, err := goph.Key(expandedKeyPath, privateKeyPhrase)
		if err == nil {
			return auth, nil
		}
	}

	return nil, fmt.Errorf("no authentication method found")
}

func getKeyPath(keyPath string) string {
	// split path
	if keyPath[0] == '~' {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			log.Errorf("failed to get home directory: %v\n", err)
			keyPath = "" //clear so no other attempts
		} else {
			keyPath = filepath.Join(homeDir, keyPath[2:]) //turn ~ to home dir
		}
	} else {
		keyPath = os.ExpandEnv(keyPath)
	}

	return expandKeyPath(keyPath)
}

func expandKeyPath(keyPath string) string {
	expandedKeyPath, err := filepath.Abs(keyPath)
	if err != nil {
		log.Errorf("failed to get absolute path: %v\n", err)
		expandedKeyPath = "" //clear so no other attempts
	}

	return expandedKeyPath
}

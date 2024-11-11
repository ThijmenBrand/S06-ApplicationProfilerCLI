package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/melbahja/goph"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"

	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/steprunner"
)

var serverIP string
var serverPort uint32
var username string
var password string       // could be redundant
var privateKeyPath string //ssh key path
var privateKeyPhrase string
var timeout int

// connectCmd represents the connect command
var connectCmd = &cobra.Command{
	Use:   "connect",
	Short: "Connect to server from config file or command",
	Long: `This command connects to a remote server using the config.yaml file inside the root folder of this application.

Alternatively you can use --ip/-ip, --port/-port, --user/-u to connect.`,
	Run: func(cmd *cobra.Command, args []string) {
		err := runConnect()
		if err != nil {
			fmt.Println("Error running connect command:", err)
			os.Exit(1)
		}
	},
}

func init() {
	rootCmd.AddCommand(connectCmd)

	//config file for viper
	viper.SetConfigName("config") // Config file name without extension
	viper.SetConfigType("yaml")   // Config file type
	viper.AddConfigPath(".")      // Path to look for the config file (current directory)

	//read config file
	if err := viper.ReadInConfig(); err != nil {
		fmt.Printf("Error reading config file: %v\n", err)
	} else {
		fmt.Println("Config file loaded successfully.")
	}

	//default values without config file
	viper.SetDefault("server.ip", "127.0.0.1")
	viper.SetDefault("server.port", "22")
	viper.SetDefault("server.user", "root")
	viper.SetDefault("server.timeout", 5)
	//ssh path
	viper.SetDefault("server.privateKey", "~/.ssh/id_rsa")
	viper.SetDefault("server.keyPhrase", "")
	//name of environment variable containing password for VM
	viper.SetDefault("env.password", "VM-password")

	//command flags
	pflag.StringVarP(&serverIP, "address", "a", viper.GetString("server.ip"), "IP address of the remote SSH server")
	pflag.Uint32VarP(&serverPort, "port", "p", viper.GetUint32("server.port"), "SSH port of the remote server")
	pflag.StringVarP(&username, "user", "u", viper.GetString("server.user"), "Username for SSH login")
	//password flag
	pflag.StringVarP(&password, "password", "P", os.Getenv(viper.GetString("env.password")), "Password for SSH login")
	//ssh path flag
	pflag.StringVarP(&privateKeyPath, "key", "k", viper.GetString("server.privateKey"), "Path to SSH private key file")
	pflag.StringVarP(&privateKeyPhrase, "phrase", "f", viper.GetString(""), "Phrase for SSH key")
	pflag.IntVarP(&timeout, "timeout", "d", viper.GetInt("server.timeout"), "Timeout duration (in seconds) for the SSH connection")

	// Bind flags to the command
	connectCmd.Flags().AddFlagSet(pflag.CommandLine)
}

func runConnect() error {
	// split path
	if privateKeyPath[0] == '~' {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			fmt.Printf("failed to get home directory: %v\n", err)
			privateKeyPath = "" //clear so no other attempts
		} else {
			privateKeyPath = filepath.Join(homeDir, privateKeyPath[2:]) //turn ~ to home dir
		}
	} else {
		privateKeyPath = os.ExpandEnv(privateKeyPath)
	}

	//expand env
	expandedKeyPath, err := filepath.Abs(privateKeyPath)
	if err != nil {
		fmt.Printf("failed to get absolute path: %v\n", err)
		expandedKeyPath = "" //clear so no other attempts
	}

	var authMethods []goph.Auth

	//ssh key
	if expandedKeyPath != "" {
		key, err := goph.Key(expandedKeyPath, privateKeyPhrase) // Passphrase or empty string
		if err != nil {
			fmt.Printf("failed to create key authentication: %v\n", err)
		} else {
			authMethods = append(authMethods, key) //add key to methods
		}
	}

	//password
	if password == "" {
		fmt.Println("password is empty")
	} else {

	}
	pwd := goph.Password(password)
	authMethods = append(authMethods, pwd)

	var sudoClient commands.SudoClient
	sudoClient.SetPassword(password)
	for _, auth := range authMethods {
		//try key first then password
		sudoClient.Client, err = goph.New(username, serverIP, auth)
		if err == nil {
			fmt.Println("connected successfully")
			break
		}
		fmt.Printf("authentication method failed: %v", err)
	}

	if err != nil {
		return err
	}
	defer func(client *goph.Client) {
		err := client.Close()
		if err != nil {
			fmt.Println(err)
		}
	}(sudoClient.Client)

	steprunner.ParseSteps(sudoClient)

	return nil
}

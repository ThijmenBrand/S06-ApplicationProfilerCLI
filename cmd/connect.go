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
var passwordFlag bool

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

	parseConfig()

	//command flags
	flagSet := pflag.NewFlagSet("connect", pflag.ExitOnError)
	flagSet.StringVarP(&serverIP, "address", "a", viper.GetString("server.ip"), "IP address of the remote SSH server")
	flagSet.Uint32VarP(&serverPort, "port", "p", viper.GetUint32("server.port"), "SSH port of the remote server")
	flagSet.StringVarP(&username, "user", "u", viper.GetString("server.user"), "Username for SSH login")
	//password flag
	flagSet.BoolVarP(&passwordFlag, "passwordFlag", "P", false, "Use password instead of key.")
	//ssh path flag
	flagSet.StringVarP(&privateKeyPath, "key", "k", viper.GetString("server.privateKey"), "Path to SSH private key file")
	flagSet.StringVarP(&privateKeyPhrase, "phrase", "f", viper.GetString(""), "Phrase for SSH key")
	flagSet.IntVarP(&timeout, "timeout", "d", viper.GetInt("server.timeout"), "Timeout duration (in seconds) for the SSH connection")

	// Bind flags to the command
	connectCmd.Flags().AddFlagSet(flagSet)
}

func parseConfig() {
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
	viper.SetDefault("server.port", 22)
	viper.SetDefault("server.user", "root")
	viper.SetDefault("server.timeout", 5)
	//ssh path
	viper.SetDefault("server.privateKey", "~/.ssh/id_rsa")
	viper.SetDefault("server.keyPhrase", "")
	//name of environment variable containing password for VM
	viper.SetDefault("env.password", "VM-password")
}

func runConnect() error {
	var authMethods []goph.Auth
	var err error

	if !passwordFlag {
		expandedKeyPath := getKeyPath()

		//ssh key
		if expandedKeyPath != "" {
			key, err := goph.Key(expandedKeyPath, privateKeyPhrase)
			if err != nil {
				fmt.Printf("failed to create key authentication: %v\n", err)
			} else {
				authMethods = append(authMethods, key) //add key to methods
			}
		}
	}

	//password
	password = os.Getenv(viper.GetString("env.password"))
	if password == "" {
		fmt.Println("password is empty")
	}
	pwd := goph.Password(password)
	authMethods = append(authMethods, pwd)

	//client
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
	//close
	defer func(client *goph.Client) {
		err := client.Close()
		if err != nil {
			fmt.Println(err)
		}
	}(sudoClient.Client)

	steprunner.ParseSteps(sudoClient)

	return nil
}

func getKeyPath() string {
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
	return expandedKeyPath
}

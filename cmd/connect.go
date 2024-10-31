package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/melbahja/goph"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

var serverIP string
var serverPort uint32
var username string
var password string       // could be redundant
var privateKeyPath string //ssh key path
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

	//command flags
	pflag.StringVarP(&serverIP, "address", "a", viper.GetString("server.ip"), "IP address of the remote SSH server")
	pflag.Uint32VarP(&serverPort, "port", "p", viper.GetUint32("server.port"), "SSH port of the remote server")
	pflag.StringVarP(&username, "user", "u", viper.GetString("server.user"), "Username for SSH login")
	//password flag
	pflag.StringVarP(&password, "password", "P", "", "Password for SSH login")
	//ssh path flag
	pflag.StringVarP(&privateKeyPath, "key", "k", viper.GetString("server.privateKey"), "Path to SSH private key file")
	pflag.IntVarP(&timeout, "timeout", "d", viper.GetInt("server.timeout"), "Timeout duration (in seconds) for the SSH connection")

	// Bind flags to the command
	connectCmd.Flags().AddFlagSet(pflag.CommandLine)
}

func runConnect() error {
	// split path
	if privateKeyPath[0] == '~' {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("failed to get home directory: %w", err)
		}
		privateKeyPath = filepath.Join(homeDir, privateKeyPath[2:]) //turn ~ to home dir
	} else {
		privateKeyPath = os.ExpandEnv(privateKeyPath)
	}

	//expand env
	expandedKeyPath, err := filepath.Abs(privateKeyPath)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}

	//debug fmt.Printf("Using private key: %s\n", expandedKeyPath)

	//ssh key
	auth, err := goph.Key(expandedKeyPath, "") // Provide an empty string for no passphrase
	if err != nil {
		return fmt.Errorf("failed to create key authentication: %w", err)
	}

	//ssh client using key (not password)
	client, err := goph.New(username, serverIP, auth)
	if err != nil {
		return err
	}

	fmt.Printf("Connected to %s@%s\n", client.Config.User, client.Config.Addr)

	out, err := client.Run("ls -la")
	if err != nil {
		return err
	}

	fmt.Println(string(out))
	return nil
}

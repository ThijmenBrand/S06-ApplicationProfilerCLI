package cmd

import (
	"fmt"
	"os"

	"github.com/melbahja/goph"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"

	"sue.com/application-profiler/steprunner"
)

var serverIP string
var serverPort uint32
var username string
var password string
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

	// Initialize viper to read from config file
	viper.SetConfigName("config") // Config file name without extension
	viper.SetConfigType("yaml")   // Config file type
	viper.AddConfigPath(".")      // Path to look for the config file (current directory)

	// Try reading the configuration file
	if err := viper.ReadInConfig(); err != nil {
		fmt.Printf("Error reading config file: %v\n", err)
	} else {
		fmt.Println("Config file loaded successfully.")
	}

	// Set default values from the config file(in case config fails)
	viper.SetDefault("server.ip", "127.0.0.1")
	viper.SetDefault("server.port", "22")
	viper.SetDefault("server.user", "root")
	viper.SetDefault("server.timeout", 5)

	// Add flags for the connect command
	pflag.StringVarP(&serverIP, "address", "a", viper.GetString("server.ip"), "IP address of the remote SSH server")
	pflag.Uint32VarP(&serverPort, "port", "p", viper.GetUint32("server.port"), "SSH port of the remote server")
	pflag.StringVarP(&username, "user", "u", viper.GetString("server.user"), "Username for SSH login")
	pflag.StringVarP(&password, "password", "P", "", "Password for SSH login")
	pflag.IntVarP(&timeout, "timeout", "d", viper.GetInt("server.timeout"), "Timeout duration (in seconds) for the SSH connection")

	// Bind flags to the command
	connectCmd.Flags().AddFlagSet(pflag.CommandLine)
}

func runConnect() error {
	user := viper.GetString("server.user")
	ip := viper.GetString("server.ip")
	password := viper.GetString("server.password")

	client, err := goph.New(user, ip, goph.KeyboardInteractive(password))
	if err != nil {
		return err
	}

	fmt.Printf("Connected to %s@%s\n", client.Config.User, client.Config.Addr)

	steprunner.ParseSteps(client)

	// fmt.Println(string(out))
	return nil
}

package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
	"golang.org/x/crypto/ssh"
	"os"
	"time"
)

var serverIP string
var serverPort string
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
	// Here you will define your flags and configuration settings.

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
	pflag.StringVarP(&serverIP, "ip", "i", viper.GetString("server.ip"), "IP address of the remote SSH server")
	pflag.StringVarP(&serverPort, "port", "p", viper.GetString("server.port"), "SSH port of the remote server")
	pflag.StringVarP(&username, "user", "u", viper.GetString("server.user"), "Username for SSH login")
	pflag.StringVarP(&password, "pass", "P", "", "Password for SSH login (use with caution)")
	pflag.IntVarP(&timeout, "timeout", "d", viper.GetInt("server.timeout"), "Timeout duration (in seconds) for the SSH connection")

	// Bind flags to the command
	connectCmd.Flags().AddFlagSet(pflag.CommandLine)
}

func runConnect() error {
	/*test command to ping google
	command := exec.Command("ping", "8.8.8.8")

	// Connect the command's output to the current process's stdout and stderr
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	command.Stdin = os.Stdin // Allow interactive input if needed

	// Run the command
	return command.Run()*/

	// Set up SSH client configuration
	address := fmt.Sprintf("%s:%s", serverIP, serverPort)
	config := &ssh.ClientConfig{
		User: username,
		Auth: []ssh.AuthMethod{
			ssh.Password(password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // Insecure for simplicity, don't use in production!
		Timeout:         time.Duration(timeout) * time.Second,
	}

	// Attempt to establish an SSH connection
	conn, err := ssh.Dial("tcp", address, config)
	if err != nil {
		return fmt.Errorf("failed to connect to %s via SSH: %v", address, err)
	}

	fmt.Printf("Successfully connected to %s via SSH\n", address)
	defer func(conn *ssh.Client) {
		err := conn.Close()
		if err != nil {
			fmt.Printf("Error closing SSH connection: %v", err)
		}
	}(conn)

	// If everything is successful, return nil
	return nil
}

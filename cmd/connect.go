package cmd

import (
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
	"sue.com/application-profiler/connectionmodule"
	"sue.com/application-profiler/steprunner"
)

var serverIP string
var serverPort uint32
var username string
var privateKeyPath string //ssh key path
var privateKeyPhrase string
var timeout int
var passwordFlag bool

// connectCmd represents the connect command
var connectCmd = &cobra.Command{
	PreRun: toggleDebug,
	Use:    "connect",
	Short:  "Connect to server from config file or command",
	Long: `This command connects to a remote server using the config.yaml file inside the root folder of this application.

Alternatively you can use --ip/-ip, --port/-port, --user/-u to connect.`,
	Run: func(cmd *cobra.Command, args []string) {
		sudoClient := connectionmodule.Connect(username, serverIP, passwordFlag, privateKeyPath, privateKeyPhrase)
		steprunner.ParseSteps(sudoClient, "minecraft.config.yaml")

		defer connectionmodule.CloseConnection(sudoClient.Client)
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
	flagSet.IntVarP(&timeout, "timeout", "t", viper.GetInt("server.timeout"), "Timeout duration (in seconds) for the SSH connection")

	// Bind flags to the command
	connectCmd.Flags().AddFlagSet(flagSet)
}

func parseConfig() {
	//config file for viper
	viper.SetConfigName("minecraft.config") // Config file name without extension
	viper.SetConfigType("yaml")             // Config file type
	viper.AddConfigPath(".")                // Path to look for the config file (current directory)

	//read config file
	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Error reading config file: %s\n", err)
	} else {
		log.Info("Config file loaded successfully.")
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

package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

// root commands, all other commands are branch of this one.
var rootCmd = &cobra.Command{
	PreRun: toggleDebug,
	Use:    "application-profiler",
	Short:  "Create docker images based on running applications inside of a VM",
	Long: `
          ____                ____ _  __           
  ____ _ / __ \ _____ ____   / __/(_)/ /___   _____
 / __  // /_/ // ___// __ \ / /_ / // // _ \ / ___/
/ /_/ // ____// /   / /_/ // __// // //  __// /    
\__,_//_/    /_/    \____//_/  /_//_/ \___//_/     
                                                  
Used to create docker images based on running application inside of virtual machines. 
Designed to be as easy and low effort to use as possible with minimal configuration.

By Team 2 of S-A-RB01-CMK Fontys FHICT 2024.
`,
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

// check & initialize debug and verbose value from the logger
func init() {
	rootCmd.PersistentFlags().BoolVarP(&debug, "debug", "d", false, "enable debug level logging. overrides verbose flag")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "enable verbose logging")
}

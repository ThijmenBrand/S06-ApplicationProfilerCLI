/*
Copyright © 2024 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var Verbose bool
var Debug bool

var rootCmd = &cobra.Command{
	Use:   "application-profiler",
	Short: "Create docker images based on running applications inside of a VM",
	Long: `The application-profiler tool is used to create docker images based on
	running application inside of virtual machines. The tool is desgind to be
	as easy and low effort to use as possible and requires only minimal configuration.
	`,
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

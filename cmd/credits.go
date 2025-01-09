package cmd

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var yellow = color.New(color.FgYellow).SprintFunc()

// credits menu
func GenerateCredits(cmd *cobra.Command, args []string) {
	fmt.Println()
	fmt.Println("-=-=-=-=-[", yellow("CREDITS"), "]-=-=-=-=-")

	fmt.Println("<< Team 2 / Developers >>")
	color.Yellow("   Brand Thijmen")
	color.Yellow("   Major Máté")
	color.Yellow("   Muhammad Fatih Akbar")
	fmt.Println()

	fmt.Println("<< SUE Supervisors >>")
	color.Yellow("   Nathan Keyaerts")
	color.Yellow("   Reinier Goeman")
	fmt.Println()

	fmt.Println("<< Fontys Tutors >>")
	color.Yellow("   Frank Schürgers")
	color.Yellow("   Frank Coenen")
	color.Yellow("   Dennis Cools")
	fmt.Println()
}

var creditsCmd = &cobra.Command{
	Use:   "credits",
	Short: "show credits for people who have worked on this tool",
	Run:   GenerateCredits,
}

func init() {
	rootCmd.AddCommand(creditsCmd)
}

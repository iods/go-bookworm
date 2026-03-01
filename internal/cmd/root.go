package cmd

import(
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command {
	Use: "bookworm",
	Short: "A CLI for bookworms.",
	Long: "A CLI tool for tracking and analyzing my reads.",
}

func BookwormRootCmd() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println("This is not working.")
		os.Exit(1)
	}
}
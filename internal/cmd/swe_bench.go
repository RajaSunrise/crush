package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(sweBenchCmd)
}

var sweBenchCmd = &cobra.Command{
	Use:   "swe-bench",
	Short: "Run software engineering benchmarks",
	Long:  "This command runs a series of software engineering benchmarks.",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Software engineering benchmarks are not yet implemented.")
		return nil
	},
}

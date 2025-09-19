package cmd

import (
	"fmt"

	"github.com/charmbracelet/crush/internal/config"
	"github.com/charmbracelet/crush/internal/tui/styles"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(themeCmd)
	themeCmd.AddCommand(themeListCmd)
	themeCmd.AddCommand(themeSetCmd)
}

var themeCmd = &cobra.Command{
	Use:   "theme",
	Short: "Manage themes",
	Long:  "List and set themes.",
}

var themeListCmd = &cobra.Command{
	Use:   "ls",
	Short: "List available themes",
	RunE: func(cmd *cobra.Command, args []string) error {
		for _, theme := range styles.DefaultManager().List() {
			fmt.Println(theme)
		}
		return nil
	},
}

var themeSetCmd = &cobra.Command{
	Use:   "set [theme]",
	Short: "Set the current theme",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		themeName := args[0]
		err := styles.DefaultManager().SetTheme(themeName)
		if err != nil {
			return err
		}

		cwd, err := ResolveCwd(cmd)
		if err != nil {
			return err
		}

		cfg, err := config.Init(cwd, false)
		if err != nil {
			return err
		}

		cfg.Theme = themeName
		return cfg.Save()
	},
}

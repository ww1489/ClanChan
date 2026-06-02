package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

type rootOptions struct {
	configPath string
}

func execute() error {
	opts := &rootOptions{}

	rootCmd := &cobra.Command{
		Use:   "clanchan",
		Short: "ClanChan community backend",
		Long:  "ClanChan community backend powered by Gin, MySQL, and Redis.",
		Run: func(cmd *cobra.Command, args []string) {
			_ = cmd.Help()
		},
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	rootCmd.PersistentFlags().StringVar(
		&opts.configPath,
		"config",
		"configs/config.yaml",
		"config file path",
	)
	rootCmd.AddCommand(newServerCommand(opts))

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return err
	}
	return nil
}

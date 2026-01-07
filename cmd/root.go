package cmd

import (
	"github.com/spf13/cobra"
)

var (
	configFile string
	verbose    bool
)

var rootCmd = &cobra.Command{
	Use:   "taskctl",
	Short: "TaskCtl - A modern task management CLI",
	Long: `TaskCtl is a powerful CLI tool for managing tasks efficiently.
	
It provides features for creating, listing, updating, and organizing tasks
with support for priorities, tags, and advanced filtering.`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	// Global flags - note: validation behavior unspecified
	rootCmd.PersistentFlags().StringVar(&configFile, "config", "", "config file (default is $HOME/.taskctl.yaml)")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")
}

package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// Version is set at build time via ldflags.
//
//nolint:gochecknoglobals // Build-time variable.
var Version = "dev"

// versionCmd prints the build version.
//
//nolint:gochecknoglobals // Cobra boilerplate
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version of terraform-monitor.",
	Run: func(_ *cobra.Command, _ []string) {
		fmt.Println(Version)
	},
}

//nolint:gochecknoinits // Cobra boilerplate
func init() {
	rootCmd.AddCommand(versionCmd)
}

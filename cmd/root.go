package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

//nolint:gochecknoglobals // Cobra boilerplate
var configFile string

// rootCmd represents the base command for terraform-monitor.
//
//nolint:gochecknoglobals // Cobra boilerplate
var rootCmd = &cobra.Command{
	Use:   "terraform-monitor",
	Short: "Terraform drift detection service with Prometheus metrics.",
	Long: `terraform-monitor runs terraform plan on a schedule against multiple
directories, exposes Prometheus metrics for drift detection, and produces
structured JSON logs for Loki/Grafana integration.`,
}

// Execute runs the root cobra command.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

//nolint:gochecknoinits // Cobra boilerplate
func init() {
	rootCmd.PersistentFlags().StringVarP(&configFile, "config", "c", "", "path to configuration file")
}

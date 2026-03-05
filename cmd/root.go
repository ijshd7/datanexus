package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	verbose      bool
	outputFormat string
	noColor      bool
)

var rootCmd = &cobra.Command{
	Use:   "datanexus",
	Short: "Correlate public datasets from the terminal",
	Long: `DataNexus is a CLI tool for researchers that fetches data from multiple
public APIs (FRED, World Bank, and more), computes statistical correlations
between datasets, and renders results as tables and charts in the terminal.`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "enable verbose output")
	rootCmd.PersistentFlags().StringVarP(&outputFormat, "output", "o", "table", "output format (table, json)")
	rootCmd.PersistentFlags().BoolVar(&noColor, "no-color", false, "disable colored output")
}

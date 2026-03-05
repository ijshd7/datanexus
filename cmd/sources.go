package cmd

import (
	"fmt"
	"os"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
)

var sourcesCmd = &cobra.Command{
	Use:   "sources",
	Short: "List available data sources and their status",
	Run: func(cmd *cobra.Command, args []string) {
		reg := getRegistry()
		sources := reg.All()

		if len(sources) == 0 {
			fmt.Println("No data sources registered.")
			return
		}

		fmt.Println("\nAvailable Data Sources")
		fmt.Println()

		t := table.NewWriter()
		t.SetOutputMirror(os.Stdout)
		t.AppendHeader(table.Row{"Source", "ID", "API Key", "Status"})

		unconfigured := 0
		for _, s := range sources {
			apiKey := "Not needed"
			if s.RequiresAPIKey() {
				apiKey = "Required"
			}

			status := "Ready"
			if s.RequiresAPIKey() && !s.IsConfigured() {
				status = "Needs API key"
				unconfigured++
			}

			t.AppendRow(table.Row{s.Name(), s.ID(), apiKey, status})
		}

		t.SetStyle(table.StyleLight)
		t.Render()

		if unconfigured > 0 {
			fmt.Printf("\n%d source(s) need configuration. Run \"datanexus configure\" for setup instructions.\n", unconfigured)
		}
	},
}

func init() {
	rootCmd.AddCommand(sourcesCmd)
}

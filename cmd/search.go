package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
)

var searchCmd = &cobra.Command{
	Use:   "search <query>",
	Short: "Search for datasets across all sources by keyword",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		query := strings.Join(args, " ")
		fmt.Printf("Searching for %q...\n\n", query)

		reg := getRegistry()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		results, err := reg.SearchAll(ctx, query)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		if len(results) == 0 {
			fmt.Println("No results found. Try a broader search term.")
			return
		}

		t := table.NewWriter()
		t.SetOutputMirror(os.Stdout)
		t.AppendHeader(table.Row{"Dataset ID", "Description", "Frequency"})

		for _, ds := range results {
			name := ds.Name
			if len(name) > 60 {
				name = name[:57] + "..."
			}
			t.AppendRow(table.Row{ds.FullID(), name, ds.Frequency})
		}

		t.SetStyle(table.StyleLight)
		t.Render()

		fmt.Printf("\n%d result(s) found.\n", len(results))
		fmt.Println("\nTip: Use \"datanexus correlate <id1> <id2>\" to compare two datasets.")
	},
}

func init() {
	rootCmd.AddCommand(searchCmd)
}

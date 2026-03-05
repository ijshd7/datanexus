package render

import (
	"fmt"
	"math"
	"os"
	"strings"

	"github.com/jedib0t/go-pretty/v6/table"

	"github.com/ijshd7/datanexus/internal/correlation"
)

// RenderResult prints a single pairwise correlation result as a table.
func RenderResult(res correlation.CorrelationResult) {
	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.AppendHeader(table.Row{"Series A", "Series B", "Method", "R", "P-Value", "N"})
	t.AppendRow(table.Row{
		res.SeriesA,
		res.SeriesB,
		strings.ToUpper(res.Method),
		CorrelationColor(res.R),
		SignificanceColor(res.PValue),
		res.N,
	})
	t.SetStyle(table.StyleLight)
	t.Render()
}

// RenderMatrix prints an NxN correlation matrix as a table.
func RenderMatrix(m *correlation.Matrix) {
	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)

	header := table.Row{""}
	for _, label := range m.Labels {
		header = append(header, label)
	}
	t.AppendHeader(header)

	for i, label := range m.Labels {
		row := table.Row{label}
		for j := range m.Labels {
			r := m.Results[i][j].R
			pval := m.Results[i][j].PValue
			cell := CorrelationColor(r)
			stars := SignificanceStars(pval)
			if stars != "" && i != j {
				cell += " " + stars
			}
			row = append(row, cell)
		}
		t.AppendRow(row)
	}

	t.SetStyle(table.StyleLight)
	t.Render()
}

// RenderLagResults prints lag analysis results as a table, highlighting the best lag.
func RenderLagResults(results []correlation.LagResult, best correlation.LagResult) {
	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.AppendHeader(table.Row{"Lag", "R", "P-Value", "N"})

	for _, lr := range results {
		marker := ""
		if lr.Lag == best.Lag {
			marker = " <-- best"
		}

		var rStr string
		if lr.Lag == best.Lag {
			rStr = CorrelationColor(lr.R) + marker
		} else {
			rStr = fmt.Sprintf("%.4f", lr.R)
		}

		var pStr string
		if math.IsNaN(lr.PValue) {
			pStr = "N/A"
		} else {
			pStr = fmt.Sprintf("%.4f", lr.PValue)
		}

		t.AppendRow(table.Row{
			fmt.Sprintf("%+d", lr.Lag),
			rStr,
			pStr,
			lr.N,
		})
	}

	t.SetStyle(table.StyleLight)
	t.Render()

	fmt.Printf("\nBest lag: %+d (R = %.4f, p = %.4f)\n", best.Lag, best.R, best.PValue)
}

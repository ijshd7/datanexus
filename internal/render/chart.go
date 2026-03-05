package render

import (
	"fmt"

	"github.com/guptarohit/asciigraph"

	"github.com/ijshd7/datanexus/internal/normalize"
)

// RenderChart renders overlaid ASCII line charts for multiple time series.
func RenderChart(series []*normalize.TimeSeries) {
	if len(series) == 0 {
		return
	}

	fmt.Println()
	for i, ts := range series {
		fmt.Printf("  [%d] %s\n", i+1, ts.FullID())
	}
	fmt.Println()

	data := make([][]float64, len(series))
	for i, ts := range series {
		data[i] = ts.Values()
	}

	graph := asciigraph.PlotMany(data,
		asciigraph.Height(15),
		asciigraph.Width(70),
		asciigraph.Caption("Time Series"),
	)
	fmt.Println(graph)
	fmt.Println()
}

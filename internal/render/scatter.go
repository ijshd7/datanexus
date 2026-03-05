package render

import (
	"fmt"
	"math"
)

const (
	scatterWidth  = 60
	scatterHeight = 20
)

// RenderScatter prints an ASCII scatter plot of x vs y.
func RenderScatter(x, y []float64, labelX, labelY string) {
	if len(x) == 0 || len(x) != len(y) {
		return
	}

	xMin, xMax := minMax(x)
	yMin, yMax := minMax(y)

	xRange := xMax - xMin
	yRange := yMax - yMin
	if xRange == 0 {
		xRange = 1
	}
	if yRange == 0 {
		yRange = 1
	}

	grid := make([][]rune, scatterHeight)
	for i := range grid {
		grid[i] = make([]rune, scatterWidth)
		for j := range grid[i] {
			grid[i][j] = ' '
		}
	}

	for i := range x {
		col := int(math.Round(float64(scatterWidth-1) * (x[i] - xMin) / xRange))
		row := int(math.Round(float64(scatterHeight-1) * (y[i] - yMin) / yRange))
		row = scatterHeight - 1 - row // flip y-axis
		if col >= 0 && col < scatterWidth && row >= 0 && row < scatterHeight {
			grid[row][col] = '●'
		}
	}

	fmt.Printf("\n  %s vs %s\n\n", labelY, labelX)

	for i, row := range grid {
		var yLabel string
		if i == 0 {
			yLabel = fmt.Sprintf("%8.2f", yMax)
		} else if i == scatterHeight-1 {
			yLabel = fmt.Sprintf("%8.2f", yMin)
		} else if i == scatterHeight/2 {
			yLabel = fmt.Sprintf("%8.2f", (yMin+yMax)/2)
		} else {
			yLabel = "        "
		}
		fmt.Printf("%s │%s\n", yLabel, string(row))
	}

	fmt.Printf("         └%s\n", repeatRune('─', scatterWidth))
	fmt.Printf("          %-*s%*.2f\n", scatterWidth/2, fmt.Sprintf("%.2f", xMin), scatterWidth/2, xMax)
	fmt.Println()
}

func minMax(vals []float64) (float64, float64) {
	mn, mx := vals[0], vals[0]
	for _, v := range vals[1:] {
		if v < mn {
			mn = v
		}
		if v > mx {
			mx = v
		}
	}
	return mn, mx
}

func repeatRune(r rune, n int) string {
	result := make([]rune, n)
	for i := range result {
		result[i] = r
	}
	return string(result)
}

package cmd

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/ijshd7/datanexus/internal/correlation"
	"github.com/ijshd7/datanexus/internal/datasource"
	"github.com/ijshd7/datanexus/internal/normalize"
	"github.com/ijshd7/datanexus/internal/render"
)

var (
	corrMethod  string
	startDate   string
	endDate     string
	maxLag      int
	scaleMode   string
	showChart   bool
	showScatter bool
	showMatrix  bool
)

var correlateCmd = &cobra.Command{
	Use:   "correlate <dataset1> <dataset2> [datasetN...]",
	Short: "Compute correlations between datasets",
	Long: `Fetch datasets, align them to a common time axis, and compute
statistical correlations. Supports Pearson, Spearman, and Kendall methods.

Dataset IDs use the format "source:id", e.g. "fred:GDP" or "worldbank:NY.GDP.MKTP.CD".`,
	Args: cobra.MinimumNArgs(2),
	Run:  runCorrelate,
}

func init() {
	correlateCmd.Flags().StringVarP(&corrMethod, "method", "m", "pearson", "correlation method (pearson, spearman, kendall)")
	correlateCmd.Flags().StringVarP(&startDate, "start", "s", "2000-01-01", "start date (YYYY-MM-DD)")
	correlateCmd.Flags().StringVarP(&endDate, "end", "e", "", "end date (YYYY-MM-DD, default: today)")
	correlateCmd.Flags().IntVarP(&maxLag, "lag", "l", 0, "max lag periods for time-shifted analysis")
	correlateCmd.Flags().StringVar(&scaleMode, "scale", "zscore", "scaling method (zscore, minmax, pctchange, none)")
	correlateCmd.Flags().BoolVarP(&showChart, "chart", "c", false, "show time series chart")
	correlateCmd.Flags().BoolVar(&showScatter, "scatter", false, "show scatter plot")
	correlateCmd.Flags().BoolVar(&showMatrix, "matrix", false, "show full NxN correlation matrix")
	rootCmd.AddCommand(correlateCmd)
}

func runCorrelate(cmd *cobra.Command, args []string) {
	start, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: invalid start date %q: %v\n", startDate, err)
		os.Exit(1)
	}

	end := time.Now()
	if endDate != "" {
		end, err = time.Parse("2006-01-02", endDate)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: invalid end date %q: %v\n", endDate, err)
			os.Exit(1)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	reg := getRegistry()
	series := make([]*normalize.TimeSeries, 0, len(args))

	for _, fullID := range args {
		sourceID, datasetID, err := datasource.ParseFullID(fullID)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		src, err := reg.Get(sourceID)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		if !src.IsConfigured() {
			fmt.Fprintf(os.Stderr, "Error: %s is not configured. Set the required API key.\n", src.Name())
			os.Exit(1)
		}

		fmt.Printf("Fetching %s...\n", fullID)
		ts, err := src.Fetch(ctx, datasetID, start, end)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error fetching %s: %v\n", fullID, err)
			os.Exit(1)
		}
		fmt.Printf("  Got %d data points for %s\n", ts.Len(), ts.Name)
		series = append(series, ts)
	}

	aligned, err := normalize.AlignMultiple(series)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error aligning series: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("\nAligned to %d common data points.\n", aligned[0].Len())

	scaled := applyScaling(aligned)
	freq := aligned[0].DetectFrequency().String()

	names := make([]string, len(scaled))
	for i, ts := range scaled {
		names[i] = ts.Name
	}

	if showChart {
		render.RenderChart(scaled)
	}

	if showMatrix {
		if verbose {
			fmt.Printf("\nCorrelation Matrix (%s):\n\n", corrMethod)
		}
		mat, err := correlation.ComputeMatrix(scaled, corrMethod)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error computing matrix: %v\n", err)
			os.Exit(1)
		}
		render.RenderMatrix(mat)
		if !verbose {
			render.RenderMatrixSummary(mat, names)
		}
	} else if maxLag > 0 && len(scaled) == 2 {
		xVals := scaled[0].Values()
		yVals := scaled[1].Values()
		lagResults, err := correlation.LagAnalysis(xVals, yVals, maxLag, corrMethod)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error in lag analysis: %v\n", err)
			os.Exit(1)
		}
		best := correlation.BestLag(lagResults)
		best.SeriesA = scaled[0].FullID()
		best.SeriesB = scaled[1].FullID()
		if verbose {
			fmt.Printf("\nLag Analysis (method=%s, maxLag=%d):\n\n", corrMethod, maxLag)
			render.RenderLagResults(lagResults, best)
		} else {
			render.RenderLagSummary(lagResults, best, names[0], names[1], freq)
		}
	} else {
		for i := 0; i < len(scaled)-1; i++ {
			for j := i + 1; j < len(scaled); j++ {
				xVals := scaled[i].Values()
				yVals := scaled[j].Values()
				res, err := correlation.Compute(xVals, yVals, corrMethod)
				if err != nil {
					fmt.Fprintf(os.Stderr, "Error correlating %s vs %s: %v\n",
						scaled[i].FullID(), scaled[j].FullID(), err)
					continue
				}
				res.SeriesA = scaled[i].FullID()
				res.SeriesB = scaled[j].FullID()
				if verbose {
					fmt.Println()
					render.RenderResult(res)
				} else {
					render.RenderResultSummary(res, names[i], names[j], freq)
				}
			}
		}
	}

	if showScatter && len(scaled) == 2 {
		render.RenderScatter(
			scaled[0].Values(),
			scaled[1].Values(),
			scaled[0].FullID(),
			scaled[1].FullID(),
		)
	}
}

func applyScaling(series []*normalize.TimeSeries) []*normalize.TimeSeries {
	if scaleMode == "none" {
		return series
	}

	result := make([]*normalize.TimeSeries, len(series))
	for i, ts := range series {
		switch scaleMode {
		case "zscore":
			result[i] = normalize.ZScore(ts)
		case "minmax":
			result[i] = normalize.MinMaxScale(ts)
		case "pctchange":
			result[i] = normalize.PercentChange(ts)
		default:
			result[i] = ts
		}
	}
	return result
}

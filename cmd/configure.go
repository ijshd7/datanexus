package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var configureCmd = &cobra.Command{
	Use:   "configure",
	Short: "Show how to configure API keys for data sources",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("DataNexus reads API keys from environment variables.")
		fmt.Println()
		fmt.Println("Required keys:")
		fmt.Println("  DATANEXUS_FRED_KEY           FRED (Federal Reserve Economic Data)")
		fmt.Println("                               Register: https://fred.stlouisfed.org/docs/api/api_key.html")
		fmt.Println()
		fmt.Println("  DATANEXUS_ALPHAVANTAGE_KEY   Alpha Vantage (Stock Market Data)")
		fmt.Println("                               Register: https://www.alphavantage.co/support/#api-key")
		fmt.Println()
		fmt.Println("  DATANEXUS_NOAA_KEY           NOAA (Climate Data)")
		fmt.Println("                               Register: https://www.ncdc.noaa.gov/cdo-web/token")
		fmt.Println()
		fmt.Println("  DATANEXUS_FBI_KEY            FBI UCR (Crime Statistics)")
		fmt.Println("                               Register: https://api.data.gov/signup/")
		fmt.Println()
		fmt.Println("No key required:")
		fmt.Println("  World Bank                   Open API, no registration needed")
		fmt.Println()
		fmt.Println("Example:")
		fmt.Println("  export DATANEXUS_FRED_KEY=your_key_here")
		fmt.Println("  export DATANEXUS_ALPHAVANTAGE_KEY=your_key_here")
		fmt.Println("  export DATANEXUS_NOAA_KEY=your_key_here")
		fmt.Println("  export DATANEXUS_FBI_KEY=your_key_here")
	},
}

func init() {
	rootCmd.AddCommand(configureCmd)
}

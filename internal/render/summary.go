package render

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/ijshd7/datanexus/internal/correlation"
)

var (
	headerStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("15"))
	divider     = lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Render("───────────────────────────────────────")
	labelStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	valueStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("15"))
	hintStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Italic(true)
)

func StrengthLabel(r float64) string {
	abs := math.Abs(r)
	switch {
	case abs >= 0.9:
		return "Very Strong"
	case abs >= 0.7:
		return "Strong"
	case abs >= 0.4:
		return "Moderate"
	case abs >= 0.2:
		return "Weak"
	default:
		return "Negligible"
	}
}

func DirectionLabel(r float64) string {
	switch {
	case r > 0.01:
		return "positive"
	case r < -0.01:
		return "negative"
	default:
		return "no"
	}
}

func SignificanceLabel(pval float64) string {
	if math.IsNaN(pval) {
		return "Not enough data to determine"
	}
	switch {
	case pval < 0.001:
		return "Highly significant (p < 0.001)"
	case pval < 0.01:
		return "Significant (p < 0.01)"
	case pval < 0.05:
		return "Marginally significant (p < 0.05)"
	default:
		return "Not statistically significant"
	}
}

func LagDuration(lag int, freq string) string {
	abs := lag
	if abs < 0 {
		abs = -abs
	}

	unit := freq
	switch freq {
	case "daily":
		unit = "day"
	case "weekly":
		unit = "week"
	case "monthly":
		unit = "month"
	case "quarterly":
		unit = "quarter"
	case "yearly":
		unit = "year"
	}

	if abs != 1 {
		unit += "s"
	}
	return fmt.Sprintf("%d %s", abs, unit)
}

func strengthWithDirection(r float64) string {
	dir := DirectionLabel(r)
	if dir == "no" {
		return "No correlation"
	}
	return StrengthLabel(r) + " " + dir
}

func RenderResultSummary(res correlation.CorrelationResult, nameA, nameB, freq string) {
	fmt.Println()
	fmt.Println("  " + headerStyle.Render("Correlation Results"))
	fmt.Println("  " + divider)
	fmt.Println()
	fmt.Println("  " + valueStyle.Render(nameA+" vs "+nameB))
	fmt.Println()
	printField("Correlation", fmt.Sprintf("%.2f", res.R))
	printField("Strength", strengthWithDirection(res.R))
	printField("Significance", SignificanceLabel(res.PValue))
	printField("Data points", fmt.Sprintf("%d", res.N))
	printField("Method", titleCase(res.Method))
	fmt.Println()
}

func RenderLagSummary(results []correlation.LagResult, best correlation.LagResult, nameA, nameB, freq string) {
	fmt.Println()
	fmt.Println("  " + headerStyle.Render("Lag Analysis"))
	fmt.Println("  " + divider)
	fmt.Println()
	fmt.Println("  " + valueStyle.Render(nameA+" vs "+nameB))
	fmt.Println()

	durStr := LagDuration(best.Lag, freq)
	printField("Best lag", fmt.Sprintf("%+d (%s)", best.Lag, durStr))
	printField("Correlation", fmt.Sprintf("%.2f", best.R))
	printField("Strength", strengthWithDirection(best.R))
	printField("Significance", SignificanceLabel(best.PValue))
	fmt.Println()

	if best.Lag > 0 {
		fmt.Println("  " + hintStyle.Render(fmt.Sprintf(
			"Changes in %s tend to follow changes in %s", nameB, nameA)))
		fmt.Println("  " + hintStyle.Render(fmt.Sprintf("by about %s.", durStr)))
	} else if best.Lag < 0 {
		fmt.Println("  " + hintStyle.Render(fmt.Sprintf(
			"Changes in %s tend to follow changes in %s", nameA, nameB)))
		fmt.Println("  " + hintStyle.Render(fmt.Sprintf("by about %s.", durStr)))
	} else {
		fmt.Println("  " + hintStyle.Render("Both series move together with no time delay."))
	}
	fmt.Println()
}

func RenderMatrixSummary(m *correlation.Matrix, names []string) {
	n := len(m.Labels)
	if n < 2 {
		return
	}

	var strongestR float64
	var strongestA, strongestB string
	weakestR := 2.0
	var weakestA, weakestB string
	sigCount := 0
	totalPairs := 0

	for i := 0; i < n-1; i++ {
		for j := i + 1; j < n; j++ {
			r := m.Results[i][j].R
			p := m.Results[i][j].PValue
			absR := math.Abs(r)
			totalPairs++

			nameI := names[i]
			nameJ := names[j]

			if absR > math.Abs(strongestR) {
				strongestR = r
				strongestA = nameI
				strongestB = nameJ
			}
			if absR < math.Abs(weakestR) {
				weakestR = r
				weakestA = nameI
				weakestB = nameJ
			}
			if !math.IsNaN(p) && p < 0.05 {
				sigCount++
			}
		}
	}

	fmt.Println()
	fmt.Println("  " + headerStyle.Render("Key Findings"))
	fmt.Println("  " + divider)
	printField("Strongest", fmt.Sprintf("%s vs %s (R = %.2f, %s)",
		strongestA, strongestB, strongestR, strings.ToLower(strengthWithDirection(strongestR))))
	printField("Weakest", fmt.Sprintf("%s vs %s (R = %.2f, %s)",
		weakestA, weakestB, weakestR, strings.ToLower(strengthWithDirection(weakestR))))
	fmt.Printf("  %s\n", hintStyle.Render(fmt.Sprintf(
		"%d of %d pairs are statistically significant (p < 0.05)", sigCount, totalPairs)))
	fmt.Println()
}

func titleCase(s string) string {
	if len(s) == 0 {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func printField(label, value string) {
	padded := fmt.Sprintf("%-16s", label+":")
	fmt.Printf("  %s %s\n", labelStyle.Render(padded), valueStyle.Render(value))
}

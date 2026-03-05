package render

import (
	"fmt"
	"math"

	"github.com/charmbracelet/lipgloss"
)

var (
	strongPos = lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Bold(true)  // bright green
	weakPos   = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))             // green
	neutral   = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))             // gray
	weakNeg   = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))             // red
	strongNeg = lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Bold(true)  // bright red

	sigHigh = lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Bold(true)
	sigMed  = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	sigLow  = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	sigNone = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
)

// CorrelationColor returns a color-styled string for a correlation coefficient.
func CorrelationColor(r float64) string {
	text := fmt.Sprintf("%.4f", r)
	abs := math.Abs(r)
	switch {
	case abs >= 0.7 && r > 0:
		return strongPos.Render(text)
	case r > 0:
		return weakPos.Render(text)
	case abs >= 0.7 && r < 0:
		return strongNeg.Render(text)
	case r < 0:
		return weakNeg.Render(text)
	default:
		return neutral.Render(text)
	}
}

// SignificanceColor returns a color-styled p-value with significance stars.
func SignificanceColor(pval float64) string {
	if math.IsNaN(pval) {
		return sigNone.Render("N/A")
	}
	text := fmt.Sprintf("%.4f", pval)
	switch {
	case pval < 0.001:
		return sigHigh.Render(text + " ***")
	case pval < 0.01:
		return sigMed.Render(text + " **")
	case pval < 0.05:
		return sigLow.Render(text + " *")
	default:
		return sigNone.Render(text)
	}
}

// SignificanceStars returns just the star markers for a p-value.
func SignificanceStars(pval float64) string {
	if math.IsNaN(pval) {
		return ""
	}
	switch {
	case pval < 0.001:
		return "***"
	case pval < 0.01:
		return "**"
	case pval < 0.05:
		return "*"
	default:
		return ""
	}
}

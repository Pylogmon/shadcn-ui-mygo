package display

import (
	"strings"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

func chartNumberLocale() string {
	return chartNumberLocaleIn(ui.Current())
}

func chartNumberLocaleIn(c *ui.Context) string {
	// Number conventions can differ from the app's display language. Use the
	// full format locale so explicit numbering systems also reach the formatter.
	if locale := c.Region().Get().Locale; locale != "" {
		return locale
	}
	if locale := c.Locale(); locale != "" {
		return locale
	}
	return "en"
}

func chartTooltipFormat(format func(float64) string) func(float64) string {
	if format != nil {
		return format
	}
	return chartTooltipFormatIn(ui.Current(), nil)
}

func chartTooltipFormatIn(c *ui.Context, format func(float64) string) func(float64) string {
	if format != nil {
		return format
	}
	decimal := i18n.NewNumberFormatter(chartNumberLocaleIn(c), i18n.NumberOptions{})
	return func(value float64) string { return decimal.Format(value) }
}

// chartNumberLabel localizes an already formatted native axis or data label.
// Preserve the selected tick precision and the exponent of extreme values.
func chartNumberLabel(locale, text string) string {
	if coefficient, scale, factored := strings.Cut(text, " × "); factored {
		return chartNumberLabel(locale, coefficient) + " × " + chartNumberLabel(locale, scale)
	}
	mantissa, exponent, scientific := strings.Cut(text, "e")
	options := i18n.NumberOptions{Integer: true}
	if _, fraction, found := strings.Cut(mantissa, "."); found {
		options.Integer = false
		options.MinFractionDigits, options.MaxFractionDigits = len(fraction), len(fraction)
	}
	label := i18n.FormatNumber(locale, mantissa, options)
	if !scientific {
		return label
	}
	digits := strings.TrimLeft(exponent, "+-")
	options = i18n.NumberOptions{Integer: true, NoGrouping: true, MinIntegerDigits: len(digits)}
	if strings.HasPrefix(exponent, "+") {
		options.SignDisplay = i18n.SignAlways
	}
	return label + "e" + i18n.FormatNumber(locale, exponent, options)
}

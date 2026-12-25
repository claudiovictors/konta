package utils

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var months = []string{
	"Jan", "Fev", "Mar", "Abr",
	"Mai", "Jun", "Jul", "Ago",
	"Set", "Out", "Nov", "Dez",
}

// SessionSameSite converts a string config value into http.SameSite.
func SessionSameSite(value string) http.SameSite {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "strict":
		return http.SameSiteStrictMode
	case "none":
		return http.SameSiteNoneMode
	default:
		return http.SameSiteLaxMode
	}
}

// Greeting returns a greeting based on the current hour.
func Greeting() string {
	hour := time.Now().Hour()

	switch {
	case hour >= 5 && hour < 12:
		return "Bom dia"
	case hour >= 12 && hour < 18:
		return "Boa tarde"
	default:
		return "Boa noite"
	}
}

// FormatDate formats a date with a relative label ("Hoje, 22 Dez 2026").
func FormatDate(date time.Time) string {
	if date.IsZero() {
		return ""
	}

	now := time.Now()
	base := date.Format("02") + " " + months[int(date.Month())-1] + " " + date.Format("2006")

	if sameDay(date, now) {
		return "Hoje, " + base
	}

	return base
}

// FormatShortDate formats a date in compact pt format ("22 Dez 2026").
func FormatShortDate(date time.Time) string {
	if date.IsZero() {
		return ""
	}

	return date.Format("02") + " " + months[int(date.Month())-1] + " " + date.Format("2006")
}

// FormatDateBR formats a date as DD/MM/YYYY.
func FormatDateBR(date time.Time) string {
	if date.IsZero() {
		return ""
	}

	return date.Format("02/01/2006")
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()

	return ay == by && am == bm && ad == bd
}

// FormatInteger formats an integer with dot thousand separators.
func FormatInteger(value int64) string {
	negative := value < 0
	raw := strconv.FormatInt(value, 10)
	raw = strings.TrimPrefix(raw, "-")

	var result strings.Builder
	for i, char := range raw {
		if i > 0 && (len(raw)-i)%3 == 0 {
			result.WriteString(".")
		}
		result.WriteRune(char)
	}

	if negative {
		return "-" + result.String()
	}

	return result.String()
}

// FormatNumber formats an integer with thousand separators.
func FormatNumber(value int64) string {
	return FormatInteger(value)
}

// FormatCurrency formats a value in Angolan Kwanza (e.g. "12.500,00 Kz").
func FormatCurrency(value float64) string {
	formatted := strconv.FormatFloat(value, 'f', 2, 64)
	parts := strings.Split(formatted, ".")

	integer := parts[0]
	decimal := parts[1]

	negative := strings.HasPrefix(integer, "-")
	integer = strings.TrimPrefix(integer, "-")

	var result strings.Builder
	for i, char := range integer {
		if i > 0 && (len(integer)-i)%3 == 0 {
			result.WriteString(".")
		}
		result.WriteRune(char)
	}

	sign := ""
	if negative {
		sign = "-"
	}

	return fmt.Sprintf("%s%s,%s Kz", sign, result.String(), decimal)
}

// FormatKz is an alias for FormatCurrency for template readability.
func FormatKz(value float64) string {
	return FormatCurrency(value)
}

// FormatSignedKz formats a transaction amount with explicit + / - prefix.
func FormatSignedKz(txType string, amount float64) string {
	abs := amount
	if abs < 0 {
		abs = -abs
	}

	if strings.EqualFold(strings.TrimSpace(txType), "income") {
		return "+" + FormatCurrency(abs)
	}

	return "-" + FormatCurrency(abs)
}

// Truncate limits a string to a maximum length.
func Truncate(value string, limit int) string {
	if limit <= 0 {
		return ""
	}

	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}

	return string(runes[:limit]) + "..."
}

// CheckMimeType checks whether file matches any allowed mime type.
func CheckMimeType(file string, mimetype []string) bool {
	for _, mimes := range mimetype {
		if file == mimes {
			return true
		}
	}

	return false
}

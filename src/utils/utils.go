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

var fullMonths = []string{
	"Janeiro", "Fevereiro", "Março", "Abril",
	"Maio", "Junho", "Julho", "Agosto",
	"Setembro", "Outubro", "Novembro", "Dezembro",
}

func SessionSameSite(value string) http.SameSite {
	switch strings.ToLower(value) {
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

// FormatDate formats a date with a relative label.
func FormatDate(date time.Time) string {
	now := time.Now()

	if sameDay(date, now) {
		return "Hoje, " + date.Format("02") + " " +
			months[int(date.Month())-1] + " " + date.Format("2006")
	}

	return date.Format("02") + " " +
		months[int(date.Month())-1] + " " + date.Format("2006")
}


func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()

	return ay == by && am == bm && ad == bd
}

// FormatCurrency formats a value in Angolan Kwanza.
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

// FormatNumber formats a number with thousand separators.
func FormatNumber(value int64) string {
	return FormatCurrency(float64(value))[:0] // Implement with FormatInteger below.
}

// =========================================
// TEXT
// =========================================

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
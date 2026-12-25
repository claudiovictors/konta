package utils

import (
	"errors"
	"strconv"
	"strings"

	latte "github.com/claudiovictors/lattego"
)

func parseSessionUserID(c *latte.Ctx) (int64, error) {
	raw := strings.TrimSpace(c.Session().GetString("user_id"))
	if raw == "" {
		return 0, errors.New("missing user_id")
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid user_id")
	}
	return id, nil
}

func isDecimalDotAmount(value string) bool {
	if !strings.Contains(value, ".") {
		return false
	}
	parts := strings.Split(value, ".")
	return len(parts) == 2 && len(parts[1]) >= 1 && len(parts[1]) <= 2
}

func parseMoneyInput(input string) (float64, error) {
	cleaned := strings.TrimSpace(input)
	cleaned = strings.ReplaceAll(cleaned, "Kz", "")
	cleaned = strings.ReplaceAll(cleaned, "kz", "")
	cleaned = strings.ReplaceAll(cleaned, " ", "")
	cleaned = strings.ReplaceAll(cleaned, "\u00a0", "")

	if cleaned == "" {
		return 0, errors.New("empty amount")
	}

	if strings.Contains(cleaned, ",") {
		cleaned = strings.ReplaceAll(cleaned, ".", "")
		cleaned = strings.ReplaceAll(cleaned, ",", ".")
	} else if !isDecimalDotAmount(cleaned) {
		cleaned = strings.ReplaceAll(cleaned, ".", "")
	}

	return strconv.ParseFloat(cleaned, 64)
}

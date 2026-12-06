package types

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// ParseAmount converts a monetary amount in dollars to integer cents.
func ParseAmount(input string) (int64, error) {
	s := strings.TrimSpace(input)
	s = strings.ReplaceAll(s, "$", "")
	s = strings.ReplaceAll(s, ",", "")
	if strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") {
		s = "-" + s[1:len(s)-1]
	}
	negative := strings.HasPrefix(s, "-")
	if negative || strings.HasPrefix(s, "+") {
		s = s[1:]
	}
	parts := strings.Split(s, ".")
	if len(parts) > 2 || (parts[0] == "" && (len(parts) == 1 || parts[1] == "")) {
		return 0, fmt.Errorf("invalid amount format")
	}
	if parts[0] == "" {
		parts[0] = "0"
	}
	for _, part := range parts {
		for _, c := range part {
			if c < '0' || c > '9' {
				return 0, fmt.Errorf("invalid amount format")
			}
		}
	}
	fraction := "00"
	if len(parts) == 2 {
		if len(parts[1]) > 2 {
			return 0, fmt.Errorf("amount cannot have more than 2 decimal places")
		}
		fraction = (parts[1] + "00")[:2]
	}
	cents, err := strconv.ParseInt(strings.TrimLeft(parts[0]+fraction, "0"), 10, 64)
	if err != nil {
		if strings.Trim(parts[0]+fraction, "0") == "" {
			return 0, nil
		}
		return 0, fmt.Errorf("invalid amount format or amount too large")
	}
	if negative {
		cents = -cents
	}
	return cents, nil
}

// AddAmounts adds cents, rejecting integer overflow.
func AddAmounts(a, b int64) (int64, error) {
	if (b > 0 && a > math.MaxInt64-b) || (b < 0 && a < math.MinInt64-b) {
		return 0, fmt.Errorf("amount total exceeds the supported range")
	}
	return a + b, nil
}

// FormatAmount renders integer cents as dollars without a currency symbol.
func FormatAmount(cents int64) string {
	whole, fraction := cents/100, cents%100
	if fraction < 0 {
		fraction = -fraction
	}
	if cents < 0 && whole == 0 {
		return fmt.Sprintf("-0.%02d", fraction)
	}
	return fmt.Sprintf("%d.%02d", whole, fraction)
}

package types

import (
	"math"
	"testing"
)

func TestAmountConversion(t *testing.T) {
	tests := []struct {
		input string
		cents int64
		text  string
	}{
		{"123.45", 12345, "123.45"},
		{"$(1,234.56)", -123456, "-1234.56"},
		{".01", 1, "0.01"},
		{"-0.01", -1, "-0.01"},
		{"100", 10000, "100.00"},
		{"0", 0, "0.00"},
		{"92233720368547758.07", math.MaxInt64, "92233720368547758.07"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParseAmount(tt.input)
			if err != nil || got != tt.cents {
				t.Fatalf("ParseAmount(%q) = %d, %v; want %d", tt.input, got, err, tt.cents)
			}
			if text := FormatAmount(got); text != tt.text {
				t.Errorf("FormatAmount(%d) = %q; want %q", got, text, tt.text)
			}
		})
	}
	for _, input := range []string{"", ".", "1.001", "NaN", "1e2", "92233720368547758.08"} {
		if _, err := ParseAmount(input); err == nil {
			t.Errorf("ParseAmount(%q) should fail", input)
		}
	}

}

func TestAddAmountsOverflow(t *testing.T) {
	for _, pair := range [][2]int64{{math.MaxInt64, 1}, {math.MinInt64, -1}} {
		if _, err := AddAmounts(pair[0], pair[1]); err == nil {
			t.Errorf("expected overflow for %d + %d", pair[0], pair[1])
		}
	}
}

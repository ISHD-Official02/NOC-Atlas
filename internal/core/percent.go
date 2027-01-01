package core

import (
	"math"
	"strconv"
	"strings"
)

// percentDecimals returns how many decimals keep a percentage distinguishable
// from an exact 0 or 100: one lost probe out of 10,000 is 0.01%, not 0.0%, and
// the matching uptime is 99.99%, not 100.0%. Ordinary values keep min decimals.
func percentDecimals(v float64, min int) int {
	if math.IsNaN(v) || v <= 0 || v >= 100 {
		return min
	}
	margin := math.Min(v, 100-v)
	if margin >= math.Pow10(-min)-1e-9 {
		return min
	}
	return int(math.Min(9, math.Ceil(-math.Log10(margin))+1))
}

// FormatPercent formats a percentage for people and for exports without ever
// rounding a positive loss to zero or an incomplete availability to 100.
func FormatPercent(v float64, min int) string {
	d := percentDecimals(v, min)
	s := strconv.FormatFloat(v, 'f', d, 64)
	if d == min {
		return s
	}
	s = strings.TrimRight(s, "0")
	if dot := strings.IndexByte(s, '.'); dot >= 0 && len(s)-dot-1 < min {
		s += strings.Repeat("0", min-(len(s)-dot-1))
	}
	return s
}

// lossText is the loss of a counter pair in a readable report: without sent
// probes there is no measurement, so there is no 0% either.
func lossText(v float64, sent uint64) string {
	if sent == 0 {
		return "N/D"
	}
	return FormatPercent(v, 1)
}

// percentCell is lossText with the unit, for tables.
func percentCell(v float64, sent uint64) string {
	if sent == 0 {
		return "N/D"
	}
	return FormatPercent(v, 1) + "%"
}

func finalLossText(st MTRStatus) string { return percentCell(st.FinalHopLoss, st.FinalHopSent) }

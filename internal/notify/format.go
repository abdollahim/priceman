package notify

import (
	"fmt"
	"strconv"
	"strings"

	"priceman/internal/core"
)

// FmtNum adds thousands separators and trims trailing zeros.
func FmtNum(f float64, prec int) string {
	return fmtNum(f, prec)
}

// Format builds the message in the same layout as the cron message.
// Errors show a generic line only, because raw error text can contain
// characters that break Telegram Markdown.
func Format(items []core.Item) string {
	var b strings.Builder
	b.WriteString("*نرخ لحظه ای ارز (به ریال)*\n\n")

	for i, it := range items {
		if i > 0 {
			b.WriteString("\n")
		}
		head := fmt.Sprintf("%s *%s*", it.Icon, it.Label)
		if it.Err != nil {
			fmt.Fprintf(&b, "%s\n⚠️ خطا در دریافت\n", head)
			continue
		}
		b.WriteString(head + "\n")
		if it.Kind == "crypto" {
			fmt.Fprintf(&b, "قیمت (تتر): %s\n", fmtNum(it.USD, 4))
			fmt.Fprintf(&b, "قیمت (ریال): %s\n", fmtNum(it.Rial, 0))
		} else {
			fmt.Fprintf(&b, "نرخ لحظه ای: %s\n", fmtNum(it.Live, 0))
			fmt.Fprintf(&b, "از %s الی %s\n", fmtNum(it.Low, 0), fmtNum(it.High, 0))
		}
	}
	return b.String()
}

// fmtNum formats with a fixed precision, trims trailing zeros, and adds
// thousands separators: 2638050 -> "2,638,050", 74784.34 -> "74,784.34".
func fmtNum(f float64, prec int) string {
	s := strconv.FormatFloat(f, 'f', prec, 64)
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	intPart, frac := s, ""
	if i := strings.Index(s, "."); i >= 0 {
		intPart, frac = s[:i], s[i:]
	}
	neg := strings.HasPrefix(intPart, "-")
	if neg {
		intPart = intPart[1:]
	}
	var out []byte
	for i := 0; i < len(intPart); i++ {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, intPart[i])
	}
	res := string(out) + frac
	if neg {
		res = "-" + res
	}
	return res
}

// fmtUSD shows up to 8 decimals for small prices and trims trailing zeros,
// so 0.07 stays 0.07 and 0.00004123 stays 0.00004123.
func fmtUSD(f float64) string {
	if f >= 1 {
		return fmtNum(f, 2)
	}
	s := strconv.FormatFloat(f, 'f', 8, 64)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	return s
}

// Footer returns the update and next-run times shown at the end of the message.
func Footer(r core.RunInfo) string {
	return fmt.Sprintf("\n⏱ Updated: %s\n🔜 Next: %s",
		r.Finished.Format("15:04:05"),
		r.NextRun.Format("15:04:05"))
}

// Group formats a number with thousands separators. decimals controls how many
// digits follow the decimal point; trailing zeros are removed.
func Group(f float64, decimals int) string {
	return FmtNum(f, decimals)
}

// Percent formats a signed percentage with grouping and two decimals, e.g. +6.68%.
func Percent(f float64) string {
	s := FmtNum(f, 2)
	if f > 0 {
		s = "+" + s
	}
	return s + "%"
}
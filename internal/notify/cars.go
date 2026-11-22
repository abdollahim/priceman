package notify

import (
	"fmt"
	"strings"
	"time"

	"pricewatch/internal/core"
)

// FormatCars builds one message for a slice of cars.
// startIndex is the 1-based number of the first car, so numbering continues across messages.
// header controls whether the title line is included.
func FormatCars(cars []core.Car, now time.Time, startIndex int, header bool) string {
	var b strings.Builder
	if header {
		b.WriteString("*قیمت خودرو - ارزان‌ترین‌ها*\n")
		fmt.Fprintf(&b, "%s\n\n", now.Format("2006-01-02 15:04"))
	}

	for i, c := range cars {
		if i > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "🚗 *%d. %s*\n", startIndex+i, stripMD(c.Title))
		fmt.Fprintf(&b, "📅 %s | ⛽ %s | ⚙️ %s\n", stripMD(c.Year), stripMD(c.Fuel), stripMD(c.Gearbox))
		fmt.Fprintf(&b, "🆕 %s", c.Condition)
		if c.BodyType != "" {
			fmt.Fprintf(&b, " | 🚙 %s", stripMD(c.BodyType))
		}
		if c.Seating != "" {
			fmt.Fprintf(&b, " | 👥 %s نفره", stripMD(c.Seating))
		}
		b.WriteString("\n")

		if len(c.Checks) > 0 {
			parts := make([]string, len(c.Checks))
			for j, ch := range c.Checks {
				parts[j] = "✅ " + stripMD(ch)
			}
			fmt.Fprintf(&b, "%s\n", strings.Join(parts, "  "))
		}

		if c.Price > 0 {
			fmt.Fprintf(&b, "💰 %s تومان\n", fmtNum(c.Price, 0))
		} else {
			b.WriteString("💰 قیمت: اعلام نشده\n")
		}
		if c.Was > c.Price && c.Price > 0 {
			fmt.Fprintf(&b, "🏷️ قبل از تخفیف: %s (%s کاهش)\n",
				fmtNum(c.Was, 0), fmtNum(c.Was-c.Price, 0))
		}
		if c.Stock > 0 {
			fmt.Fprintf(&b, "📦 موجودی: %d\n", c.Stock)
		}
		if c.Delivery != "" {
			fmt.Fprintf(&b, "🚚 %s\n", stripMD(c.Delivery))
		}
		if c.Link != "" {
			fmt.Fprintf(&b, "🔗 [مشاهده](%s)\n", c.Link)
		}
	}
	return b.String()
}

// stripMD removes characters that break Telegram legacy Markdown.
func stripMD(s string) string {
	return strings.NewReplacer("_", "", "*", "", "`", "", "[", "").Replace(s)
}
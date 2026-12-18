package main

import (
	"fmt"
	"strings"
)

// ChartSVG renders the deterministic demo chart (byte-for-byte stable).
func ChartSVG() string {
	title, labels, values, unit := ChartData()
	max := 0.0
	for _, v := range values {
		if v > max {
			max = v
		}
	}
	if max <= 0 {
		max = 1
	}
	var b strings.Builder
	h := 90 + len(values)*54
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 760 %d" font-family="sans-serif">`, h)
	fmt.Fprintf(&b, `<rect width="760" height="%d" rx="18" fill="#0b0f1a"/>`, h)
	fmt.Fprintf(&b, `<text x="34" y="44" font-size="22" font-weight="bold" fill="#f4f6fb">%s</text>`, title)
	for i, v := range values {
		y := 74 + i*54
		w := int(430 * v / max)
		if w < 4 {
			w = 4
		}
		fmt.Fprintf(&b, `<text x="34" y="%d" font-size="15" fill="#cbd5e1">%s</text>`, y+20, labels[i])
		fmt.Fprintf(&b, `<rect x="250" y="%d" width="%d" height="26" rx="8" fill="%s"/>`, y, w, Accent)
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-size="15" font-weight="bold" fill="#f4f6fb">%.1f %s</text>`, 262+w, y+19, v, unit)
	}
	b.WriteString("</svg>\n")
	return b.String()
}

package main

import (
	"fmt"
	"sort"
	"strings"
)

// ChartSVG renders daily movement minutes as orange bars; days with a symptom
// note written by the user get a violet cap. Deterministic byte-for-byte.
func ChartSVG(entries []Entry) string {
	es := append([]Entry(nil), entries...)
	sort.SliceStable(es, func(i, j int) bool { return es[i].Date < es[j].Date })
	maxMin := 1
	for _, e := range es {
		if e.Minutes > maxMin {
			maxMin = e.Minutes
		}
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 460" role="img" aria-label="Daily movement minutes">` + "\n")
	b.WriteString(`<rect width="880" height="460" fill="#160b24"/><text x="40" y="46" font-family="monospace" font-size="24" font-weight="700" fill="#fff3e8">ARA 1112 — Daily movement minutes</text>` + "\n")
	b.WriteString(`<rect x="40" y="60" width="18" height="14" rx="4" fill="#fb923c"/><text x="66" y="73" font-family="monospace" font-size="14" fill="#e9d5ff">minutes</text><rect x="170" y="60" width="18" height="14" rx="4" fill="#a78bfa"/><text x="196" y="73" font-family="monospace" font-size="14" fill="#e9d5ff">symptom note that day (user record)</text>` + "\n")
	// plot area: x 60..840, baseline y=390, top y=110
	n := len(es)
	slot := 780.0 / float64(n)
	for i, e := range es {
		x := 60 + float64(i)*slot + slot*0.18
		w := slot * 0.64
		h := float64(e.Minutes) / float64(maxMin) * 280
		y := 390 - h
		b.WriteString(fmt.Sprintf(`<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="8" fill="#fb923c"/>`, x, y, w, h))
		if strings.TrimSpace(e.Symptoms) != "" {
			b.WriteString(fmt.Sprintf(`<rect x="%.1f" y="%.1f" width="%.1f" height="16" rx="8" fill="#a78bfa"/>`, x, y-20, w))
		}
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" text-anchor="middle" font-family="monospace" font-size="15" font-weight="700" fill="#ffffff">%d</text>`, x+w/2, y-28, e.Minutes))
		label := e.Date
		if len(label) == 10 {
			label = label[5:]
		}
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="416" text-anchor="middle" font-family="monospace" font-size="14" fill="#c4b5fd">%s</text>`+"\n", x+w/2, label))
	}
	b.WriteString(`<line x1="60" y1="390" x2="840" y2="390" stroke="#a78bfa" stroke-width="2" opacity="0.7"/>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}

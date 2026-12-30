package main

import (
	"fmt"
	"html"
	"math"
	"strings"
)

const (
	width      = 495
	padding    = 24
	inner      = width - 2*padding
	rowH       = 30
	statsTop   = 58
	statsW     = 280
	ringR      = 46
	legendTop  = 295
	legendRowH = 22
	legendGap  = 24
	barTop     = 271
	segGap     = 2
)

var colors = map[string]string{
	"C":          "#555555",
	"C++":        "#f34b7d",
	"Dockerfile": "#384d54",
	"Go":         "#00ADD8",
	"Haskell":    "#5e5086",
	"Java":       "#b07219",
	"JavaScript": "#f1e05a",
	"Kotlin":     "#a97bff",
	"Lua":        "#000080",
	"Makefile":   "#427819",
	"Other":      "#8b949e",
	"PLpgSQL":    "#336790",
	"Python":     "#3572A5",
	"Rust":       "#dea584",
	"SQL":        "#e38c00",
	"Shell":      "#89e051",
	"TypeScript": "#3178c6",
	"Vue":        "#41b883",
}

var fallback = []string{"#6e7781", "#a475f9", "#e16f24", "#0e8a16", "#bf3989", "#1f6feb"}

func colorFor(name string, index int) string {
	if c, ok := colors[name]; ok {
		return c
	}
	return fallback[index%len(fallback)]
}

const font = `"Segoe UI",system-ui,-apple-system,sans-serif`

const styles = `.t{font:600 16px {F};fill:#1f2328}
.h{font:600 11px {F};letter-spacing:.66px;fill:#59636e}
.l{font:13px {F};fill:#59636e}
.v{font:600 14px {F};fill:#1f2328;font-variant-numeric:tabular-nums}
.n{font:13px {F};fill:#1f2328}
.p{font:12px {F};fill:#59636e;font-variant-numeric:tabular-nums}
.g{font:700 32px {F};letter-spacing:-.64px;fill:#0969da}
.bg{fill:#ffffff;stroke:#d0d7de}
.d{stroke:#eaeef2}
.s{stroke:#f0f2f4}
.tr{fill:none;stroke:#eaeef2;stroke-width:7}
.i{fill:none;stroke:#0969da;stroke-width:1.5;stroke-linecap:round;stroke-linejoin:round}
.dot{fill:#0969da}
.ring{fill:none;stroke:#0969da;stroke-width:7;stroke-linecap:round;stroke-dasharray:{C} {C};stroke-dashoffset:{O};animation:ring 1.2s cubic-bezier(.2,.7,.2,1) .3s both}
.gn{transform-box:fill-box;transform-origin:center;animation:pop .5s cubic-bezier(.2,.7,.2,1) 1s both}
.r{animation:row .5s ease-out both}
.b{transform-box:fill-box;transform-origin:left center;animation:grow .9s cubic-bezier(.2,.7,.2,1) .5s both}
@keyframes ring{from{stroke-dashoffset:{C};opacity:0}5%{opacity:1}to{stroke-dashoffset:{O};opacity:1}}
@keyframes pop{from{opacity:0;transform:scale(.85)}to{opacity:1;transform:scale(1)}}
@keyframes row{from{opacity:0;transform:translateX(-6px)}to{opacity:1;transform:translateX(0)}}
@keyframes grow{from{transform:scaleX(0)}to{transform:scaleX(1)}}
@media (prefers-reduced-motion: reduce){
.ring,.gn,.r,.b{animation:none}
}
@media (prefers-color-scheme: dark){
.t,.v,.n{fill:#e6edf3}
.h,.l,.p{fill:#9198a1}
.g,.dot{fill:#4493f8}
.i,.ring{stroke:#4493f8}
.bg{fill:#0d1117;stroke:#30363d}
.d,.tr{stroke:#21262d}
.s{stroke:#1b2028}
}`

var icons = []string{
	`<path d="M8 1.75l1.95 4.1 4.45.55-3.28 3.05.86 4.45L8 11.7l-3.98 2.2.86-4.45L1.6 6.4l4.45-.55z"/>`,
	`<circle cx="8" cy="8" r="2.75"/><path d="M1.5 8h3.75M10.75 8h3.75"/>`,
	`<circle cx="4" cy="3.5" r="1.75"/><circle cx="4" cy="12.5" r="1.75"/><circle cx="12" cy="12.5" r="1.75"/><path d="M4 5.25v5.5M12 10.75V6.5c0-1.1-.9-2-2-2H7.5"/><path d="M9 2.5l-1.75 2L9 6.5"/>`,
	`<circle cx="8" cy="8" r="6.25"/><circle class="dot" cx="8" cy="8" r="1" stroke="none"/>`,
	`<path d="M4 2.5h8.5v11H4A1.5 1.5 0 0 1 2.5 12V4A1.5 1.5 0 0 1 4 2.5z"/><path d="M2.5 12A1.5 1.5 0 0 1 4 10.5h8.5"/>`,
}

func render(title string, s stats, g grade, entries []entry) string {
	circ := 2 * math.Pi * ringR
	offset := circ * g.Percentile / 100
	rows := (len(entries) + 1) / 2
	height := legendTop + rows*legendRowH + 23

	css := strings.NewReplacer("{F}", font, "{C}", fmt.Sprintf("%.2f", circ), "{O}", fmt.Sprintf("%.2f", offset)).Replace(styles)

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="%s">`, width, height, width, height, html.EscapeString(title))
	b.WriteString("\n<style>\n" + css + "\n</style>\n")
	fmt.Fprintf(&b, `<rect class="bg" x="0.5" y="0.5" width="%d" height="%d" rx="10"/>`+"\n", width-1, height-1)
	fmt.Fprintf(&b, `<text class="t" x="%d" y="38">%s</text>`+"\n", padding, html.EscapeString(title))
	fmt.Fprintf(&b, `<text class="h" x="%d" y="37" text-anchor="end">RANK</text>`+"\n", width-padding)

	statRows := []struct {
		label string
		value int
	}{
		{"Stars earned", s.Stars},
		{"Commits (last year)", s.Commits},
		{"Pull requests", s.PRs},
		{"Issues", s.Issues},
		{"Contributed to (last year)", s.Contributed},
	}
	right := padding + statsW - 20
	for i, r := range statRows {
		top := statsTop + i*rowH
		cy := top + rowH/2
		fmt.Fprintf(&b, `<g class="r" style="animation-delay:%.2fs">`, float64(i)*0.08)
		fmt.Fprintf(&b, `<g class="i" transform="translate(%d %d)">%s</g>`, padding, cy-8, icons[i])
		fmt.Fprintf(&b, `<text class="l" x="%d" y="%.1f">%s</text>`, padding+26, float64(cy)+4.5, r.label)
		fmt.Fprintf(&b, `<text class="v" x="%d" y="%d" text-anchor="end">%d</text>`, right, cy+5, r.value)
		b.WriteString("</g>\n")
		if i < len(statRows)-1 {
			fmt.Fprintf(&b, `<line class="s" x1="%d" x2="%d" y1="%.1f" y2="%.1f"/>`+"\n", padding, right, float64(top+rowH)-0.5, float64(top+rowH)-0.5)
		}
	}
	divX := float64(padding+statsW) - 0.5
	fmt.Fprintf(&b, `<line class="d" x1="%.1f" x2="%.1f" y1="%d" y2="%d"/>`+"\n", divX, divX, statsTop, statsTop+5*rowH)

	ringX := (float64(padding+statsW) + float64(width-padding)) / 2
	ringY := float64(statsTop + 5*rowH/2)
	fmt.Fprintf(&b, `<circle class="tr" cx="%.1f" cy="%.1f" r="%d"/>`+"\n", ringX, ringY, ringR)
	fmt.Fprintf(&b, `<circle class="ring" cx="%.1f" cy="%.1f" r="%d" transform="rotate(-90 %.1f %.1f)"/>`+"\n", ringX, ringY, ringR, ringX, ringY)
	fmt.Fprintf(&b, `<text class="g gn" x="%.1f" y="%.1f" text-anchor="middle">%s</text>`+"\n", ringX, ringY+11, html.EscapeString(g.Level))

	sepY := statsTop + 5*rowH + 14
	fmt.Fprintf(&b, `<line class="d" x1="%d" x2="%d" y1="%.1f" y2="%.1f"/>`+"\n", padding, width-padding, float64(sepY)+0.5, float64(sepY)+0.5)
	fmt.Fprintf(&b, `<text class="h" x="%d" y="%d">MOST USED LANGUAGES</text>`+"\n", padding, sepY+31)

	fmt.Fprintf(&b, `<clipPath id="bar"><rect x="%d" y="%d" width="%d" height="8" rx="4"/></clipPath>`+"\n", padding, barTop, inner)
	b.WriteString(`<g class="b" clip-path="url(#bar)">`)
	avail := float64(inner - segGap*(len(entries)-1))
	x := float64(padding)
	for i, e := range entries {
		w := avail * e.Pct / 100
		fmt.Fprintf(&b, `<rect x="%.1f" y="%d" width="%.1f" height="8" fill="%s"/>`, x, barTop, w, colorFor(e.Name, i))
		x += w + segGap
	}
	b.WriteString("</g>\n")

	colW := float64(inner-legendGap) / 2
	for i, e := range entries {
		lx := float64(padding) + float64(i%2)*(colW+legendGap)
		cy := float64(legendTop + (i/2)*legendRowH + legendRowH/2)
		fmt.Fprintf(&b, `<g class="r" style="animation-delay:%.2fs">`, 0.9+float64(i)*0.06)
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4" fill="%s"/>`, lx+4, cy, colorFor(e.Name, i))
		fmt.Fprintf(&b, `<text class="n" x="%.1f" y="%.1f">%s</text>`, lx+16, cy+4.5, html.EscapeString(e.Name))
		fmt.Fprintf(&b, `<text class="p" x="%.1f" y="%.1f" text-anchor="end">%.1f%%</text>`, lx+colW, cy+4, e.Pct)
		b.WriteString("</g>\n")
	}
	b.WriteString("</svg>\n")
	return b.String()
}

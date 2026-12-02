// Package ledcards draws the LED stat cards that sit under the city: a
// summary panel with an active-days ring, a streaks panel with a weekly
// sparkline, a languages panel and a scrolling ticker.
//
// Like the city it uses CSS animation only (GitHub serves README SVGs as
// <img>) and is deterministic, so unchanged data gives a byte-identical file.
package ledcards

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/SaDaGoPia/SaDaGoPia/internal/calendar"
	"github.com/SaDaGoPia/SaDaGoPia/internal/led"
	"github.com/SaDaGoPia/SaDaGoPia/internal/readme"
)

const (
	Width  = 1200
	Height = 664

	labelPitch = 5.0
	labelR     = 1.9
	valuePitch = 11.0
	valueR     = 4.4

	ringCX, ringCY = 452.0, 134.0

	maxLanguages = 4
	barDots      = 46
	tickerSpeed  = 60.0 // px per second
)

// Input is everything the cards show.
type Input struct {
	Stats     readme.UserStats
	Calendar  calendar.Calendar
	Start     time.Time // date of Calendar[0][0]
	Languages map[string]int
	Ticker    []string
}

type slide struct{ label, value, sub string }

var f = led.F

// Render returns the complete SVG document.
func Render(in Input) string {
	st := in.Calendar.Stats()
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`, Width, Height, Width, Height)
	writeStyle(&b)

	panel(&b, 0, 0, 592, 300)
	panel(&b, 608, 0, 592, 300)
	panel(&b, 0, 316, 1200, 264)
	panel(&b, 0, 596, 1200, 68)

	writeSummary(&b, in, st)
	writeStreaks(&b, in, st)
	writeLanguages(&b, in.Languages)
	writeTicker(&b, in.Ticker)

	b.WriteString(`</svg>`)
	return b.String()
}

func panel(b *strings.Builder, x, y, w, h float64) {
	fmt.Fprintf(b, `<rect x="%s" y="%s" width="%s" height="%s" rx="14" fill="#050b0c" stroke="#0e2a2d"/>`, f(x), f(y), f(w), f(h))
}

func slideKeyframes(name string, n int) string {
	end := 100.0 / float64(n)
	return fmt.Sprintf(`@keyframes %s{0%%{opacity:0}1%%{opacity:1}2%%{opacity:.25}3%%{opacity:1}%s%%{opacity:1}%s%%{opacity:.3}%s%%{opacity:0}100%%{opacity:0}}`,
		name, f(end-2), f(end-1), f(end))
}

func writeStyle(b *strings.Builder) {
	b.WriteString(`<style>`)
	b.WriteString(`.lb{fill:#3fb3bf}.vl{fill:#5ff0fa}.sb{fill:#2a8a94}.rl{fill:#3fe0ec}.ru{fill:#0d2629}.hl{fill:#e8feff}`)
	b.WriteString(`.sp{fill:#13616a}.spb{fill:#5ff0fa}.bu{fill:#0c2326}.tk{fill:#4fe3f0}`)
	b.WriteString(`.b0{fill:#5ff0fa;stroke:#5ff0fa}.b1{fill:#3cc9d4;stroke:#3cc9d4}.b2{fill:#2aa3ad;stroke:#2aa3ad}.b3{fill:#1f7f89;stroke:#1f7f89}.bu{stroke:#0c2326}`)
	b.WriteString(`.b0,.b1,.b2,.b3,.bu{stroke-width:0}`)
	b.WriteString(`.s3{opacity:0;animation:k3 12s linear infinite both}` + slideKeyframes("k3", 3))
	b.WriteString(`.s4{opacity:0;animation:k4 16s linear infinite both}` + slideKeyframes("k4", 4))
	fmt.Fprintf(b, `.spin{transform-origin:%spx %spx;animation:spin 6s linear infinite}@keyframes spin{to{transform:rotate(360deg)}}`, f(ringCX), f(ringCY))
	b.WriteString(`.wv{opacity:0;animation:wave 8s linear infinite}@keyframes wave{0%{opacity:0}3%{opacity:1}9%{opacity:0}100%{opacity:0}}`)
	b.WriteString(`.ch{animation:charge 10s linear infinite both}@keyframes charge{0%{opacity:.2}5%{opacity:1}92%{opacity:1}100%{opacity:.2}}`)
	b.WriteString(`.tm{animation:tick var(--d) linear infinite}@keyframes tick{to{transform:translateX(var(--w))}}`)
	// Phones: GitHub shows the card at ~30% scale; drop the small print.
	b.WriteString(`@media (max-width:700px){.sb{display:none}.b0,.b1,.b2,.b3,.bu{stroke-width:2.6}}`)
	b.WriteString(`@media (prefers-reduced-motion:reduce){*{animation:none!important}.first{opacity:1}}`)
	b.WriteString(`</style>`)
}

// fitPitch shrinks big digits so long values stay inside maxWidth.
func fitPitch(s string, pitch, maxWidth float64) float64 {
	if w := led.TextWidth(s, pitch); w > maxWidth {
		return pitch * maxWidth / w
	}
	return pitch
}

func writeSlides(b *strings.Builder, class string, x float64, slides []slide, valueMax float64) {
	for i, s := range slides {
		extra := ""
		if i == 0 {
			extra = " first"
		}
		period := 4.0
		fmt.Fprintf(b, `<g class="%s%s" style="animation-delay:%ss">`, class, extra, f(float64(i)*period))
		led.WriteDots(b, "lb", led.Text(s.label, x, 28, labelPitch), labelR)
		p := fitPitch(s.value, valuePitch, valueMax)
		led.WriteDots(b, "vl", led.Text(s.value, x, 86, p), valueR*p/valuePitch)
		led.WriteDots(b, "sb", led.Text(s.sub, x, 190, labelPitch), labelR)
		b.WriteString(`</g>`)
	}
}

func writeSummary(b *strings.Builder, in Input, st calendar.Stats) {
	s := in.Stats
	writeSlides(b, "s3", 28, []slide{
		{"STARS EARNED", strconv.Itoa(s.Stars), fmt.Sprintf("TOTAL REPOS %d", s.Repos)},
		{"COMMITS", strconv.Itoa(s.Commits), "ALL TIME"},
		{"FOLLOWERS", strconv.Itoa(s.Followers), "ON GITHUB"},
	}, 300)

	pct := 0.0
	if st.Days > 0 {
		pct = float64(st.ActiveDays) / float64(st.Days)
	}
	// Three concentric rings of LEDs, lit clockwise from 12 o'clock.
	b.WriteString(`<g>`)
	for _, r := range []float64{100, 91, 82} {
		n := int(2 * math.Pi * r / 7)
		lit := int(math.Round(pct * float64(n)))
		for i := 0; i < n; i++ {
			a := -math.Pi/2 + 2*math.Pi*float64(i)/float64(n)
			class := "ru"
			if i < lit {
				class = "rl"
			}
			fmt.Fprintf(b, `<circle class="%s" cx="%s" cy="%s" r="2.3"/>`, class, f(ringCX+r*math.Cos(a)), f(ringCY+r*math.Sin(a)))
		}
	}
	b.WriteString(`</g>`)
	fmt.Fprintf(b, `<g class="spin"><circle class="hl" cx="%s" cy="%s" r="3.4"/></g>`, f(ringCX), f(ringCY-91))

	label := strconv.Itoa(int(math.Round(pct*100))) + "%"
	const p = 6.0
	led.WriteDots(b, "vl", led.Text(label, ringCX-led.TextWidth(label, p)/2, ringCY-3*p, p), 2.4)
	const lp = 3.0
	led.WriteDots(b, "sb", led.Text("ACTIVE DAYS", ringCX-led.TextWidth("ACTIVE DAYS", lp)/2, 250, lp), 1.2)
}

func writeStreaks(b *strings.Builder, in Input, st calendar.Stats) {
	const x = 636.0
	bm := in.Calendar.BestMonth(in.Start)
	monthSub := "NO DATA YET"
	if bm.Total > 0 {
		monthSub = fmt.Sprintf("%s %d", strings.ToUpper(bm.Month.String()[:3]), bm.Year)
	}
	slides := []slide{
		{"LONGEST STREAK", strconv.Itoa(st.LongestStreak), "DAYS IN A ROW"},
		{"CURRENT STREAK", strconv.Itoa(st.CurrentStreak), "DAYS IN A ROW"},
		{"BEST DAY", strconv.Itoa(st.BestDay), "CONTRIBUTIONS"},
		{"BEST MONTH", strconv.Itoa(bm.Total), monthSub},
	}
	writeSlides(b, "s4", x, slides, 400)
	// Slide counter, right-aligned, in step with the slides.
	for i := range slides {
		c := fmt.Sprintf("%d/%d", i+1, len(slides))
		extra := ""
		if i == 0 {
			extra = " first"
		}
		fmt.Fprintf(b, `<g class="s4%s" style="animation-delay:%ss">`, extra, f(float64(i)*4))
		led.WriteDots(b, "sb", led.Text(c, 1172-led.TextWidth(c, labelPitch), 28, labelPitch), labelR)
		b.WriteString(`</g>`)
	}

	// Sparkline: one column of LEDs per week; a light wave runs across it.
	weeks := in.Calendar.WeeklyTotals()
	if len(weeks) == 0 {
		return
	}
	peak := 0
	for _, n := range weeks {
		peak = max(peak, n)
	}
	const (
		left, right, base = 640.0, 1168.0, 284.0
		step, maxDots     = 4.6, 10
	)
	slot := (right - left) / float64(len(weeks))
	for w, n := range weeks {
		cx := left + slot*(float64(w)+0.5)
		dots := 1
		if n > 0 && peak > 0 {
			dots = max(1, int(math.Ceil(float64(n)/float64(peak)*maxDots)))
		}
		class := "sp"
		if n > 0 && n == peak {
			class = "spb"
		}
		fmt.Fprintf(b, `<g class="%s">`, class)
		for d := 0; d < dots; d++ {
			fmt.Fprintf(b, `<circle cx="%s" cy="%s" r="1.7"/>`, f(cx), f(base-float64(d)*step))
		}
		b.WriteString(`</g>`)
		fmt.Fprintf(b, `<circle class="hl wv" cx="%s" cy="%s" r="2" style="animation-delay:%ss"/>`,
			f(cx), f(base-float64(dots-1)*step), f(float64(w)*0.07))
	}
}

type lang struct {
	name  string
	bytes int
}

// TopLanguages returns the biggest languages by bytes, largest first, with
// their share of the total in percent (rounded).
func TopLanguages(m map[string]int, n int) ([]string, []int) {
	var all []lang
	total := 0
	for k, v := range m {
		if v > 0 {
			all = append(all, lang{k, v})
			total += v
		}
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].bytes != all[j].bytes {
			return all[i].bytes > all[j].bytes
		}
		return all[i].name < all[j].name
	})
	if len(all) > n {
		all = all[:n]
	}
	names := make([]string, len(all))
	pcts := make([]int, len(all))
	for i, l := range all {
		names[i] = l.name
		pcts[i] = int(math.Round(float64(l.bytes) * 100 / float64(total)))
	}
	return names, pcts
}

func writeLanguages(b *strings.Builder, m map[string]int) {
	led.WriteDots(b, "lb", led.Text("LANGUAGES", 28, 340, labelPitch), labelR)
	note := "BY BYTES OF CODE"
	led.WriteDots(b, "sb", led.Text(note, 1172-led.TextWidth(note, 3), 344, 3), 1.2)

	names, pcts := TopLanguages(m, maxLanguages)
	if len(names) == 0 {
		led.WriteDots(b, "sb", led.Text("NO DATA YET", 28, 420, labelPitch), labelR)
		return
	}
	const barX, barPitch = 400.0, 12.0
	for i, name := range names {
		y := 392 + float64(i)*47
		if r := []rune(name); len(r) > 12 {
			name = string(r[:12])
		}
		led.WriteDots(b, "lb", led.Text(name, 28, y, labelPitch), labelR)

		lit := int(math.Round(float64(pcts[i]) / 100 * barDots))
		if pcts[i] > 0 {
			lit = max(1, lit)
		}
		cy := y + 3*labelPitch
		b.WriteString(`<g class="bu">`)
		for d := lit; d < barDots; d++ {
			fmt.Fprintf(b, `<circle cx="%s" cy="%s" r="3.6"/>`, f(barX+float64(d)*barPitch), f(cy))
		}
		b.WriteString(`</g>`)
		fmt.Fprintf(b, `<g class="b%d">`, min(i, 3))
		for d := 0; d < lit; d++ {
			fmt.Fprintf(b, `<circle class="ch" cx="%s" cy="%s" r="4" style="animation-delay:%ss"/>`,
				f(barX+float64(d)*barPitch), f(cy), f(float64(i)*0.4+float64(d)*0.035))
		}
		b.WriteString(`</g>`)
		pct := strconv.Itoa(pcts[i]) + "%"
		led.WriteDots(b, "vl", led.Text(pct, 1172-led.TextWidth(pct, labelPitch), y, labelPitch), labelR)
	}
}

func writeTicker(b *strings.Builder, items []string) {
	if len(items) == 0 {
		return
	}
	const y, p = 613.0, 5.0
	text := strings.Join(items, "  *  ") + "  *  "
	w := float64(len([]rune(text))*6) * p
	b.WriteString(`<defs><clipPath id="tc"><rect x="2" y="598" width="1196" height="64"/></clipPath>`)
	b.WriteString(`<linearGradient id="fl"><stop offset="0" stop-color="#050b0c"/><stop offset="1" stop-color="#050b0c" stop-opacity="0"/></linearGradient>`)
	b.WriteString(`<linearGradient id="fr"><stop offset="0" stop-color="#050b0c" stop-opacity="0"/><stop offset="1" stop-color="#050b0c"/></linearGradient></defs>`)
	fmt.Fprintf(b, `<g clip-path="url(#tc)"><g class="tm" style="--w:-%spx;--d:%ss">`, f(w), f(w/tickerSpeed))
	// Two copies back to back, so the loop is seamless.
	dots := append(led.Text(text, 24, y, p), led.Text(text, 24+w, y, p)...)
	led.WriteDots(b, "tk", dots, 1.9)
	b.WriteString(`</g></g>`)
	// Soft edges: the text fades in and out instead of being cut off.
	b.WriteString(`<rect x="2" y="598" width="90" height="64" fill="url(#fl)"/><rect x="1108" y="598" width="90" height="64" fill="url(#fr)"/>`)
}

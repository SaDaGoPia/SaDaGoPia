// Package isocity draws the contribution calendar as an isometric city of
// floating LEDs under an animated aurora, with a dot-matrix scoreboard that
// cycles through the profile's numbers.
//
// Everything animates with CSS keyframes only: GitHub serves README SVGs as
// <img>, which allows CSS/SMIL animation but no script and no interaction.
// Output is deterministic (no clock, no randomness) so an unchanged calendar
// produces a byte-identical file and the workflow has nothing to commit.
package isocity

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/SaDaGoPia/SaDaGoPia/internal/calendar"
)

const (
	Width  = 1200
	Height = 640

	tileX     = 14.0 // half-width of one isometric tile
	tileY     = 7.0  // half-height of one isometric tile
	ledStep   = 7.0  // vertical distance between stacked LEDs
	maxLevels = 12   // tallest column, in LEDs
	ledR      = 2.7
	groundR   = 1.9
	originY   = 200.0

	waveCycle = 9.0  // seconds for the scan wave to cross the city and rest
	waveStep  = 0.09 // delay between consecutive weeks
)

// Input is everything the card shows.
type Input struct {
	Calendar calendar.Calendar
	Stars    int
	Commits  int
	Handle   string
}

// The level palette runs from deep teal at street level to near-white at the
// top of the tallest towers.
var levelColors = func() []string {
	stops := []string{"#0b5f66", "#0f8f99", "#22c7d6", "#5ee8f2", "#c9fbff"}
	out := make([]string, maxLevels)
	for i := range out {
		t := float64(i) / float64(maxLevels-1) * float64(len(stops)-1)
		j := int(t)
		if j >= len(stops)-1 {
			out[i] = stops[len(stops)-1]
			continue
		}
		out[i] = mix(stops[j], stops[j+1], t-float64(j))
	}
	return out
}()

func mix(a, b string, t float64) string {
	pa, _ := strconv.ParseInt(a[1:], 16, 64)
	pb, _ := strconv.ParseInt(b[1:], 16, 64)
	ch := func(shift uint) int {
		x, y := float64((pa>>shift)&255), float64((pb>>shift)&255)
		return int(math.Round(x + (y-x)*t))
	}
	return fmt.Sprintf("#%02x%02x%02x", ch(16), ch(8), ch(0))
}

// hash is a stable pseudo-random number in [0, 1) for decorative choices.
func hash(a, b, salt float64) float64 {
	x := math.Sin(a*12.9898+b*78.233+salt) * 43758.5453
	return x - math.Floor(x)
}

func f(v float64) string { return strconv.FormatFloat(math.Round(v*10)/10, 'f', -1, 64) }

// Levels converts a day's count to a column height in LEDs (0 for none).
// A square-root scale keeps light days visible next to a few huge ones.
func Levels(count, maxCount int) int {
	if count <= 0 || maxCount <= 0 {
		return 0
	}
	l := int(math.Ceil(math.Sqrt(float64(count)/float64(maxCount)) * maxLevels))
	return max(1, min(maxLevels, l))
}

type column struct {
	week, day int
	gx, gy    float64 // ground point
	levels    int
}

// Render returns the complete SVG document.
func Render(in Input) string {
	cal := in.Calendar
	st := cal.Stats()
	weeks := len(cal)
	originX := float64(Width)/2 - (float64(weeks-1)*tileX-6*tileX)/2

	var cols []column
	for w, week := range cal {
		for d, n := range week {
			if n == calendar.Missing {
				continue
			}
			cols = append(cols, column{
				week: w, day: d,
				gx:     originX + float64(w)*tileX - float64(d)*tileX,
				gy:     originY + float64(w)*tileY + float64(d)*tileY,
				levels: Levels(n, st.Max),
			})
		}
	}
	// Painter's order: far (top of screen) to near.
	sort.SliceStable(cols, func(i, j int) bool {
		if cols[i].gy != cols[j].gy {
			return cols[i].gy < cols[j].gy
		}
		return cols[i].gx < cols[j].gx
	})

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`, Width, Height, Width, Height)
	writeDefs(&b)

	b.WriteString(`<rect width="1200" height="640" rx="16" fill="url(#bg)"/>`)
	writeStars(&b)
	writeAurora(&b)

	// Ground plane: one dim LED per day.
	b.WriteString(`<g fill="#14363a">`)
	for _, c := range cols {
		fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="%s"/>`, f(c.gx), f(c.gy), f(groundR))
	}
	b.WriteString(`</g>`)

	// Towers, glowing.
	b.WriteString(`<g class="tw" filter="url(#glow)">`)
	for _, c := range cols {
		for l := 0; l < c.levels; l++ {
			fmt.Fprintf(&b, `<circle class="l%d" cx="%s" cy="%s" r="%s"/>`, l, f(c.gx), f(c.gy-float64(l+1)*ledStep), f(ledR))
		}
	}
	b.WriteString(`</g>`)

	// Scan wave: the top LED of every tower flashes as a wave sweeps by.
	// A few towers also have a "window" that flickers on its own.
	b.WriteString(`<g>`)
	for _, c := range cols {
		if c.levels == 0 {
			continue
		}
		top := c.gy - float64(c.levels)*ledStep
		fmt.Fprintf(&b, `<circle class="wv" cx="%s" cy="%s" r="%s" style="animation-delay:%ss"/>`,
			f(c.gx), f(top), f(ledR+0.6), f(float64(c.week)*waveStep+float64(c.day)*0.02))
		if c.levels >= 3 && hash(float64(c.week), float64(c.day), 5) < 0.18 {
			l := 1 + int(hash(float64(c.week), float64(c.day), 9)*float64(c.levels-1))
			fmt.Fprintf(&b, `<circle class="fl" cx="%s" cy="%s" r="%s" style="animation-delay:%ss"/>`,
				f(c.gx), f(c.gy-float64(l)*ledStep), f(ledR), f(hash(float64(c.week), float64(c.day), 13)*6))
		}
	}
	b.WriteString(`</g>`)

	writeScoreboard(&b, in, st)
	writeSignature(&b, in.Handle)

	b.WriteString(`</svg>`)
	return b.String()
}

func writeDefs(b *strings.Builder) {
	b.WriteString(`<defs>`)
	b.WriteString(`<linearGradient id="bg" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#03080b"/><stop offset=".55" stop-color="#061114"/><stop offset="1" stop-color="#070c0d"/></linearGradient>`)
	b.WriteString(`<linearGradient id="au1" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#2bff9e" stop-opacity="0"/><stop offset=".5" stop-color="#2bff9e" stop-opacity=".55"/><stop offset="1" stop-color="#22d3ee" stop-opacity="0"/></linearGradient>`)
	b.WriteString(`<linearGradient id="au2" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#22d3ee" stop-opacity="0"/><stop offset=".5" stop-color="#22d3ee" stop-opacity=".45"/><stop offset="1" stop-color="#8b5cf6" stop-opacity="0"/></linearGradient>`)
	b.WriteString(`<linearGradient id="au3" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#8b5cf6" stop-opacity="0"/><stop offset=".5" stop-color="#a78bfa" stop-opacity=".3"/><stop offset="1" stop-color="#2bff9e" stop-opacity="0"/></linearGradient>`)
	b.WriteString(`<filter id="blur" x="-20%" y="-50%" width="140%" height="200%"><feGaussianBlur stdDeviation="26"/></filter>`)
	b.WriteString(`<filter id="glow" x="-5%" y="-5%" width="110%" height="110%"><feGaussianBlur stdDeviation="2.2" result="g"/><feMerge><feMergeNode in="g"/><feMergeNode in="SourceGraphic"/></feMerge></filter>`)
	b.WriteString(`</defs>`)

	b.WriteString(`<style>`)
	for i, c := range levelColors {
		fmt.Fprintf(b, `.l%d{fill:%s;stroke:%s}`, i, c, c)
	}
	b.WriteString(fmt.Sprintf(`.wv{fill:#e8feff;opacity:0;animation:wave %ss linear infinite}`, f(waveCycle)))
	b.WriteString(`@keyframes wave{0%{opacity:0}2%{opacity:1}7%{opacity:0}100%{opacity:0}}`)
	b.WriteString(`.fl{fill:#fff7c2;opacity:0;animation:flick 6s steps(1) infinite}`)
	b.WriteString(`@keyframes flick{0%{opacity:0}40%{opacity:.95}46%{opacity:.2}50%{opacity:.95}80%{opacity:0}100%{opacity:0}}`)
	b.WriteString(`.st{fill:#cfefff;animation:tw 4s ease-in-out infinite}`)
	b.WriteString(`@keyframes tw{0%,100%{opacity:.15}50%{opacity:.85}}`)
	b.WriteString(`.a1{animation:sway 18s ease-in-out infinite alternate}`)
	b.WriteString(`.a2{animation:sway 26s ease-in-out infinite alternate-reverse}`)
	b.WriteString(`.a3{animation:sway 34s ease-in-out infinite alternate}`)
	b.WriteString(`@keyframes sway{0%{transform:translateX(-70px);opacity:.55}50%{opacity:1}100%{transform:translateX(70px);opacity:.7}}`)
	b.WriteString(`.sl{opacity:0;animation:slide 20s linear infinite both}`)
	b.WriteString(`@keyframes slide{0%{opacity:0}1%{opacity:1}2%{opacity:.25}3%{opacity:1}18%{opacity:1}19%{opacity:.3}20%{opacity:0}100%{opacity:0}}`)
	b.WriteString(`.lb{fill:#3fb3bf}.vl{fill:#5ff0fa}.sb{fill:#2a8a94}.sg{fill:#2bd9c4}.sg2{fill:#1f7a80}`)
	// Phones: GitHub shows the card at ~30% scale, so drop the small print,
	// blow up the scoreboard and signature, and thicken the tower LEDs. Inside
	// an <img>, max-width is measured against the rendered image width.
	b.WriteString(`.tw{stroke-width:0}`)
	b.WriteString(`.bd{transform-origin:1160px 40px}.sg{transform-origin:40px 600px}`)
	b.WriteString(`@media (max-width:700px){.sb,.sg2,.st2{display:none}.tw{stroke-width:2.6}.bd{transform:scale(1.5)}.sg{transform:scale(1.8)}}`)
	b.WriteString(`@media (prefers-reduced-motion:reduce){*{animation:none!important}.s0{opacity:1}}`)
	b.WriteString(`</style>`)
}

func writeStars(b *strings.Builder) {
	b.WriteString(`<g>`)
	for i := 0; i < 70; i++ {
		fi := float64(i)
		x := 20 + hash(fi, 1, 3)*1160
		y := 18 + hash(fi, 2, 7)*300
		r := 0.6 + hash(fi, 3, 11)*0.9
		cls := "st"
		if i%2 == 1 {
			cls = "st st2"
		}
		fmt.Fprintf(b, `<circle class="%s" cx="%s" cy="%s" r="%s" style="animation-delay:-%ss"/>`, cls, f(x), f(y), f(r), f(hash(fi, 4, 17)*4))
	}
	b.WriteString(`</g>`)
}

func writeAurora(b *strings.Builder) {
	b.WriteString(`<g filter="url(#blur)">`)
	b.WriteString(`<path class="a1" fill="url(#au1)" d="M-120 150C120 40 330 210 580 110S960 20 1320 130L1320 250C1000 140 820 320 580 220S140 150-120 270Z"/>`)
	b.WriteString(`<path class="a2" fill="url(#au2)" d="M-120 90C200 10 420 150 660 70S1050 0 1320 60L1320 170C1050 90 860 230 640 160S220 110-120 190Z"/>`)
	b.WriteString(`<path class="a3" fill="url(#au3)" d="M-120 210C180 120 420 290 700 190S1080 130 1320 200L1320 300C1080 230 880 360 680 290S200 230-120 320Z"/>`)
	b.WriteString(`</g>`)
}

type slide struct {
	label, value, sub string
}

func writeScoreboard(b *strings.Builder, in Input, st calendar.Stats) {
	pct := 0
	if st.Days > 0 {
		pct = int(math.Round(float64(st.ActiveDays) * 100 / float64(st.Days)))
	}
	slides := []slide{
		{"CONTRIBUTIONS", strconv.Itoa(st.Total), "LAST 12 MONTHS"},
		{"ACTIVE DAYS", strconv.Itoa(pct) + "%", fmt.Sprintf("%d OF %d DAYS", st.ActiveDays, st.Days)},
		{"LONGEST STREAK", strconv.Itoa(st.LongestStreak), fmt.Sprintf("CURRENT %d", st.CurrentStreak)},
		{"BEST DAY", strconv.Itoa(st.BestDay), "CONTRIBUTIONS"},
		{"STARS EARNED", strconv.Itoa(in.Stars), fmt.Sprintf("COMMITS %d", in.Commits)},
	}

	const (
		px, py   = 730.0, 40.0
		small    = 4.0
		big      = 9.0
		smallR   = 1.5
		bigR     = 3.6
		valueTop = py + 7*small + 22
		subTop   = valueTop + 7*big + 18
	)
	period := 20.0 / float64(len(slides))
	for i, s := range slides {
		fmt.Fprintf(b, `<g class="sl s%d" style="animation-delay:%ss">`, i, f(float64(i)*period))
		b.WriteString(`<g class="bd">`)
		writeDots(b, "lb", textDots(s.label, px, py, small), smallR)
		writeDots(b, "vl", textDots(s.value, px, valueTop, big), bigR)
		b.WriteString(`</g>`)
		writeDots(b, "sb", textDots(s.sub, px, subTop, small), smallR)
		// Slide counter, right-aligned: "1/5".
		counter := fmt.Sprintf("%d/%d", i+1, len(slides))
		cw := float64(len(counter)*6-1) * small
		writeDots(b, "sb", textDots(counter, Width-40-cw, py, small), smallR)
		b.WriteString(`</g>`)
	}
}

func writeSignature(b *strings.Builder, handle string) {
	writeDots(b, "sg", textDots("@"+handle, 40, 572, 4), 1.5)
	writeDots(b, "sg2", textDots("52 WEEKS OF CODE", 40, 604, 3), 1.1)
}

func writeDots(b *strings.Builder, class string, dots []dot, r float64) {
	if len(dots) == 0 {
		return
	}
	fmt.Fprintf(b, `<g class="%s">`, class)
	for _, d := range dots {
		fmt.Fprintf(b, `<circle cx="%s" cy="%s" r="%s"/>`, f(d.x), f(d.y), f(r))
	}
	b.WriteString(`</g>`)
}

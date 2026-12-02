// Package eye renders the contribution calendar as a grid of dots that
// periodically turns into one of two illustrated eyes (Ender / Smaug) and
// back, using SMIL colour animation only (GitHub serves README SVGs as <img>,
// so there is no scripting or interaction).
//
// It is a 1:1 port of the original contribution_eye.py: the output is meant
// to be byte-identical for the same input (see eye_test.go).
package eye

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

const (
	cell     = 10
	gap      = 3
	lidRows  = 1
	EmptyHex = "#161b22"

	restingHold = 10.0
	blinkClose  = 0.20
	blinkOpen   = 0.25
)

// Resolver returns the colour of the dot at (col, row) for one keyframe.
type Resolver func(col, row int) string

type palette struct {
	lid              string
	lidNoise         float64
	pupil            string
	irisBands        []string
	sclera           string
	scleraNoiseColor string
	catchlight       string
	pupilHalfWidth   float64
	irisMaxWidth     float64
	swirl            bool
}

var palettes = map[string]palette{
	// The Eye of Ender (End Portal item) -- not the Enderman's eye.
	"ender": {
		lid: "#241a30", lidNoise: 0.06, pupil: "#050208",
		irisBands:        []string{"#0a3d33", "#12735f", "#1fae87", "#3fd39a", "#8fe000"},
		sclera:           "#a698bb",
		scleraNoiseColor: "#5c4d6e",
		catchlight:       "#eafff6",
		pupilHalfWidth:   2.0, irisMaxWidth: 9, swirl: true,
	},
	"smaug": {
		lid: "#2b1405", lidNoise: 0.08, pupil: "#100600",
		irisBands:        []string{"#3a0a02", "#8a1f04", "#d9530a", "#ffb020", "#ffe29a"},
		sclera:           "#4a2510",
		scleraNoiseColor: "#20100a",
		catchlight:       "#fff6d9",
		pupilHalfWidth:   2.3, irisMaxWidth: 10, swirl: false,
	},
}

type gaze struct{ col, row float64 }

var gazeOffsets = map[string]gaze{
	"center": {0, 0},
	"left":   {-3, 0},
	"right":  {3, 0},
}

// pyRound mirrors Python's round(): ties go to the even neighbour.
func pyRound(v float64) float64 { return math.RoundToEven(v) }

func seeded(col, row, salt float64) float64 {
	x := math.Sin(col*12.9898+row*78.233+salt) * 43758.5453
	return x - math.Floor(x)
}

func hexToRGB(h string) (float64, float64, float64) {
	n, _ := strconv.ParseInt(h[1:], 16, 64)
	return float64((n >> 16) & 255), float64((n >> 8) & 255), float64(n & 255)
}

func rgbToHex(r, g, b float64) string {
	c := func(v float64) int { return int(math.Max(0, math.Min(255, pyRound(v)))) }
	return fmt.Sprintf("#%02x%02x%02x", c(r), c(g), c(b))
}

// Mix linearly interpolates two #rrggbb colours.
func Mix(a, b string, t float64) string {
	ar, ag, ab := hexToRGB(a)
	br, bg, bb := hexToRGB(b)
	return rgbToHex(ar+(br-ar)*t, ag+(bg-ag)*t, ab+(bb-ab)*t)
}

// Shade lightens (amount > 0) or darkens (amount <= 0) a colour.
func Shade(h string, amount float64) string {
	target := 0.0
	if amount > 0 {
		target = 255
	}
	return Mix(h, rgbToHex(target, target, target), math.Abs(amount))
}

func eyeColor(col, row, cols, rows int, variant string, g gaze) string {
	p := palettes[variant]
	centerCol := float64(cols-1)/2 + g.col
	centerRow := float64(rows-1)/2 + g.row
	dCol := float64(col) - centerCol
	dRow := float64(row) - centerRow
	absDCol, absDRow := math.Abs(dCol), math.Abs(dRow)
	fc, fr := float64(col), float64(row)

	if row < lidRows || row >= rows-lidRows {
		return Shade(p.lid, (seeded(fc, fr, 11)-0.5)*p.lidNoise)
	}

	rowHalf := float64(rows-1) / 2
	innerHalf := rowHalf - lidRows
	rowFrac := 0.0
	if innerHalf > 0 {
		rowFrac = math.Min(1.0, absDRow/innerHalf)
	}

	if fc == pyRound(centerCol-3) && fr == pyRound(centerRow-1) {
		return p.catchlight
	}

	pupilHalf := p.pupilHalfWidth * math.Sqrt(math.Max(0, 1-rowFrac*rowFrac))
	if absDCol <= pupilHalf {
		return Shade(p.pupil, (seeded(fc, fr, 22)-0.5)*0.05)
	}

	irisHalf := p.irisMaxWidth * math.Sqrt(math.Max(0, 1-rowFrac*rowFrac*0.6))
	if absDCol <= irisHalf && irisHalf > pupilHalf {
		t := (absDCol - pupilHalf) / (irisHalf - pupilHalf)
		if p.swirl {
			angle := math.Atan2(dRow, dCol)
			t += math.Sin(angle*3+absDCol*0.9) * 0.15
		}
		bandPos := math.Max(0, math.Min(0.999, t))
		scaled := bandPos * float64(len(p.irisBands)-1)
		i := int(scaled)
		next := i + 1
		if next > len(p.irisBands)-1 {
			next = len(p.irisBands) - 1
		}
		base := Mix(p.irisBands[i], p.irisBands[next], scaled-float64(i))
		k := 0.18
		if p.swirl {
			k = 0.14
		}
		return Shade(base, (seeded(fc, fr, 33)-0.5)*k)
	}

	noise := (seeded(fc, fr, 44) - 0.5) * 0.5
	base := p.sclera
	if noise > 0.15 {
		base = p.scleraNoiseColor
	}
	return Shade(base, (seeded(fc, fr, 55)-0.5)*0.12)
}

func blinkColor(col, row int, variant string) string {
	p := palettes[variant]
	return Shade(p.lid, (seeded(float64(col), float64(row), 77)-0.5)*p.lidNoise)
}

type step struct {
	dur float64
	res Resolver
}

func gazeBlock(cols, rows int, variant string) []step {
	at := func(pos string) Resolver {
		g := gazeOffsets[pos]
		return func(c, r int) string { return eyeColor(c, r, cols, rows, variant, g) }
	}
	blink := func(c, r int) string { return blinkColor(c, r, variant) }
	return []step{
		{1.3, at("center")},
		{0.5, at("left")},
		{1.0, at("left")},
		{blinkClose, blink},
		{blinkOpen, at("center")},
		{0.8, at("center")},
		{0.5, at("right")},
		{1.0, at("right")},
		{blinkClose, blink},
		{blinkOpen, at("center")},
		{0.8, at("center")},
	}
}

type keyframe struct {
	at  float64
	res Resolver
}

func buildSchedule(cols, rows int, real Resolver) []keyframe {
	closeEye := func(v string) Resolver {
		return func(c, r int) string { return blinkColor(c, r, v) }
	}
	openCenter := func(v string) Resolver {
		return func(c, r int) string { return eyeColor(c, r, cols, rows, v, gazeOffsets["center"]) }
	}

	steps := []step{{0.0, real}, {restingHold, real}, {blinkClose, closeEye("ender")}, {blinkOpen, openCenter("ender")}}
	steps = append(steps, gazeBlock(cols, rows, "ender")...)
	steps = append(steps,
		step{blinkClose, closeEye("ender")}, step{blinkOpen, real}, step{restingHold, real},
		step{blinkClose, closeEye("smaug")}, step{blinkOpen, openCenter("smaug")})
	steps = append(steps, gazeBlock(cols, rows, "smaug")...)
	steps = append(steps, step{blinkClose, closeEye("smaug")}, step{blinkOpen, real})

	out := make([]keyframe, 0, len(steps))
	elapsed := 0.0
	for _, s := range steps {
		elapsed += s.dur
		out = append(out, keyframe{elapsed, s.res})
	}
	return out
}

// pyFloat formats a float the way Python's str() does for the values used
// here (integers and halves): "5.0", "18.0", "5.5".
func pyFloat(v float64) string {
	s := strconv.FormatFloat(v, 'f', -1, 64)
	if !strings.ContainsAny(s, ".e") {
		s += ".0"
	}
	return s
}

// Render builds the SVG. colors[week][weekday] holds each day's real colour;
// missing cells render as EmptyHex.
func Render(colors [][]string, cols, rows int) string {
	real := func(c, r int) string {
		if c < len(colors) && r < len(colors[c]) && colors[c][r] != "" {
			return colors[c][r]
		}
		return EmptyHex
	}

	schedule := buildSchedule(cols, rows, real)
	total := schedule[len(schedule)-1].at
	times := make([]string, len(schedule))
	for i, k := range schedule {
		times[i] = fmt.Sprintf("%.4f", k.at/total)
	}
	keyTimes := strings.Join(times, ";")

	width := cols*(cell+gap) - gap
	height := rows*(cell+gap) - gap

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`, width, height, width, height)
	values := make([]string, len(schedule))
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			cx := float64(col*(cell+gap)) + cell/2.0
			cy := float64(row*(cell+gap)) + cell/2.0
			for i, k := range schedule {
				values[i] = k.res(col, row)
			}
			fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="%s"><animate attributeName="fill" values="%s" keyTimes="%s" dur="%.2fs" repeatCount="indefinite" calcMode="linear"/></circle>`,
				pyFloat(cx), pyFloat(cy), pyFloat(cell/2.0), strings.Join(values, ";"), keyTimes, total)
		}
	}
	b.WriteString("</svg>")
	return b.String()
}

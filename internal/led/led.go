package led

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// F formats a coordinate with at most one decimal, keeping the SVG small.
func F(v float64) string { return strconv.FormatFloat(math.Round(v*10)/10, 'f', -1, 64) }

// Hash is a stable pseudo-random number in [0, 1) for decorative choices, so
// output stays deterministic.
func Hash(a, b, salt float64) float64 {
	x := math.Sin(a*12.9898+b*78.233+salt) * 43758.5453
	return x - math.Floor(x)
}

// Mix linearly interpolates two #rrggbb colours.
func Mix(a, b string, t float64) string {
	pa, _ := strconv.ParseInt(a[1:], 16, 64)
	pb, _ := strconv.ParseInt(b[1:], 16, 64)
	ch := func(shift uint) int {
		x, y := float64((pa>>shift)&255), float64((pb>>shift)&255)
		return int(math.Round(x + (y-x)*t))
	}
	return fmt.Sprintf("#%02x%02x%02x", ch(16), ch(8), ch(0))
}

// WriteDots writes dots as circles inside a <g class="...">.
func WriteDots(b *strings.Builder, class string, dots []Dot, r float64) {
	if len(dots) == 0 {
		return
	}
	fmt.Fprintf(b, `<g class="%s">`, class)
	for _, d := range dots {
		fmt.Fprintf(b, `<circle cx="%s" cy="%s" r="%s"/>`, F(d.X), F(d.Y), F(r))
	}
	b.WriteString(`</g>`)
}

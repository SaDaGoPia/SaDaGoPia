package led

import "testing"

func TestTextSkipsUnknownRunesAndUpperCases(t *testing.T) {
	if n := len(Text("~", 0, 0, 1)); n != 0 {
		t.Fatalf("unknown rune drew %d dots", n)
	}
	if n := len(Text("i", 0, 0, 1)); n != len(Text("I", 0, 0, 1)) || n == 0 {
		t.Fatal("lower-case should render as upper-case")
	}
}

func TestTextAdvancesPerRuneNotPerByte(t *testing.T) {
	// "é" is two bytes and has no glyph; "A" must still sit in the 2nd cell.
	dots := Text("éA", 0, 0, 1)
	minX := dots[0].X
	for _, d := range dots {
		minX = min(minX, d.X)
	}
	if minX != 6 {
		t.Fatalf("second glyph starts at x=%v, want 6", minX)
	}
}

func TestTextWidth(t *testing.T) {
	if w := TextWidth("AB", 2); w != 20 {
		t.Fatalf("TextWidth = %v, want 20", w)
	}
	if TextWidth("", 2) != 0 {
		t.Fatal("empty text should have zero width")
	}
}

package styles

import "testing"

func TestColorsAreValidHex(t *testing.T) {
	vals := []string{
		ColorBg,
		ColorBg2,
		ColorBg3,
		ColorLine,
		ColorLine2,
		ColorDim,
		ColorMuted,
		ColorFg,
		ColorFgBright,
		ColorFgDim,
		ColorGreen,
		ColorGreenDim,
		ColorAmber,
		ColorAmberDim,
		ColorRed,
		ColorRedDim,
		ColorBlue,
		ColorBlueDim,
		ColorPurple,
		ColorCyan,
		ColorSel,
		ColorSelBdr,
	}
	for _, v := range vals {
		if !IsValidHex(v) {
			t.Fatalf("invalid hex: %q", v)
		}
	}
}

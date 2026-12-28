package vnc2video

import "testing"

func TestCalcBytesPerCPixel(t *testing.T) {
	for _, tt := range []struct {
		red, green, blue uint8
		want             int
	}{
		{16, 8, 0, 3},  // low three bytes
		{24, 16, 8, 3}, // high three bytes
		{24, 8, 0, 4},  // both outer bytes are significant
	} {
		pf := PixelFormat{
			BPP: 32, Depth: 24, TrueColor: 1,
			RedMax: 255, GreenMax: 255, BlueMax: 255,
			RedShift: tt.red, GreenShift: tt.green, BlueShift: tt.blue,
		}
		if got := CalcBytesPerCPixel(&pf); got != tt.want {
			t.Errorf("shifts (%d, %d, %d): got %d bytes, want %d", tt.red, tt.green, tt.blue, got, tt.want)
		}
	}
}

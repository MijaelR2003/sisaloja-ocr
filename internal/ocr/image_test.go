package ocr

import (
	"image"
	"image/color"
	"testing"
)

func jpegWithOrientation(v byte) []byte {
	tiff := []byte{'M', 'M', 0, 42, 0, 0, 0, 8, 0, 1, 0x01, 0x12, 0, 3, 0, 0, 0, 1, 0, v, 0, 0, 0, 0, 0, 0}
	seg := append([]byte("Exif\x00\x00"), tiff...)
	return append([]byte{0xFF, 0xD8, 0xFF, 0xE1, 0, byte(len(seg) + 2)}, seg...)
}

func TestExifOrientation(t *testing.T) {
	for _, v := range []byte{1, 3, 6, 8} {
		if got := exifOrientation(jpegWithOrientation(v)); got != int(v) {
			t.Fatalf("esperado %d, got %d", v, got)
		}
	}
	full := jpegWithOrientation(6)
	for n := range full { // archivos truncados: no debe entrar en pánico
		exifOrientation(full[:n])
	}
}

func TestApplyOrientation(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 2))
	red := color.RGBA{255, 0, 0, 255}
	src.Set(0, 0, red) // esquina superior izquierda
	for o, want := range map[int]image.Point{3: {2, 1}, 6: {1, 0}, 8: {0, 2}} {
		if got := applyOrientation(src, o).RGBAAt(want.X, want.Y); got != red {
			t.Fatalf("orientacion %d: el pixel no esta en %v", o, want)
		}
	}
}

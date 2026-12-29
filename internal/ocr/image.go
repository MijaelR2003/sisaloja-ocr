package ocr

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
)

// maxImagePixels admite fotos de cámaras de 50 MP. Un PNG de pocos KB puede declarar dimensiones
// enormes y agotar la memoria al decodificarse, por eso se comprueba antes.
const maxImagePixels = 51_000_000

var ErrImageTooLarge = errors.New("la imagen supera los 50 megapíxeles")

// ErrImageFormat evita entregar al motor OCR un archivo cuyo tamaño no se pudo comprobar.
var ErrImageFormat = errors.New("formato de imagen no admitido: usa JPG, PNG o WebP")

// CheckImageSize lee solo la cabecera, antes de decodificar.
func CheckImageSize(img []byte) error {
	if len(img) == 0 {
		return nil
	}
	w, h := webpSize(img)
	if w == 0 {
		cfg, _, err := image.DecodeConfig(bytes.NewReader(img))
		if err != nil {
			return ErrImageFormat
		}
		w, h = cfg.Width, cfg.Height
	}
	if int64(w)*int64(h) > maxImagePixels {
		return ErrImageTooLarge
	}
	return nil
}

// webpSize devuelve las dimensiones de un WebP (la biblioteca estándar no lo decodifica), o 0 si no lo es.
func webpSize(b []byte) (int, int) {
	if len(b) < 30 || string(b[:4]) != "RIFF" || string(b[8:12]) != "WEBP" {
		return 0, 0
	}
	switch string(b[12:16]) {
	case "VP8X":
		return 1 + int(b[24]) + int(b[25])<<8 + int(b[26])<<16, 1 + int(b[27]) + int(b[28])<<8 + int(b[29])<<16
	case "VP8L":
		v := binary.LittleEndian.Uint32(b[21:])
		return 1 + int(v&0x3FFF), 1 + int(v>>14&0x3FFF)
	case "VP8 ":
		return int(binary.LittleEndian.Uint16(b[26:]) & 0x3FFF), int(binary.LittleEndian.Uint16(b[28:]) & 0x3FFF)
	}
	return 0, 0
}

// exifOrientation devuelve la orientación EXIF (1-8) de un JPEG, o 1 si no la tiene.
// Los celulares guardan la foto sin girar y anotan aquí la rotación.
func exifOrientation(data []byte) int {
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return 1
	}
	for pos := 2; pos+4 <= len(data) && data[pos] == 0xFF; {
		marker := data[pos+1]
		size := int(binary.BigEndian.Uint16(data[pos+2:]))
		if marker == 0xDA || size < 2 || pos+2+size > len(data) {
			return 1
		}
		segment := data[pos+4 : pos+2+size]
		if marker == 0xE1 && bytes.HasPrefix(segment, []byte("Exif\x00\x00")) {
			return tiffOrientation(segment[6:])
		}
		pos += 2 + size
	}
	return 1
}

func tiffOrientation(tiff []byte) int {
	if len(tiff) < 8 {
		return 1
	}
	var order binary.ByteOrder
	switch string(tiff[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return 1
	}
	ifd := int64(order.Uint32(tiff[4:]))
	if ifd+2 > int64(len(tiff)) {
		return 1
	}
	count := int64(order.Uint16(tiff[ifd:]))
	for i := int64(0); i < count; i++ {
		entry := ifd + 2 + i*12
		if entry+12 > int64(len(tiff)) {
			return 1
		}
		if order.Uint16(tiff[entry:]) == 0x0112 {
			if v := int(order.Uint16(tiff[entry+8:])); v >= 1 && v <= 8 {
				return v
			}
			return 1
		}
	}
	return 1
}

// applyOrientation gira la imagen según EXIF. Las variantes en espejo (2, 4, 5, 7) no las produce una cámara normal.
func applyOrientation(src *image.RGBA, orientation int) *image.RGBA {
	if orientation != 3 && orientation != 6 && orientation != 8 {
		return src
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dw, dh := h, w
	if orientation == 3 {
		dw, dh = w, h
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var dx, dy int
			switch orientation {
			case 3:
				dx, dy = w-1-x, h-1-y
			case 6: // girar 90° en sentido horario
				dx, dy = h-1-y, x
			case 8: // girar 90° en sentido antihorario
				dx, dy = y, w-1-x
			}
			so, do := src.PixOffset(b.Min.X+x, b.Min.Y+y), dst.PixOffset(dx, dy)
			copy(dst.Pix[do:do+4], src.Pix[so:so+4])
		}
	}
	return dst
}

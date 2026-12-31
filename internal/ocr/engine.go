package ocr

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/MijaelR2003/sisaloja-ocr/internal/parser"
)

// findVisionBinary localiza el binario nativo vision-ocr (Apple Vision Neural Engine en macOS).
func findVisionBinary() string {
	candidates := []string{"./vision-ocr"}
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), "vision-ocr"))
	}
	if p, err := exec.LookPath("vision-ocr"); err == nil {
		candidates = append(candidates, p)
	}
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			return c
		}
	}
	return ""
}

// HasVisionOCR indica si el motor neuronal Apple Vision está disponible en el servidor.
func HasVisionOCR() bool {
	return findVisionBinary() != ""
}

// ExtractTextWithVisionOCR ejecuta el motor neuronal Apple Vision sobre bytes de imagen.
func ExtractTextWithVisionOCR(ctx context.Context, imgBytes []byte) (string, error) {
	if len(imgBytes) == 0 {
		return "", nil
	}
	bin := findVisionBinary()
	if bin == "" {
		return "", errors.New("vision-ocr no disponible")
	}
	tmpFile, err := os.CreateTemp("", "sisaloja-vision-*.jpg")
	if err != nil {
		return "", err
	}
	tmpPath := tmpFile.Name()
	defer os.Remove(tmpPath)

	if _, err := tmpFile.Write(imgBytes); err != nil {
		tmpFile.Close()
		return "", err
	}
	tmpFile.Close()

	out, err := runCommand(ctx, bin, tmpPath)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// HasTesseractCLI comprueba si el binario tesseract está disponible en el sistema operativo o contenedor.
func HasTesseractCLI() bool {
	_, err := exec.LookPath("tesseract")
	return err == nil
}

// TesseractOCRResult contiene los textos separados por pasada y el texto combinado.
type TesseractOCRResult struct {
	PrimaryText  string
	MRZText      string
	SparseText   string
	RescueText   string
	CombinedText string
}

// reDocumentWords reconoce que el texto salió derecho: basta una palabra habitual de un documento o la MRZ.
var reDocumentWords = regexp.MustCompile(`(?i)BOLIVIA|IDENTI|C[EÉ]DULA|APELLIDO|NOMBRE|NACIMIENTO|NACIDO|SERVICIO|DOMICILIO|PROFESI|OCUPACI|EMISI|PASAPORTE|PASSPORT|SURNAME|REP[UÚ]BLICA|<<<`)

// ExtractPassesWithTesseractCLI ejecuta pasadas complementarias (bloque uniforme, MRZ 2x, texto disperso con tinta min(R,G,B)
// y rescate de zonas de CI) devolviendo cada pasada por separado para evitar contaminar nombres con ruido disperso.
func ExtractPassesWithTesseractCLI(ctx context.Context, imgBytes []byte, lang string) (TesseractOCRResult, error) {
	var out TesseractOCRResult
	if len(imgBytes) == 0 {
		return out, nil
	}
	bin, err := exec.LookPath("tesseract")
	if err != nil {
		return out, errors.New("tesseract CLI no disponible en este host")
	}
	if lang == "" {
		lang = "spa"
	}

	decoded, _, decErr := image.Decode(bytes.NewReader(imgBytes))
	if decErr != nil {
		// Formato no decodificado por stdlib (ej. WebP): intentar pasar bytes crudos directo a Leptonica/Tesseract
		tmpRaw, errTmp := os.CreateTemp("", "sisaloja-raw-*")
		if errTmp != nil {
			return out, errTmp
		}
		rawPath := tmpRaw.Name()
		defer os.Remove(rawPath)
		if _, errW := tmpRaw.Write(imgBytes); errW != nil {
			tmpRaw.Close()
			return out, errW
		}
		tmpRaw.Close()
		p1, err1 := runTesseractArgs(ctx, bin, rawPath, lang, "--oem", "1", "--psm", "6", "--dpi", "300", "-c", "preserve_interword_spaces=1")
		p3, _ := runTesseractArgs(ctx, bin, rawPath, lang, "--oem", "1", "--psm", "11", "--dpi", "300", "-c", "preserve_interword_spaces=1")
		out.PrimaryText = strings.TrimSpace(p1)
		out.SparseText = strings.TrimSpace(p3)
		out.CombinedText = joinNonEmptyLines(out.PrimaryText, out.SparseText)
		if out.CombinedText == "" && err1 != nil {
			return out, err1
		}
		return out, nil
	}

	// 1. Escalar preservando color RGB a rango óptimo [1600..2200] px para nitidez de "N°" sin exceder timeouts
	b := decoded.Bounds()
	w, h := b.Dx(), b.Dy()
	maxSide := w
	if h > maxSide {
		maxSide = h
	}
	targetImg := toRGBA(decoded)
	if maxSide > 0 && maxSide < 1600 {
		scale := 1600.0 / float64(maxSide)
		if scale > 2.5 {
			scale = 2.5
		}
		targetImg = resizeBilinearRGBA(targetImg, int(math.Round(float64(w)*scale)), int(math.Round(float64(h)*scale)))
	} else if maxSide > 2200 {
		scale := 2000.0 / float64(maxSide)
		targetImg = resizeBilinearRGBA(targetImg, int(math.Round(float64(w)*scale)), int(math.Round(float64(h)*scale)))
	}

	targetImg = applyOrientation(targetImg, exifOrientation(imgBytes))

	normGray := NormalizeImageLocalIllumination(targetImg, false, false)
	normPath, err := writeTempPNG(normGray, "sisaloja-norm-*.png")
	if err != nil {
		return out, err
	}
	defer os.Remove(normPath)

	// Pasada 1: Bloque uniforme (--psm 6) preservando columnas con espacios (ideal para NOMBRES/APELLIDOS/FECHAS)
	pass1, err1 := runTesseractArgs(ctx, bin, normPath, lang, "--oem", "1", "--psm", "6", "--dpi", "300", "-c", "preserve_interword_spaces=1")
	out.PrimaryText = strings.TrimSpace(pass1)

	// Foto tomada de costado o al revés y sin nota EXIF: Tesseract no gira la imagen, se prueba cada posición
	if err1 == nil && !reDocumentWords.MatchString(pass1) {
		turns := []int{3, 6, 8}
		if targetImg.Bounds().Dy() > targetImg.Bounds().Dx() {
			turns = []int{6, 8, 3}
		}
		for _, turn := range turns {
			rotated := applyOrientation(targetImg, turn)
			path, errT := writeTempPNG(NormalizeImageLocalIllumination(rotated, false, false), "sisaloja-turn-*.png")
			if errT != nil {
				break
			}
			text, errT := runTesseractArgs(ctx, bin, path, lang, "--oem", "1", "--psm", "6", "--dpi", "300", "-c", "preserve_interword_spaces=1")
			os.Remove(path)
			if errT != nil {
				break
			}
			if reDocumentWords.MatchString(text) {
				targetImg, out.PrimaryText = rotated, strings.TrimSpace(text)
				break
			}
		}
	}

	// Pasada 2: Franja inferior adaptativa + 2x upscale dedicada para MRZ TD1 (IDBOL<<<)
	tb := targetImg.Bounds()
	tw, th := tb.Dx(), tb.Dy()
	mrzY0 := int(float64(th) * 0.52)
	mrzY1 := th
	if float64(th) > float64(tw)*1.1 {
		// Foto vertical de celular: la tarjeta suele estar centrada entre 20% y 84%
		mrzY0 = int(float64(th) * 0.42)
		mrzY1 = int(float64(th) * 0.85)
	}
	if mrzY1-mrzY0 >= 40 && tw >= 100 && !isCompleteBolivianFront(out.PrimaryText) {
		crop := cropImageRGBA(targetImg, 0, mrzY0, tw, mrzY1)
		cw, ch := crop.Bounds().Dx(), crop.Bounds().Dy()
		upW, upH := cw*2, ch*2
		if upW > 2200 {
			ratio := 2200.0 / float64(upW)
			upW = 2200
			upH = int(math.Round(float64(upH) * ratio))
		}
		upCrop := resizeBilinearRGBA(crop, upW, upH)
		mrzBin := NormalizeImageLocalIllumination(upCrop, true, false)
		if mrzPath, errM := writeTempPNG(mrzBin, "sisaloja-mrz-*.png"); errM == nil {
			defer os.Remove(mrzPath)
			mrzOut, _ := runTesseractArgs(ctx, bin, mrzPath, "eng", "--oem", "1", "--psm", "6", "--dpi", "300", "-c", "tessedit_char_whitelist=ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789<")
			if strings.TrimSpace(mrzOut) == "" {
				mrzOut, _ = runTesseractArgs(ctx, bin, mrzPath, lang, "--oem", "1", "--psm", "6", "--dpi", "300", "-c", "tessedit_char_whitelist=ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789<")
			}
			out.MRZText = filterLikelyMRZLines(mrzOut)
		}
	}

	// Pasada 3 (tinta roja/azul/negra + --psm 11 texto disperso):
	// En carnets SEGIP el N° de CI suele ir en tinta roja o aislado en una esquina/debajo de la foto,
	// por lo que --psm 6 lo omite incluso cuando leyó bien NOMBRES/APELLIDOS.
	parsed12 := parser.ParseDocumentText(joinNonEmptyLines(out.PrimaryText, out.MRZText))
	if !(parsed12.DetectedMRZ && parsed12.Fields.DocumentNumber != "" && parsed12.Fields.FullName != "") {
		inkNorm := NormalizeImageLocalIllumination(targetImg, false, true)
		if inkPath, errInk := writeTempPNG(inkNorm, "sisaloja-ink-*.png"); errInk == nil {
			defer os.Remove(inkPath)
			if pass3, err3 := runTesseractArgs(ctx, bin, inkPath, lang, "--oem", "1", "--psm", "11", "--dpi", "300", "-c", "preserve_interword_spaces=1"); err3 == nil {
				out.SparseText = strings.TrimSpace(pass3)
			}
		}
	}

	// Pasada 4 (rescate de CI): si tras Pasadas 1+2+3 aún NO tenemos DocumentNumber,
	// aplicar binarización adaptativa en canal de tinta min(R,G,B) y recortes 2x en las zonas típicas de N° de CI.
	parsed123 := parser.ParseDocumentText(joinNonEmptyLines(out.PrimaryText, out.MRZText, out.SparseText))
	if parsed123.Fields.DocumentNumber == "" {
		var rescueParts []string
		inkBin := NormalizeImageLocalIllumination(targetImg, true, true)
		if binPath, errBin := writeTempPNG(inkBin, "sisaloja-inkbin-*.png"); errBin == nil {
			defer os.Remove(binPath)
			if rFull, errR := runTesseractArgs(ctx, bin, binPath, lang, "--oem", "1", "--psm", "11", "--dpi", "300", "-c", "preserve_interword_spaces=1"); errR == nil && strings.TrimSpace(rFull) != "" {
				rescueParts = append(rescueParts, strings.TrimSpace(rFull))
			}
		}
		if tw >= th && tw >= 200 && th >= 140 {
			// Zona 1: franja superior derecha / cabecera (SEGIP Clásica y Nueva)
			// Zona 2: cuadrante inferior izquierdo debajo de la foto (SEGIP Bicentenario/Nueva)
			rois := [][4]float64{
				{0.18, 0.0, 1.0, 0.48},
				{0.0, 0.40, 0.56, 0.96},
			}
			for _, roi := range rois {
				x0 := int(float64(tw) * roi[0])
				y0 := int(float64(th) * roi[1])
				x1 := int(float64(tw) * roi[2])
				y1 := int(float64(th) * roi[3])
				crop := cropImageRGBA(targetImg, x0, y0, x1, y1)
				cw, ch := crop.Bounds().Dx(), crop.Bounds().Dy()
				if cw < 60 || ch < 40 {
					continue
				}
				upCrop := resizeBilinearRGBA(crop, cw*2, ch*2)
				roiInk := NormalizeImageLocalIllumination(upCrop, false, true)
				if roiPath, errRoi := writeTempPNG(roiInk, "sisaloja-roi-*.png"); errRoi == nil {
					if rTxt, errRT := runTesseractArgs(ctx, bin, roiPath, lang, "--oem", "1", "--psm", "11", "--dpi", "300", "-c", "preserve_interword_spaces=1"); errRT == nil && strings.TrimSpace(rTxt) != "" {
						rescueParts = append(rescueParts, strings.TrimSpace(rTxt))
					}
					os.Remove(roiPath)
				}
			}
		}
		out.RescueText = joinNonEmptyLines(rescueParts...)
	}

	out.CombinedText = joinNonEmptyLines(out.PrimaryText, out.MRZText, out.SparseText, out.RescueText)
	if out.CombinedText == "" && err1 != nil {
		return out, err1
	}
	return out, nil
}

// isCompleteBolivianFront indica que ya se leyó entero el frente de un carnet boliviano. Ahí no hay zona MRZ
// (está en el reverso), así que buscarla solo hace esperar más a la persona.
func isCompleteBolivianFront(text string) bool {
	if strings.Contains(text, "<") {
		return false
	}
	p := parser.ParseDocumentText(text)
	return p.IsBolivia && p.Fields.DocumentType == "CI" && p.Fields.DocumentNumber != "" && p.Fields.FullName != "" && p.Fields.BirthDate != ""
}

func joinNonEmptyLines(parts ...string) string {
	var clean []string
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			clean = append(clean, t)
		}
	}
	return strings.TrimSpace(strings.Join(clean, "\n"))
}

func runTesseractArgs(ctx context.Context, bin, imgPath, lang string, extraArgs ...string) (string, error) {
	args := []string{imgPath, "stdout"}
	if lang != "" {
		args = append(args, "-l", lang)
	}
	args = append(args, extraArgs...)

	out, err := runCommand(ctx, bin, args...)
	if err != nil && lang != "" && ctx.Err() == nil && !errors.Is(err, context.DeadlineExceeded) {
		// Reintentar con idioma por defecto si el paquete de idioma especificado no está instalado
		out, err = runCommand(ctx, bin, append([]string{imgPath, "stdout"}, extraArgs...)...)
	}
	if err != nil {
		return "", fmt.Errorf("error ejecutando tesseract: %w", err)
	}
	return out, nil
}

// commandTimeout limita cada proceso de OCR, para que una imagen problemática no lo deje colgado.
const commandTimeout = 25 * time.Second

func runCommand(ctx context.Context, bin string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.WaitDelay = 2 * time.Second
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", err
	}
	return out.String(), nil
}

func filterLikelyMRZLines(raw string) string {
	var out []string
	for _, line := range strings.Split(strings.ReplaceAll(raw, "\r", "\n"), "\n") {
		clean := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(line), " ", ""))
		if len(clean) < 16 {
			continue
		}
		if strings.Contains(clean, "<<") ||
			strings.Contains(clean, "IDBOL") ||
			strings.Contains(clean, "1DBOL") ||
			strings.Contains(clean, "IDB0L") ||
			strings.Contains(clean, "BOL<<") ||
			strings.HasPrefix(clean, "P<") ||
			strings.HasPrefix(clean, "I<") {
			out = append(out, clean)
		}
	}
	return strings.Join(out, "\n")
}

func writeTempPNG(img image.Image, pattern string) (string, error) {
	tmpFile, err := os.CreateTemp("", pattern)
	if err != nil {
		return "", err
	}
	path := tmpFile.Name()
	if err := png.Encode(tmpFile, img); err != nil {
		tmpFile.Close()
		os.Remove(path)
		return "", err
	}
	tmpFile.Close()
	return path, nil
}

func toRGBA(src image.Image) *image.RGBA {
	if rgba, ok := src.(*image.RGBA); ok {
		return rgba
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, bl, a := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
			off := dst.PixOffset(x, y)
			dst.Pix[off] = uint8(r >> 8)
			dst.Pix[off+1] = uint8(g >> 8)
			dst.Pix[off+2] = uint8(bl >> 8)
			dst.Pix[off+3] = uint8(a >> 8)
		}
	}
	return dst
}

func cropImageRGBA(src *image.RGBA, x0, y0, x1, y1 int) *image.RGBA {
	b := src.Bounds()
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	if x1 > b.Dx() {
		x1 = b.Dx()
	}
	if y1 > b.Dy() {
		y1 = b.Dy()
	}
	w, h := x1-x0, y1-y0
	if w <= 0 || h <= 0 {
		return src
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		srcStart := src.PixOffset(b.Min.X+x0, b.Min.Y+y0+y)
		dstStart := dst.PixOffset(0, y)
		copy(dst.Pix[dstStart:dstStart+w*4], src.Pix[srcStart:srcStart+w*4])
	}
	return dst
}

func resizeBilinearRGBA(src *image.RGBA, dstW, dstH int) *image.RGBA {
	if dstW < 1 {
		dstW = 1
	}
	if dstH < 1 {
		dstH = 1
	}
	b := src.Bounds()
	srcW, srcH := b.Dx(), b.Dy()
	if srcW == dstW && srcH == dstH {
		return src
	}

	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
	xRatio := float64(srcW) / float64(dstW)
	yRatio := float64(srcH) / float64(dstH)
	for y := 0; y < dstH; y++ {
		sy := (float64(y)+0.5)*yRatio - 0.5
		if sy < 0 {
			sy = 0
		}
		y0 := int(sy)
		y1 := y0 + 1
		if y1 >= srcH {
			y1 = srcH - 1
		}
		wy := sy - float64(y0)
		for x := 0; x < dstW; x++ {
			sx := (float64(x)+0.5)*xRatio - 0.5
			if sx < 0 {
				sx = 0
			}
			x0 := int(sx)
			x1 := x0 + 1
			if x1 >= srcW {
				x1 = srcW - 1
			}
			wx := sx - float64(x0)

			o00 := src.PixOffset(b.Min.X+x0, b.Min.Y+y0)
			o10 := src.PixOffset(b.Min.X+x1, b.Min.Y+y0)
			o01 := src.PixOffset(b.Min.X+x0, b.Min.Y+y1)
			o11 := src.PixOffset(b.Min.X+x1, b.Min.Y+y1)
			dstOff := dst.PixOffset(x, y)

			w00 := (1 - wx) * (1 - wy)
			w10 := wx * (1 - wy)
			w01 := (1 - wx) * wy
			w11 := wx * wy
			for c := 0; c < 3; c++ {
				v := float64(src.Pix[o00+c])*w00 +
					float64(src.Pix[o10+c])*w10 +
					float64(src.Pix[o01+c])*w01 +
					float64(src.Pix[o11+c])*w11
				if v < 0 {
					v = 0
				} else if v > 255 {
					v = 255
				}
				dst.Pix[dstOff+c] = uint8(math.Round(v))
			}
			dst.Pix[dstOff+3] = 255
		}
	}
	return dst
}

// NormalizeImageLocalIllumination aplana sombras, reflejos y fondos de color (bandera/wiphala/guilloché)
// usando imagen integral local. En inkMode=true usa min(R,G,B) para preservar al 100% tinta ROJA, azul y negra.
func NormalizeImageLocalIllumination(src image.Image, adaptiveBinary bool, inkMode bool) *image.Gray {
	rgba := toRGBA(src)
	b := rgba.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return image.NewGray(image.Rect(0, 0, 1, 1))
	}

	luma := make([]float64, w*h)
	sat := make([]float64, (w+1)*(h+1))
	for y := 0; y < h; y++ {
		rowSum := 0.0
		for x := 0; x < w; x++ {
			off := rgba.PixOffset(b.Min.X+x, b.Min.Y+y)
			r := float64(rgba.Pix[off])
			g := float64(rgba.Pix[off+1])
			bl := float64(rgba.Pix[off+2])
			var v float64
			if inkMode {
				// min(R,G,B) mantiene la tinta roja (R alto, G/B bajos) igual de oscura que la tinta negra
				v = r
				if g < v {
					v = g
				}
				if bl < v {
					v = bl
				}
			} else {
				v = 0.299*r + 0.587*g + 0.114*bl
			}
			luma[y*w+x] = v
			rowSum += v
			sat[(y+1)*(w+1)+(x+1)] = sat[y*(w+1)+(x+1)] + rowSum
		}
	}

	minDim := w
	if h < minDim {
		minDim = h
	}
	radius := int(math.Round(float64(minDim) * 0.038))
	if radius < 14 {
		radius = 14
	}
	if radius > 60 {
		radius = 60
	}

	lowCut := 48.0
	if inkMode {
		lowCut = 60.0
	}
	highCut := 196.0

	out := image.NewGray(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		y0 := y - radius
		if y0 < 0 {
			y0 = 0
		}
		y1 := y + radius + 1
		if y1 > h {
			y1 = h
		}
		for x := 0; x < w; x++ {
			x0 := x - radius
			if x0 < 0 {
				x0 = 0
			}
			x1 := x + radius + 1
			if x1 > w {
				x1 = w
			}

			area := float64((x1 - x0) * (y1 - y0))
			sum := sat[y1*(w+1)+x1] - sat[y0*(w+1)+x1] - sat[y1*(w+1)+x0] + sat[y0*(w+1)+x0]
			localMean := sum / area
			val := luma[y*w+x]

			var px uint8
			if adaptiveBinary {
				if val < localMean*0.86 && (localMean-val) > 10 {
					px = 0
				} else {
					px = 255
				}
			} else {
				effMean := localMean
				if effMean < 45 {
					effMean = 45
				}
				flat := (val / effMean) * 210.0
				norm := ((flat - lowCut) / (highCut - lowCut)) * 255.0
				if norm < 0 {
					norm = 0
				} else if norm > 255 {
					norm = 255
				}
				px = uint8(math.Round(norm))
			}
			out.Pix[out.PixOffset(x, y)] = px
		}
	}
	return out
}

// DecodeBase64Image extrae los bytes de una cadena Base64 o DataURL (data:image/jpeg;base64,...).
func DecodeBase64Image(dataURL string) ([]byte, error) {
	clean := strings.TrimSpace(dataURL)
	if clean == "" {
		return nil, nil
	}
	if idx := strings.Index(clean, ","); idx != -1 && strings.HasPrefix(clean[:idx], "data:") {
		clean = clean[idx+1:]
	}
	return base64.StdEncoding.DecodeString(clean)
}

// GeminiModel devuelve el modelo configurado en GEMINI_MODEL o el predeterminado.
func GeminiModel() string {
	if m := strings.TrimSpace(os.Getenv("GEMINI_MODEL")); m != "" {
		return m
	}
	return "gemini-2.5-flash"
}

// ExtractWithGeminiVision consulta Gemini si GEMINI_API_KEY está configurada en el entorno.
func ExtractWithGeminiVision(ctx context.Context, apiKey string, frontImg, backImg []byte) (*parser.DocumentFields, error) {
	if strings.TrimSpace(apiKey) == "" || (len(frontImg) == 0 && len(backImg) == 0) {
		return nil, errors.New("gemini vision no configurado")
	}

	var parts []map[string]interface{}
	parts = append(parts, map[string]interface{}{
		"text": `Extrae los datos de este documento de identidad (Cédula de Bolivia, DNI o Pasaporte) y responde ÚNICAMENTE con un objeto JSON válido con las claves exactas: document_type ("CI"|"DNI"|"PASAPORTE"), document_number, full_name, first_name, last_name, nationality, gender ("M"|"F"), birth_date ("YYYY-MM-DD"), occupation, origin_city.`,
	})
	for _, img := range [][]byte{frontImg, backImg} {
		if len(img) > 0 {
			parts = append(parts, map[string]interface{}{
				"inline_data": map[string]interface{}{
					"mime_type": http.DetectContentType(img),
					"data":      base64.StdEncoding.EncodeToString(img),
				},
			})
		}
	}

	payload := map[string]interface{}{
		"contents": []map[string]interface{}{
			{"parts": parts},
		},
		"generationConfig": map[string]interface{}{
			"responseMimeType": "application/json",
		},
	}
	bodyBytes, _ := json.Marshal(payload)

	endpoint := "https://generativelanguage.googleapis.com/v1beta/models/" + url.PathEscape(GeminiModel()) + ":generateContent"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", strings.TrimSpace(apiKey)) // en cabecera: una URL acaba en logs y errores
	client := &http.Client{Timeout: 12 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("gemini api status %d", resp.StatusCode)
	}

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	var gemResp struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(respBytes, &gemResp); err != nil || len(gemResp.Candidates) == 0 || len(gemResp.Candidates[0].Content.Parts) == 0 {
		return nil, errors.New("respuesta inválida de gemini")
	}

	var fields parser.DocumentFields
	if err := json.Unmarshal([]byte(gemResp.Candidates[0].Content.Parts[0].Text), &fields); err != nil {
		return nil, err
	}
	return &fields, nil
}

package handler

import (
	"context"
	"errors"
	"io"
	"log"
	"mime/multipart"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/MijaelR2003/sisaloja-ocr/internal/ocr"
	"github.com/MijaelR2003/sisaloja-ocr/internal/parser"
	"github.com/gofiber/fiber/v2"
)

type OCRHandler struct {
	TesseractLang string
	GeminiAPIKey  string
	slots         chan struct{} // limita los escaneos simultáneos: cada uno usa cientos de MB
}

const (
	scanTimeout = 60 * time.Second // total por petición, con todas las pasadas de ambas caras
	slotTimeout = 20 * time.Second // espera máxima en cola antes de responder 503
)

func maxConcurrentScans() int {
	if n, err := strconv.Atoi(os.Getenv("OCR_MAX_CONCURRENT")); err == nil && n > 0 {
		return n
	}
	return 2
}

func apiError(c *fiber.Ctx, status int, code, message string) error {
	return c.Status(status).JSON(fiber.Map{"error": fiber.Map{"code": code, "message": message}})
}

func NewOCRHandler() *OCRHandler {
	lang := os.Getenv("TESSERACT_LANG")
	if lang == "" {
		lang = "spa"
	}
	return &OCRHandler{
		TesseractLang: lang,
		GeminiAPIKey:  strings.TrimSpace(os.Getenv("GEMINI_API_KEY")),
		slots:         make(chan struct{}, maxConcurrentScans()),
	}
}

type scanRequestJSON struct {
	FrontText   string `json:"front_text"`
	BackText    string `json:"back_text"`
	FrontBase64 string `json:"front_image_base64"`
	BackBase64  string `json:"back_image_base64"`
}

// Health: GET /health
func (h *OCRHandler) Health(c *fiber.Ctx) error {
	port := 8090
	if p, err := strconv.Atoi(os.Getenv("PORT")); err == nil {
		port = p
	}
	return c.JSON(fiber.Map{
		"status":  "ok",
		"service": "sisaloja-ocr",
		"port":    port,
		"engines": fiber.Map{
			"mrz_icao9303":        true,
			"segip_bolivia":       true,
			"apple_vision_neural": ocr.HasVisionOCR(),
			"tesseract_cli":       ocr.HasTesseractCLI(),
			"gemini_vision":       h.GeminiAPIKey != "",
		},
	})
}

// ParseText: POST /api/v1/ocr/parse-text
func (h *OCRHandler) ParseText(c *fiber.Ctx) error {
	var req scanRequestJSON
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": fiber.Map{
				"code":    "VALIDATION_ERROR",
				"message": "Formato JSON inválido",
			},
		})
	}
	if strings.TrimSpace(req.FrontText) == "" && strings.TrimSpace(req.BackText) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": fiber.Map{
				"code":    "VALIDATION_ERROR",
				"message": "Debe enviar front_text o back_text para analizar",
			},
		})
	}

	if len(req.FrontText) > parser.MaxTextBytes || len(req.BackText) > parser.MaxTextBytes {
		return apiError(c, fiber.StatusRequestEntityTooLarge, "TEXT_TOO_LARGE", "El texto es demasiado largo para un documento")
	}
	if !h.takeSlot() {
		return apiError(c, fiber.StatusServiceUnavailable, "OCR_BUSY", busyMessage)
	}
	defer h.freeSlot()
	res := parser.ParseAndMergeSides(req.FrontText, req.BackText)
	return c.Status(fiber.StatusOK).JSON(res)
}

// ScanDocument: POST /api/v1/ocr/scan
// Soporta tanto JSON (front_text/back_text/front_image_base64/back_image_base64)
// como multipart/form-data (front_image, back_image, front_text, back_text).
func (h *OCRHandler) ScanDocument(c *fiber.Ctx) error {
	in, err := readScanInput(c)
	if err != nil {
		return apiError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", err.Error())
	}
	hasImages := len(in.front) > 0 || len(in.back) > 0
	hasText := strings.TrimSpace(in.frontText) != "" || strings.TrimSpace(in.backText) != ""
	if !hasImages && !hasText {
		return apiError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "Debe enviar al menos una imagen o un texto del documento")
	}
	if len(in.frontText) > parser.MaxTextBytes || len(in.backText) > parser.MaxTextBytes {
		return apiError(c, fiber.StatusRequestEntityTooLarge, "TEXT_TOO_LARGE", "El texto es demasiado largo para un documento")
	}
	for _, img := range [][]byte{in.front, in.back} {
		if err := ocr.CheckImageSize(img); errors.Is(err, ocr.ErrImageFormat) {
			return apiError(c, fiber.StatusUnsupportedMediaType, "UNSUPPORTED_IMAGE", err.Error())
		} else if err != nil {
			return apiError(c, fiber.StatusRequestEntityTooLarge, "IMAGE_TOO_LARGE", err.Error())
		}
	}
	if !h.takeSlot() {
		return apiError(c, fiber.StatusServiceUnavailable, "OCR_BUSY", busyMessage)
	}
	defer h.freeSlot()
	if !hasImages {
		res := parser.ParseAndMergeSides(in.frontText, in.backText)
		res.RawText = joinText(in.frontText, in.backText)
		return c.JSON(res)
	}
	ctx, cancel := context.WithTimeout(context.Background(), scanTimeout)
	defer cancel()

	// 1. Leer las imágenes en el servidor, sin mezclar su texto con el que envió el navegador
	front, frontErr := h.scanSide(ctx, in.front)
	back, backErr := h.scanSide(ctx, in.back)
	for side, sideErr := range map[string]error{"frente": frontErr, "reverso": backErr} {
		if sideErr != nil {
			log.Printf("[sisaloja-ocr] no se pudo leer el %s: %v", side, sideErr)
		}
	}

	var res parser.ParseResult
	switch {
	case front != nil && back != nil:
		res = parser.MergeSideResults(front.result, back.result, joinText(front.text, back.text))
		res.Engine, res.RawText = front.engine, joinText(front.text, back.text)
	case front != nil:
		res = front.result
		res.Engine, res.RawText = front.engine, front.text
	case back != nil:
		res = back.result
		res.Engine, res.RawText = back.engine, back.text
	}

	// 2. Complementar con el texto del cliente (ej. Tesseract.js en el navegador)
	if hasText {
		clientRes := parser.ParseAndMergeSides(in.frontText, in.backText)
		if front == nil && back == nil {
			res = clientRes
			res.RawText = joinText(in.frontText, in.backText)
		} else {
			engine, raw := res.Engine, res.RawText
			res = parser.MergeSideResults(res, clientRes, joinText(raw, in.frontText, in.backText))
			res.Engine, res.RawText = engine, raw
		}
	}
	noResult := front == nil && back == nil && !hasText

	// 3. Gemini, si está configurado, solo cuando falta un dato esencial: implica enviar el documento a un tercero
	if h.GeminiAPIKey != "" && (res.Fields.DocumentNumber == "" || res.Fields.FullName == "" || res.Fields.BirthDate == "") {
		gemFields, gemErr := ocr.ExtractWithGeminiVision(ctx, h.GeminiAPIKey, in.front, in.back)
		if gemErr != nil {
			log.Printf("[sisaloja-ocr] Gemini no respondió correctamente: %v", gemErr)
		} else {
			if noResult {
				res = parser.ParseResult{Service: "sisaloja-ocr", Fields: parser.DocumentFields{DocumentType: "CI"}}
			}
			var filled int
			if res.Fields, filled = parser.FillMissingFields(res.Fields, *gemFields); filled > 0 {
				res.Confidence = parser.ConfidenceAI
				res.Engine = strings.TrimPrefix(res.Engine+"+gemini-vision", "+")
				noResult = false
			}
		}
	}

	if noResult {
		if !ocr.HasVisionOCR() && !ocr.HasTesseractCLI() {
			return apiError(c, fiber.StatusServiceUnavailable, "OCR_ENGINE_UNAVAILABLE", "El servidor no tiene un motor de OCR instalado")
		}
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return apiError(c, fiber.StatusGatewayTimeout, "OCR_TIMEOUT", "El escaneo tardó demasiado")
		}
		return apiError(c, fiber.StatusUnprocessableEntity, "UNREADABLE_IMAGE", "No se pudo leer texto en la imagen")
	}
	return c.JSON(res)
}

const busyMessage = "Hay demasiados escaneos en curso, intente de nuevo"

func (h *OCRHandler) takeSlot() bool {
	select {
	case h.slots <- struct{}{}:
		return true
	case <-time.After(slotTimeout):
		return false
	}
}

func (h *OCRHandler) freeSlot() { <-h.slots }

type scanInput struct {
	frontText, backText string
	front, back         []byte
}

func readScanInput(c *fiber.Ctx) (scanInput, error) {
	var in scanInput
	if strings.HasPrefix(strings.ToLower(c.Get("Content-Type")), "multipart/form-data") {
		form, err := c.MultipartForm()
		if err != nil {
			return in, errors.New("Formulario inválido")
		}
		in.frontText, in.backText = c.FormValue("front_text"), c.FormValue("back_text")
		if in.front, err = readFormImage(form, "front_image"); err != nil {
			return in, err
		}
		in.back, err = readFormImage(form, "back_image")
		return in, err
	}

	var req scanRequestJSON
	if err := c.BodyParser(&req); err != nil {
		return in, errors.New("Cuerpo de petición inválido")
	}
	in.frontText, in.backText = req.FrontText, req.BackText
	var err error
	if in.front, err = ocr.DecodeBase64Image(req.FrontBase64); err != nil {
		return in, errors.New("front_image_base64 no es Base64 válido")
	}
	if in.back, err = ocr.DecodeBase64Image(req.BackBase64); err != nil {
		return in, errors.New("back_image_base64 no es Base64 válido")
	}
	return in, nil
}

func readFormImage(form *multipart.Form, field string) ([]byte, error) {
	files := form.File[field]
	if len(files) == 0 {
		return nil, nil
	}
	f, err := files[0].Open()
	if err != nil {
		return nil, errors.New("No se pudo leer " + field)
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, errors.New("No se pudo leer " + field)
	}
	return data, nil
}

type sideScan struct {
	text, engine string
	result       parser.ParseResult
}

// scanSide lee una cara con Apple Vision y, si no está o falla, con Tesseract.
// Devuelve nil si no hay imagen o si ningún motor obtuvo texto.
func (h *OCRHandler) scanSide(ctx context.Context, img []byte) (*sideScan, error) {
	if len(img) == 0 {
		return nil, nil
	}
	var visionErr error
	if ocr.HasVisionOCR() {
		var txt string
		if txt, visionErr = ocr.ExtractTextWithVisionOCR(ctx, img); visionErr == nil && txt != "" {
			return &sideScan{txt, "apple-vision-neural+segip-bolivia", parser.ParseDocumentText(txt)}, nil
		}
	}
	if !ocr.HasTesseractCLI() {
		return nil, visionErr
	}
	passes, err := ocr.ExtractPassesWithTesseractCLI(ctx, img, h.TesseractLang)
	if err != nil || strings.TrimSpace(passes.CombinedText) == "" {
		return nil, errors.Join(visionErr, err)
	}
	return &sideScan{passes.CombinedText, "tesseract-cli+segip-bolivia", parseTesseractPasses(passes)}, nil
}

func joinText(parts ...string) string {
	var kept []string
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			kept = append(kept, p)
		}
	}
	return strings.Join(kept, "\n")
}

// parseTesseractPasses analiza las pasadas por separado para no contaminar los nombres con ruido disperso.
func parseTesseractPasses(passes ocr.TesseractOCRResult) parser.ParseResult {
	primaryAndMRZ := strings.TrimSpace(passes.PrimaryText + "\n" + passes.MRZText)
	if primaryAndMRZ == "" {
		primaryAndMRZ = passes.CombinedText
	}
	resPrimary := parser.ParseDocumentText(primaryAndMRZ)
	if passes.SparseText == "" && passes.RescueText == "" {
		return resPrimary
	}
	resCombined := parser.ParseDocumentText(passes.CombinedText)
	if parser.ClearerHolder(resPrimary, resCombined) {
		c := resCombined.Fields
		resPrimary.Fields.FirstName, resPrimary.Fields.LastName, resPrimary.Fields.FullName = c.FirstName, c.LastName, c.FullName
	}
	// Conservar nombres limpios de Pasada 1 (salvo que Pasada 1 no haya encontrado nombre o Pasada 2/3 tenga MRZ),
	// mientras priorizamos DocumentNumber mejorado de Combined (que incluye tinta roja/dispersa --psm 11 y rescate ROI).
	merged, guessed := parser.MergeResults(resPrimary, resCombined)
	if resCombined.Fields.DocumentNumber != "" && !resPrimary.DetectedMRZ {
		if merged.DocumentNumber == "" || resCombined.DetectedMRZ {
			merged.DocumentNumber = resCombined.Fields.DocumentNumber
		} else {
			// Combinar dando prioridad a resCombined cuando aportó etiqueta explícita/extensión desde --psm 11 o rescate
			resSparse := parser.ParseDocumentText(strings.TrimSpace(passes.SparseText + "\n" + passes.RescueText + "\n" + passes.MRZText))
			cand := resCombined.Fields.DocumentNumber
			if resSparse.Fields.DocumentNumber != "" {
				cand = parser.MergeFieldsWithMRZPriority(
					parser.DocumentFields{DocumentNumber: cand}, resCombined.DetectedMRZ,
					parser.DocumentFields{DocumentNumber: resSparse.Fields.DocumentNumber}, resSparse.DetectedMRZ,
				).DocumentNumber
			}
			merged.DocumentNumber = parser.MergeFieldsWithMRZPriority(
				parser.DocumentFields{DocumentNumber: cand}, resCombined.DetectedMRZ,
				parser.DocumentFields{DocumentNumber: resPrimary.Fields.DocumentNumber}, resPrimary.DetectedMRZ,
			).DocumentNumber
		}
	}
	out := resPrimary
	out.Fields, out.GenderGuessed = merged, guessed
	if resCombined.DetectedMRZ {
		out.DetectedMRZ = true
	}
	if resCombined.IsBolivia {
		out.IsBolivia = true
	}
	if out.BoliviaSubtype == "" || resCombined.DetectedMRZ {
		out.BoliviaSubtype = resCombined.BoliviaSubtype
	}
	if out.ExtractionMethod == "" {
		out.ExtractionMethod = resCombined.ExtractionMethod
	}
	out.MRZVerified = parser.MRZStillVerified(merged, resPrimary, resCombined)
	if out.DetectedMRZ || (out.IsBolivia && out.Fields.FullName != "" && out.Fields.DocumentNumber != "") {
		out.Confidence = parser.RateConfidence(out)
	}
	return out
}

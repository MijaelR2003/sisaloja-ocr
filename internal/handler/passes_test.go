package handler

import (
	"testing"

	"github.com/MijaelR2003/sisaloja-ocr/internal/ocr"
)

// Lecturas reales de Tesseract en el servidor con un carnet inventado y oscuro: la primera ensució el nombre.
func TestCarnetClasicoEligeLaLecturaLimpiaDelNombre(t *testing.T) {
	const head = "ESTADO PLURINACIONAL DE BOLIVIA\nCÉDULA DE IDENTIDAD\nNo. 4829104 LP\npertenecen a:\n"
	const born = "\nNacido el 15 de Marzo de 1985"
	dirty := head + "í        ATT, JUAN CARLOS FLORES CONDOR!           ;" + born
	clean := head + "JUAN CARLOS FLORES CONDORI" + born
	for _, p := range [][2]string{{dirty, clean}, {clean, dirty}} {
		r := parseTesseractPasses(ocr.TesseractOCRResult{PrimaryText: p[0], SparseText: p[1], CombinedText: p[0] + "\n" + p[1]})
		if r.Fields.FullName != "Juan Carlos Flores Condori" || r.Fields.Gender != "M" || r.Fields.DocumentNumber != "4829104 LP" {
			t.Fatalf("campos = %+v", r.Fields)
		}
	}
}

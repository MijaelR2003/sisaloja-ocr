package main

import (
	"testing"

	"github.com/MijaelR2003/sisaloja-ocr/internal/parser"
)

// Texto real de Tesseract en el servidor con un carnet inventado y oscuro: la primera pasada ensució el nombre.
func TestCarnetClasicoEligeLaLecturaLimpiaDelNombre(t *testing.T) {
	text := "ESTADO PLURINACIONAL DE BOLIVIA\nCÉDULA DE IDENTIDAD\nNo. 4829104 LP\npertenecen a:            L\n" +
		"í        ATT, JUAN CARLOS FLORES CONDOR!           ;\nNacido el 15 de Marzo de 1985\n" +
		"No. 4829104 LP\npertenecen a:\nJUAN CARLOS FLORES CONDORI\nNacido el 15 de Marzo de 1985"
	if got := parser.ParseDocumentText(text).Fields.FullName; got != "Juan Carlos Flores Condori" {
		t.Fatalf("nombre = %q", got)
	}
}

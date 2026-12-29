package main

import (
	"strings"
	"testing"

	"github.com/MijaelR2003/sisaloja-ocr/internal/ocr"
	"github.com/MijaelR2003/sisaloja-ocr/internal/parser"
)

const frenteBOL = "ESTADO PLURINACIONAL DE BOLIVIA\nCEDULA DE IDENTIDAD\nN° 8392011\n"

func TestNombresConParticulasYEtiquetas(t *testing.T) {
	for _, tc := range []struct{ text, first, last string }{
		{frenteBOL + "NOMBRES: ANA\nAPELLIDOS: DE LA CRUZ MAMANI", "Ana", "De La Cruz Mamani"},
		{frenteBOL + "NOMBRES: ANA\nAPELLIDOS: ROJAS DE LA CRUZ", "Ana", "Rojas De La Cruz"},
		{frenteBOL + "NOMBRES: ANA\nAPELLIDOS: DEL CARPIO ROJAS", "Ana", "Del Carpio Rojas"},
		{frenteBOL + "NOMBRES: MARIA DE LOS ANGELES\nAPELLIDOS: QUISPE VDA DE MAMANI", "Maria De Los Angeles", "Quispe Vda De Mamani"},
		{frenteBOL + "PERTENECEN A: MARIA DEL CARMEN MAMANI ROJAS", "Maria Del Carmen", "Mamani Rojas"},
		{frenteBOL + "PERTENECEN A: MARIA DE LA CRUZ ROJAS", "Maria", "De La Cruz Rojas"},
		{frenteBOL + "a      Pio    EL SERVICIO GENERAL\npertenecen a:     E\nJUAN CARLOS FLORES CONDORI", "Juan Carlos", "Flores Condori"},
		{frenteBOL + "E     NOMBRES       a\n     a          EN         MARIA ELENA                 o\nA    APELLIDOS    E\ne          Ke         QUISPE MAMANI            3", "Maria Elena", "Quispe Mamani"},
		{"REPUBLICA ARGENTINA\nApellido / Surname\nGOMEZ\nNombre / Name\nLUIS PEDRO", "Luis Pedro", "Gomez"},
		{"PASSPORT\nSurname\nSMITH\nGiven names\nJOHN", "John", "Smith"},
	} {
		f := parser.ParseDocumentText(tc.text).Fields
		if f.FirstName != tc.first || f.LastName != tc.last {
			t.Errorf("%q\n got %q / %q, quería %q / %q", tc.text, f.FirstName, f.LastName, tc.first, tc.last)
		}
	}
}

func TestNombresMRZ(t *testing.T) {
	for _, tc := range []struct{ line, full string }{
		{"P<USAMITCHELL<<RUSSELL<<<<<<<<<<<<<<<<<<<<<<", "Russell Mitchell"},
		{"P<USANG<<BRYN<<<<<<<<<<<<<<<<<<<<<<<<<<<<<<<", "Bryn Ng"},
		{"P<ARGGARCIA<DE<LA<TORRE<<LYNN<KRYS<<<<<<<<<<", "Lynn Krys Garcia De La Torre"},
		{"P<BOLROJAS<MAMANI<<MIJAELKKK<<<<<<<<<<<<<<<<", "Mijael Rojas Mamani"},
	} {
		if f := parser.ParseDocumentText(tc.line).Fields; f.FullName != tc.full {
			t.Errorf("%s: %q, quería %q", tc.line, f.FullName, tc.full)
		}
	}
	// Una letra de más en la MRZ se corrige con el nombre impreso, que además conserva la ñ
	res := parser.ParseAndMergeSides(frenteBOL+"NOMBRES: MARIA ELENA\nAPELLIDOS: NUÑEZ MAMANI", "NUNEZ<XMAMANI<<MARTIA<ELENA<<<<<<<")
	if res.Fields.FullName != "Maria Elena Nuñez Mamani" {
		t.Errorf("nombre: %q", res.Fields.FullName)
	}
}

func TestMRZVerificadaMandaSobreElFrente(t *testing.T) {
	back := "IDBOL1234567<<4<<<<<<<<<<<<<<<\n9001011F3001012PER<<<<<<<<<<<4\nMAMANI<ROJAS<<MILAGROS<<<<<<<<"
	if r := parser.ParseDocumentText(back); !r.MRZVerified {
		t.Fatalf("la MRZ de la prueba no es válida: %+v", r)
	}
	front := "ESTADO PLURINACIONAL DE BOLIVIA\nCEDULA DE IDENTIDAD\nN° 1234567\nNOMBRES: JUAN\nAPELLIDOS: MAMANI ROJAS\nFECHA DE NACIMIENTO 01/01/1980"
	r := parser.ParseAndMergeSides(front, back)
	if !r.MRZVerified || r.Fields.Gender != "F" || r.Fields.BirthDate != "1990-01-01" || r.Fields.Nationality != "Peruana" {
		t.Fatalf("%+v", r)
	}
	for _, n := range []string{"MILAGROS", "ABIGAIL", "YASMIN", "MARLEN", "LISBEL", "BETZABEL"} {
		if g := parser.InferGenderFromBoliviaFirstName(n); g == "M" {
			t.Errorf("%s se dedujo como hombre", n)
		}
	}
	if g := parser.InferGenderFromBoliviaFirstName("XOCHIL"); g != "" {
		t.Errorf("adivinó el sexo de un nombre desconocido: %s", g)
	}
}

func TestDocumentosDeOtrosPaises(t *testing.T) {
	r := parser.ParseDocumentText("IDENTITY CARD\nDate of birth 14 JAN 1990\nDate of issue 10 MAR 2018\nDate of expiry 10 MAR 2028")
	if r.Fields.BirthDate != "1990-01-14" {
		t.Errorf("nacimiento %q", r.Fields.BirthDate)
	}
	// Ejemplo público de la ICAO (Alemania)
	r = parser.ParseDocumentText("P<D<<MUSTERMANN<<ERIKA<<<<<<<<<<<<<<<<<<<<<<\nC01X00T478D<<6408125F2702283<<<<<<<<<<<<<<<4")
	if f := r.Fields; !r.MRZVerified || f.DocumentType != "PASAPORTE" || f.DocumentNumber != "C01X00T47" || f.Nationality != "Alemana" || f.BirthDate != "1964-08-12" || f.FullName != "Erika Mustermann" {
		t.Errorf("pasaporte alemán: %+v", r)
	}
	r = parser.ParseDocumentText("IDESPBAA1234563<12345678Z<<<<<\n9001015F3001012ESP<<<<<<<<<<<4\nPEREZ<<ANA<<<<<<<<<<<<<<<<<<<<")
	if r.Fields.DocumentNumber != "12345678Z" && r.Fields.DocumentNumber != "BAA123456" {
		t.Errorf("DNI español: %q", r.Fields.DocumentNumber)
	}
	r = parser.ParseDocumentText("IDCHLB12D45678" + "1<<<<<<<<<<<<<<<\n9001015F3001012CHL<<<<<<<<<<<4\nPEREZ<<ANA<<<<<<<<<<<<<<<<<<<<")
	if r.Fields.DocumentNumber != "B12D45678" {
		t.Errorf("número con letras: %q", r.Fields.DocumentNumber)
	}
	r = parser.ParseDocumentText("FACTURA 4455667\nSUPERMERCADO KETAL\nANA PAZ")
	if strings.Contains(r.Confidence, "Verificado") {
		t.Errorf("un recibo no puede salir verificado: %s", r.Confidence)
	}
}

func TestLimitesDeEntrada(t *testing.T) {
	webp := append([]byte("RIFF\x00\x00\x00\x00WEBPVP8X\x0a\x00\x00\x00\x00\x00\x00\x00"), 0xFE, 0x3F, 0, 0xFE, 0x3F, 0)
	if err := ocr.CheckImageSize(webp); err != ocr.ErrImageTooLarge {
		t.Errorf("WebP gigante: %v", err)
	}
	if err := ocr.CheckImageSize([]byte("no soy una imagen")); err != ocr.ErrImageFormat {
		t.Errorf("formato desconocido: %v", err)
	}
	parser.ParseDocumentText(strings.Repeat("JUAN\n", 100000)) // sin tope tardaría minutos
}

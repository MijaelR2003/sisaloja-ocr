package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/MijaelR2003/sisaloja-ocr/internal/parser"
)

const (
	mrzGoodLine1 = "IDBOL8392011<<6<<<<<<<<<<<<<<<"
	mrzGoodLine2 = "9205141M3011205BOL<<<<<<<<<<<"
	mrzName      = "TORREZ<SILVA<<ALEJANDRO<<<<<<<"
)

func TestMRZVerifiedRequiresCheckDigits(t *testing.T) {
	cases := []struct {
		name, text string
		verified   bool
		confidence string
	}{
		{"digitos correctos", mrzGoodLine1 + "\n" + mrzGoodLine2 + "\n" + mrzName, true, parser.ConfidenceMRZVerified},
		{"relleno leido como K", "IDBOL8392011KK6<<<<<<<<<<<<<<<\n" + mrzGoodLine2 + "\n" + mrzName, true, parser.ConfidenceMRZVerified},
		{"con extension visual", "N° 8392011 LP\n" + mrzGoodLine1 + "\n" + mrzGoodLine2 + "\n" + mrzName, true, parser.ConfidenceMRZVerified},
		{"numero alterado", "IDBOL8392017<<6<<<<<<<<<<<<<<<\n" + mrzGoodLine2 + "\n" + mrzName, false, parser.ConfidenceMRZUnverified},
		{"nacimiento alterado", mrzGoodLine1 + "\n9305141M3011205BOL<<<<<<<<<<<\n" + mrzName, false, parser.ConfidenceMRZUnverified},
		{"sin linea 2", mrzGoodLine1 + "\n" + mrzName, false, parser.ConfidenceMRZUnverified},
		{"texto cualquiera con <<", "HOLA<<MUNDO<<<<<<<<<<<<<<<", false, parser.ConfidencePartial},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := parser.ParseDocumentText(tc.text)
			if !res.DetectedMRZ {
				t.Fatalf("detected_mrz debe seguir siendo true: %+v", res)
			}
			if res.MRZVerified != tc.verified || res.Confidence != tc.confidence {
				t.Fatalf("esperado verified=%v %q, got %v %q (%+v)", tc.verified, tc.confidence, res.MRZVerified, res.Confidence, res.Fields)
			}
		})
	}
}

func TestMRZVerifiedForeignDocuments(t *testing.T) {
	dni := "I<PER12345678<8<<<<<<<<<<<<<<<\n9205141M3011205PER<<<<<<<<<<<\n" + mrzName
	if res := parser.ParseDocumentText(dni); !res.MRZVerified {
		t.Fatalf("DNI con digitos correctos debe verificarse: %+v", res)
	}
	dniBad := "I<PER12345679<8<<<<<<<<<<<<<<<\n9205141M3011205PER<<<<<<<<<<<\n" + mrzName
	if res := parser.ParseDocumentText(dniBad); res.MRZVerified {
		t.Fatalf("DNI con digito incorrecto no debe verificarse: %+v", res)
	}
}

func TestMRZVerifiedAcrossSides(t *testing.T) {
	back := mrzGoodLine1 + "\n" + mrzGoodLine2 + "\n" + mrzName
	if res := parser.ParseAndMergeSides("CEDULA DE IDENTIDAD BOLIVIA\nN° 8392011 LP", back); !res.MRZVerified || res.Confidence != parser.ConfidenceMRZVerified {
		t.Fatalf("frente + reverso verificado: %+v", res)
	}

	src := parser.ParseDocumentText(back)
	changed := src.Fields
	changed.DocumentNumber = "8392077 LP"
	if parser.MRZStillVerified(changed, src) {
		t.Fatal("si la fusion cambia el numero, deja de estar verificado")
	}
}

func TestScanEndpointReportsUnverifiedMRZ(t *testing.T) {
	body, _ := json.Marshal(map[string]string{
		"front_text": "CEDULA DE IDENTIDAD BOLIVIA\nN° 8392017 LP",
		"back_text":  "IDBOL8392017<<6<<<<<<<<<<<<<<<\n" + mrzGoodLine2 + "\n" + mrzName,
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ocr/scan", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := NewApp().Test(req)
	if err != nil {
		t.Fatal(err)
	}
	var res parser.ParseResult
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		t.Fatal(err)
	}
	if res.MRZVerified || res.Confidence != parser.ConfidenceMRZUnverified {
		t.Fatalf("esperado sin verificar, got %v %q", res.MRZVerified, res.Confidence)
	}
}

package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/MijaelR2003/sisaloja-ocr/internal/parser"
)

func TestBirthDateNeverUsesIssueDate(t *testing.T) {
	cases := []struct{ name, text, want string }{
		{"emision textual", "N° 8392011 LP\nEMITIDO EL 14 DE MAYO DE 2010", ""},
		{"emision numerica", "FECHA DE EMISION 14/05/2010", ""},
		{"emision en la linea anterior", "FECHA DE EMISIÓN\n14/05/2010", ""},
		{"emision y vencimiento juntos", "EMISION / VENCIMIENTO: 10/11/2010 10/11/2016", ""},
		{"nacimiento despues de emision", "EMITIDO EL 14 DE MAYO DE 2010\nNACIDO EL 3 DE JULIO DE 1985", "1985-07-03"},
		{"etiqueta en linea anterior", "FECHA DE NACIMIENTO\n14/05/1990", "1990-05-14"},
		{"ambas en una linea", "NACIMIENTO: 14/05/1990  EMISION: 10/11/2012", "1990-05-14"},
		{"nino con etiqueta", "FECHA DE NACIMIENTO: 02/03/2024", "2024-03-02"},
		{"31 de febrero", "FECHA DE NACIMIENTO: 31/02/1990", ""},
		{"fecha futura", "FECHA DE NACIMIENTO: 01/01/2099", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := parser.ParseDocumentText("BOLIVIA\n" + tc.text).Fields.BirthDate; got != tc.want {
				t.Fatalf("esperado %q, got %q", tc.want, got)
			}
		})
	}
}

func TestForeignersAreNotMarkedBolivian(t *testing.T) {
	res := parser.ParseDocumentText("REPUBLICA DE COLOMBIA\nCEDULA DE CIUDADANIA\nNUMERO 1023456789\nAPELLIDOS: MURILLO GOMEZ\nNOMBRES: CARLOS")
	if res.IsBolivia || res.Fields.Nationality != "Colombiana" || res.Fields.OriginCity != "" || res.Fields.DocumentNumber != "1023456789" {
		t.Fatalf("colombiano mal clasificado: %+v", res)
	}
	if res := parser.ParseDocumentText("REPÚBLICA DEL PERÚ\nDNI 45678912\nAPELLIDOS: SUCRE DIAZ\nNOMBRES: ANA"); res.Fields.Nationality != "Peruana" || res.IsBolivia {
		t.Fatalf("peruano mal clasificado: %+v", res)
	}
	if res := parser.ParseDocumentText("PASSPORT\nNOMBRES: JOHN\nAPELLIDOS: SMITH"); res.IsBolivia || res.Fields.Nationality != "" {
		t.Fatalf("pasaporte sin pais no debe asumirse boliviano: %+v", res)
	}
}

func TestMRZNationalityComesFromHolder(t *testing.T) {
	// Carnet emitido por Bolivia a un residente argentino
	res := parser.ParseDocumentText("IDBOL8392011<<6<<<<<<<<<<<<<<<\n9205141M3011205ARG<<<<<<<<<<<\n" + mrzName)
	if res.Fields.Nationality != "Argentina" || res.Fields.DocumentType != "CI" {
		t.Fatalf("esperado CI de titular argentino: %+v", res.Fields)
	}
}

func TestPassportSecondLine(t *testing.T) {
	// Ejemplo de ICAO 9303 con país adaptado: los dígitos de control son reales
	good := "P<PERERIKSSON<<ANNA<MARIA<<<<<<<<<<<<<<<<<<<\nL898902C36PER7408122F1204159ZE184226B<<<<<10"
	res := parser.ParseDocumentText(good)
	f := res.Fields
	if f.DocumentType != "PASAPORTE" || f.DocumentNumber != "L898902C3" || f.BirthDate != "1974-08-12" || f.Gender != "F" || f.Nationality != "Peruana" || !res.MRZVerified || res.IsBolivia {
		t.Fatalf("pasaporte mal leido: %+v", res)
	}
	bad := "P<PERERIKSSON<<ANNA<MARIA<<<<<<<<<<<<<<<<<<<\nL898902C37PER7408122F1204159ZE184226B<<<<<10"
	if res := parser.ParseDocumentText(bad); res.MRZVerified {
		t.Fatalf("digito incorrecto no debe verificarse: %+v", res)
	}
}

func TestFillMissingFieldsNeverOverwrites(t *testing.T) {
	cur := parser.DocumentFields{DocumentType: "CI", DocumentNumber: "8392011"}
	got, n := parser.FillMissingFields(cur, parser.DocumentFields{DocumentType: "DNI", DocumentNumber: "999999", FullName: "Ana Paz", BirthDate: "ayer", Gender: "x"})
	if n != 1 || got.DocumentNumber != "8392011" || got.DocumentType != "CI" || got.FullName != "Ana Paz" || got.BirthDate != "" || got.Gender != "" {
		t.Fatalf("got %+v (%d)", got, n)
	}
}

func postScan(t *testing.T, payload map[string]string) (int, string) {
	t.Helper()
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ocr/scan", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := NewApp().Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	var out struct {
		Error struct{ Code string } `json:"error"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out.Error.Code
}

func TestScanRejectsInvalidInput(t *testing.T) {
	var huge bytes.Buffer
	if err := png.Encode(&huge, image.NewPaletted(image.Rect(0, 0, 10000, 6000), color.Palette{color.White})); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name    string
		payload map[string]string
		status  int
		code    string
	}{
		{"vacio", map[string]string{}, 400, "VALIDATION_ERROR"},
		{"base64 invalido", map[string]string{"front_image_base64": "%%%"}, 400, "VALIDATION_ERROR"},
		{"imagen gigante", map[string]string{"front_image_base64": base64.StdEncoding.EncodeToString(huge.Bytes())}, 413, "IMAGE_TOO_LARGE"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if status, code := postScan(t, tc.payload); status != tc.status || code != tc.code {
				t.Fatalf("esperado %d %s, got %d %s", tc.status, tc.code, status, code)
			}
		})
	}
}

func TestCORSOnlyAllowsConfiguredOrigins(t *testing.T) {
	check := func(origin, want string) {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		req.Header.Set("Origin", origin)
		resp, err := NewApp().Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if got := resp.Header.Get("Access-Control-Allow-Origin"); got != want {
			t.Fatalf("%s: esperado %q, got %q", origin, want, got)
		}
	}
	t.Setenv("OCR_ALLOWED_ORIGINS", "")
	check("https://malo.example", "")
	check("http://localhost:4200", "http://localhost:4200")
	t.Setenv("OCR_ALLOWED_ORIGINS", "https://hotel.example, https://otro.example/")
	check("https://hotel.example", "https://hotel.example")
	check("https://otro.example", "https://otro.example")
	check("http://localhost:4200", "")
}

func TestChileanRUN(t *testing.T) {
	f := parser.ParseDocumentText("REPUBLICA DE CHILE\nCEDULA DE IDENTIDAD\nRUN 12.345.678-5\nAPELLIDOS\nSOTO DIAZ\nNOMBRES\nPEDRO").Fields
	if f.DocumentNumber != "12345678-5" || f.Nationality != "Chilena" || f.FullName != "Pedro Soto Diaz" {
		t.Fatalf("RUN mal leido: %+v", f)
	}
}

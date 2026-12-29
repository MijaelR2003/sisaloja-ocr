package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/MijaelR2003/sisaloja-ocr/internal/parser"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestGeminiOnlyFillsMissingFields(t *testing.T) {
	t.Setenv("GEMINI_API_KEY", "clave-secreta")
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	calls := 0
	http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if strings.Contains(r.URL.String(), "clave-secreta") || r.Header.Get("x-goog-api-key") != "clave-secreta" {
			t.Errorf("la clave debe ir en la cabecera, no en la URL")
		}
		answer := `{"candidates":[{"content":{"parts":[{"text":"{\"document_number\":\"999999\",\"full_name\":\"Otra Persona\",\"birth_date\":\"1992-05-14\"}"}]}}]}`
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(answer))}, nil
	})

	var img bytes.Buffer
	if err := png.Encode(&img, image.NewGray(image.Rect(0, 0, 20, 20))); err != nil {
		t.Fatal(err)
	}
	scan := func(text string) parser.ParseResult {
		body, _ := json.Marshal(map[string]string{"front_image_base64": base64.StdEncoding.EncodeToString(img.Bytes()), "front_text": text})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/ocr/scan", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := NewApp().Test(req, -1)
		if err != nil {
			t.Fatal(err)
		}
		var res parser.ParseResult
		if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
			t.Fatal(err)
		}
		return res
	}

	front := "BOLIVIA\nN° 8392011 LP\nNOMBRES: ANA\nAPELLIDOS: PAZ ROJAS"
	res := scan(front)
	if calls != 1 || res.Fields.DocumentNumber != "8392011 LP" || res.Fields.FullName != "Ana Paz Rojas" || res.Fields.BirthDate != "1992-05-14" || res.Confidence != parser.ConfidenceAI {
		t.Fatalf("debe completar solo la fecha: %d llamadas, %+v", calls, res)
	}
	if scan(front + "\nNACIMIENTO: 01/02/1990"); calls != 1 {
		t.Fatal("con los datos esenciales completos no debe enviarse nada a Gemini")
	}
}

package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOCRAPIKey(t *testing.T) {
	t.Setenv("OCR_API_KEY", "secreto")
	app := NewApp()

	do := func(method, path, key string) int {
		req := httptest.NewRequest(method, path, strings.NewReader("{}"))
		req.Header.Set("Content-Type", "application/json")
		if key != "" {
			req.Header.Set("X-OCR-Key", key)
		}
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		return resp.StatusCode
	}

	if c := do(http.MethodGet, "/health", ""); c != http.StatusOK {
		t.Fatalf("health debe ser libre, got %d", c)
	}
	if c := do(http.MethodPost, "/api/v1/ocr/parse-text", ""); c != http.StatusUnauthorized {
		t.Fatalf("sin clave esperado 401, got %d", c)
	}
	if c := do(http.MethodPost, "/api/v1/ocr/parse-text", "mala"); c != http.StatusUnauthorized {
		t.Fatalf("clave mala esperado 401, got %d", c)
	}
	if c := do(http.MethodPost, "/api/v1/ocr/parse-text", "secreto"); c == http.StatusUnauthorized {
		t.Fatalf("clave correcta no debe dar 401")
	}
}

func TestOCRAPIKeyDisabledWhenEmpty(t *testing.T) {
	t.Setenv("OCR_API_KEY", "")
	app := NewApp()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ocr/parse-text", strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode == http.StatusUnauthorized {
		t.Fatalf("sin OCR_API_KEY no debe exigir clave")
	}
}

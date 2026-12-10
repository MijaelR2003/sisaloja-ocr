# 🪪 sisaloja-ocr

Microservicio HTTP independiente de **reconocimiento y estructuración de documentos de identidad** (Cédula de Identidad de Bolivia **SEGIP** nueva y clásica, **DNI** de Perú/Argentina/Chile, **Pasaportes** y lectura matemática de zonas **MRZ ICAO 9303** `TD1`/`TD3`).

> [!IMPORTANT]
> Este microservicio es **100% autónomo y sin base de datos** (*stateless*). Expone una API REST en el puerto **`:8090`** (`/api/v1/ocr/*`, límite de payload **15 MB** para fotos HD de cámara móvil) y es proxeado por `sisaloja-backend` (`:8000/api/v1/ocr/*`). La especificación completa está en **[sisaloja](https://github.com/MijaelR2003/sisaloja)** (`docs/01`, `docs/03` y `docs/06`).

---

## ⚙️ Motores y Capacidades

1. **Pre-procesamiento y OCR en Servidor (`internal/ocr/engine.go`):**
   - **Apple Vision Neural (`vision_ocr.swift`):** en macOS utiliza el motor nativo de Apple Vision.
   - **Tesseract CLI multi-pasada:** en Linux/Docker ejecuta pasadas especializadas (texto general, texto disperso `--psm 11` para tinta roja/números SEGIP, zona MRZ y rescate ROI).
   - **Gemini Vision (opcional):** si `GEMINI_API_KEY` está configurada, enriquece campos faltantes en fotos difíciles o borrosas mediante visión multimodal.
2. **Parser Especializado Bolivia SEGIP + MRZ (`internal/parser/bolivia_segip.go`, `parser.go`):**
   - Detecta y fusiona datos de **Frente + Reverso** priorizando zonas **MRZ ICAO 9303** (`TD1` 3 líneas `IDBOL` / `TD3` pasaportes) con verificación de dígito de control.
   - Soporta Cédulas SEGIP nuevas (con QR/MRZ) y clásicas (tinta roja, extensión departamental `LP`, `CB`, `SC`, etc., fechas literales en español, ocupación y lugar de nacimiento).

---

## 🔐 Seguridad (`X-OCR-Key`)

Cuando la variable `OCR_API_KEY` está configurada, el middleware `ocrKeyMiddleware` protege todas las rutas bajo `/api/v1/ocr/*` exigiendo la cabecera HTTP **`X-OCR-Key`** (validada en tiempo constante mediante `subtle.ConstantTimeCompare`), devolviendo `401 Unauthorized` si falta o no coincide. El endpoint `GET /health` permanece abierto para *healthchecks* de Docker/CI.

---

## 🚀 Endpoints Expuestos (`:8090`)

| Método y Ruta | Auth `X-OCR-Key` | Descripción |
| :--- | :---: | :--- |
| `GET /health` | Libre | Estado del microservicio y disponibilidad de motores (`mrz_icao9303`, `segip_bolivia`, `apple_vision_neural`, `tesseract_cli`, `gemini_vision`). |
| `POST /api/v1/ocr/scan` | Requerida *(si `OCR_API_KEY` != `""`)* | Recibe imágenes (`front_image`, `back_image` en `multipart/form-data` o `front_image_base64`/`back_image_base64` en JSON) y/o texto OCR pre-extraído (`front_text`, `back_text`) y devuelve los campos estructurados del huésped. |
| `POST /api/v1/ocr/parse-text` | Requerida *(si `OCR_API_KEY` != `""`)* | Decodifica y fusiona bloques de texto crudo (frente + reverso + líneas MRZ `<<<`) aplicando corrección óptica y reglas SEGIP/ICAO 9303. |

---

## 🔧 Variables de Entorno

| Variable | Defecto | Descripción |
| :--- | :--- | :--- |
| `PORT` | `8090` | Puerto HTTP del microservicio. |
| `TESSERACT_LANG` | `spa` | Idioma utilizado por `tesseract` CLI en Linux/Docker. |
| `OCR_API_KEY` | `""` | Clave compartida con `sisaloja-backend` (cabecera `X-OCR-Key`). Vacía en local para pruebas directas; obligatoria en producción. |
| `GEMINI_API_KEY` | `""` | *(Opcional)* Clave de Google Gemini para respaldo multimodal (`gemini_vision`). |

---

## 📦 Ejemplo de Petición y Respuesta (`POST /api/v1/ocr/scan`)

### Entrada (JSON o `multipart/form-data`):
```json
{
  "front_text": "ESTADO PLURINACIONAL DE BOLIVIA SEGIP CEDULA DE IDENTIDAD N° 8392011 LP NOMBRES: ALEJANDRO APELLIDOS: TORREZ SILVA FECHA DE NACIMIENTO: 14 DE MAYO DE 1992",
  "back_text": "LUGAR DE NACIMIENTO: MURILLO - LA PAZ OCUPACION / PROFESION: INGENIERO DE SISTEMAS IDBOL8392011<<4<<<<<<<<<<<<<<< 9205148M3011205BOL<<<<<<<<<<<6 TORREZ<SILVA<<ALEJANDRO<<<<<<<"
}
```
*(También acepta `front_image` y `back_image` como archivos `multipart/form-data` o DataURL Base64 hasta 15 MB).*

### Respuesta (`200 OK`):
```json
{
  "service": "sisaloja-ocr",
  "engine": "hybrid-mrz-segip",
  "confidence": "ALTA (MRZ Verificado)",
  "detected_mrz": true,
  "fields": {
    "document_type": "CI",
    "document_number": "8392011 LP",
    "full_name": "Alejandro Torrez Silva",
    "nationality": "Boliviana",
    "gender": "M",
    "birth_date": "1992-05-14",
    "occupation": "Ingeniero De Sistemas",
    "origin_city": "La Paz"
  }
}
```

---

## 🛠️ Ejecución en Local, Pruebas y Estructura

```bash
cp .env.example .env

# Levantar el microservicio en http://localhost:8090
go run .

# Ejecutar pruebas automatizadas (SEGIP, MRZ TD1/TD3, endpoints y X-OCR-Key)
go vet ./...
go test -v ./...
```

```text
sisaloja-ocr/
├── main.go                       # Servidor Fiber (:8090), BodyLimit 15MB y ocrKeyMiddleware
├── main_test.go                  # Pruebas de parsing SEGIP, MRZ y endpoints /ocr/*
├── apikey_test.go                # Pruebas de validación X-OCR-Key
├── internal/
│   ├── handler/handler.go        # /health, /api/v1/ocr/scan, /api/v1/ocr/parse-text
│   ├── ocr/
│   │   ├── engine.go             # Tesseract CLI multi-pasada, Apple Vision y Gemini Vision
│   │   └── vision_ocr.swift      # Puente nativo macOS Apple Vision Neural
│   └── parser/
│       ├── bolivia_segip.go      # Reglas especializadas SEGIP nueva y clásica
│       └── parser.go             # Decodificador MRZ ICAO 9303 y fusión frente/reverso
├── .github/workflows/ci.yml      # CI/CD: go vet, go build, go test y deploy SSH en main
├── Dockerfile
└── .env.example
```

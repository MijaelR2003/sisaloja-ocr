package main

import (
	"crypto/subtle"
	"fmt"
	"log"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/MijaelR2003/sisaloja-ocr/internal/handler"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

// ocrKeyMiddleware exige la cabecera X-OCR-Key si OCR_API_KEY está definida.
// Si la clave está vacía, no se exige (desarrollo local).
func ocrKeyMiddleware(key string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if key == "" || c.Method() == fiber.MethodOptions {
			return c.Next()
		}
		if subtle.ConstantTimeCompare([]byte(c.Get("X-OCR-Key")), []byte(key)) != 1 {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "X-OCR-Key inválida o ausente"})
		}
		return c.Next()
	}
}

// originAllowed permite los orígenes de OCR_ALLOWED_ORIGINS (separados por comas) y, si está vacía, solo localhost.
// Las llamadas de servidor a servidor, como las de sisaloja-backend, no dependen de CORS.
func originAllowed(list string) func(string) bool {
	allowed := map[string]bool{}
	for _, o := range strings.Split(list, ",") {
		if o = strings.TrimRight(strings.TrimSpace(o), "/"); o != "" {
			allowed[strings.ToLower(o)] = true
		}
	}
	return func(origin string) bool {
		if len(allowed) > 0 {
			return allowed[strings.ToLower(origin)]
		}
		u, err := url.Parse(origin)
		return err == nil && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1")
	}
}

func NewApp() *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:   "SisAloja OCR Microservice (:8090)",
		BodyLimit: 15 * 1024 * 1024, // 15 MB para fotos de cámara móvil
		// Sin estos límites, un cliente lento puede retener conexiones indefinidamente
		ReadTimeout: 60 * time.Second,
		IdleTimeout: 120 * time.Second,
	})

	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOriginsFunc: originAllowed(os.Getenv("OCR_ALLOWED_ORIGINS")),
		AllowMethods:     "GET,POST,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization,X-OCR-Key",
	}))

	h := handler.NewOCRHandler()

	app.Get("/health", h.Health)

	api := app.Group("/api/v1/ocr", ocrKeyMiddleware(os.Getenv("OCR_API_KEY")))
	api.Post("/scan", h.ScanDocument)
	api.Post("/parse-text", h.ParseText)

	return app
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8090"
	}

	if os.Getenv("OCR_API_KEY") == "" {
		log.Print("[sisaloja-ocr] ATENCIÓN: OCR_API_KEY está vacía y el servicio acepta peticiones de cualquiera. Defínala en producción.")
	}

	app := NewApp()
	log.Printf("[sisaloja-ocr] Microservicio de OCR y lectura de carnets escuchando en http://localhost:%s/api/v1/ocr", port)
	if err := app.Listen(fmt.Sprintf(":%s", port)); err != nil {
		log.Fatalf("[sisaloja-ocr] Error al iniciar: %v", err)
	}
}

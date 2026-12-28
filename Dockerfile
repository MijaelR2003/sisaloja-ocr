FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o sisaloja-ocr .

FROM alpine:3.23
# eng es necesario para la pasada dedicada a la zona MRZ
RUN apk add --no-cache tesseract-ocr tesseract-ocr-data-spa tesseract-ocr-data-eng ca-certificates \
    && adduser -D -H ocr
WORKDIR /app
COPY --from=builder /app/sisaloja-ocr /app/sisaloja-ocr
USER ocr
EXPOSE 8090
ENV PORT=8090
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s CMD wget -qO- "http://127.0.0.1:${PORT}/health" >/dev/null || exit 1
CMD ["/app/sisaloja-ocr"]

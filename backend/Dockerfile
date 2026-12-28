# Imagen de desarrollo local para el backend en Go (Gin + GORM)
FROM golang:1.27-alpine

WORKDIR /app

# Herramientas base para resolución de módulos y certificados TLS
RUN apk add --no-cache git ca-certificates

# Copiar el código fuente y descargar dependencias cuando exista go.mod
COPY . .
RUN if [ -f go.mod ]; then go mod download; fi

EXPOSE 8080

CMD ["go", "run", "."]

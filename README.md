# Transporte López

Sistema de gestión operativa y comercial para **Transporte López**, diseñado para un único administrador. Centraliza el seguimiento de choferes y exámenes psicotécnicos, camiones, semirremolques, seguros, revisiones técnicas, mantenimientos, empresas comerciales y sus plantas, abastecimiento de combustible (estaciones de servicio y cisterna propia con medidor), viajes y el cálculo del costo en bruto por kilómetro mensual de cada camión.

> **Estado actual:** Etapa inicial de desarrollo. El modelo de negocio está especificado, el entorno local con Docker Compose está configurado y tanto `frontend/` como `backend/` cuentan con su estructura base (incluyendo el endpoint `GET /health` en el backend y las capas del patrón repositorio).

## Stack tecnológico

- **Frontend:** React (JavaScript) + Vite (`npm`)
- **Backend:** Go (Golang) con Gin y GORM (patrón repositorio)
- **Base de datos:** PostgreSQL 16 (en Docker para desarrollo local)
- **Infraestructura local:** Docker Compose

## Estructura del repositorio

```text
.
├── backend/                  # API en Go (Gin + GORM, patrón repositorio)
│   ├── internal/
│   │   ├── config/           # Variables de entorno y configuración
│   │   ├── database/         # Conexión a PostgreSQL y migraciones
│   │   ├── handler/          # Controladores HTTP (Gin)
│   │   ├── model/            # Entidades de dominio / modelos GORM
│   │   ├── repository/       # Acceso a datos con GORM (interfaces e implementaciones)
│   │   ├── router/           # Definición de rutas HTTP
│   │   └── service/          # Reglas de negocio
│   ├── main.go               # Punto de entrada del servidor HTTP (GET /health)
│   ├── main_test.go          # Tests base del backend
│   ├── go.mod / go.sum
│   └── Dockerfile
├── frontend/                 # Aplicación web en React + Vite
│   ├── public/
│   ├── src/
│   ├── package.json
│   ├── vite.config.js
│   └── Dockerfile
├── docs/
│   ├── constitution/         # Principios del proyecto (constitution.md)
│   └── specs/                # Especificaciones funcionales y de negocio
├── .env.example              # Plantilla de variables de entorno
├── AGENTS.md                 # Guía operativa y convenciones del proyecto
└── docker-compose.yml        # Orquestación local (postgres, backend, frontend)
```

## Requisitos previos

- [Docker](https://www.docker.com/) y Docker Compose (para levantar el entorno completo).
- Opcional (para ejecutar sin Docker): Node.js 24+ (`npm`) y Go 1.27+.

## Cómo levantar el proyecto en local

1. **Configurar variables de entorno** copiando la plantilla:

   ```bash
   cp .env.example .env
   ```

   En Windows (PowerShell):

   ```powershell
   Copy-Item .env.example .env
   ```

   Ajustá los valores de `POSTGRES_USER`, `POSTGRES_PASSWORD` y `POSTGRES_DB` en `.env` si lo necesitás.

2. **Levantar los servicios con Docker Compose:**

   ```bash
   docker compose up --build
   ```

   Una vez iniciado:
   - **Frontend:** `http://localhost:5173`
   - **Backend:** `http://localhost:8080` (`GET /health`)
   - **PostgreSQL:** `localhost:5432`

   > **Nota sobre recarga de cambios:** El frontend recarga en caliente con Vite. En el backend (`go run .`), tras modificar archivos `.go` ejecutá `docker compose restart backend`.

### Ejecución individual sin Docker (solo base de datos en contenedor)

```bash
# 1. Levantar únicamente PostgreSQL
docker compose up -d postgres

# 2. Backend
cd backend
go mod download
go run .

# 3. Frontend (en otra terminal)
cd frontend
npm install
npm run dev
```

## Verificación y tests

**Backend (Go):**

```bash
cd backend
gofmt -l .
go vet ./...
go test ./...
go build ./...
```

**Frontend (React):**

```bash
cd frontend
npm run lint
npm run build
```

## Documentación de referencia

- [Especificación del modelo de negocio](docs/specs/00-analisis-requerimientos/spec.md)
- [Constitución del proyecto](docs/constitution/constitution.md)
- [Guía de convenciones y verificación](AGENTS.md)

## Convenciones de commits

Los mensajes de commit siguen **Conventional Commits** en español, por ejemplo:

- `feat: agregar registro de despachos de cisterna`
- `fix: corregir cálculo mensual por kilómetro`
- `docs: actualizar instrucciones de entorno local`

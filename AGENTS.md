# AGENTS.md

## Qué es este proyecto

Sistema de gestión operativa y comercial para **Transporte López**, utilizado por un único administrador para hacer seguimiento de choferes (y exámenes psicotécnicos), camiones, semirremolques, seguros, revisiones técnicas, mantenimientos, empresas comerciales y plantas, abastecimiento de combustible (estaciones de servicio y cisterna propia con medidor), viajes y el cálculo del costo en bruto por kilómetro mensual de cada camión.

Estado actual: etapa inicial de análisis de requerimientos (la especificación del modelo de negocio está en `docs/specs/00-analisis-requerimientos/spec.md`; las carpetas `frontend/` y `backend/` aún están pendientes de inicialización).

## Cómo se corre

> Nota: los comandos de `frontend/` y `backend/` aplican una vez inicializados ambos proyectos en el monorepo.

```bash
# levantar base de datos local (PostgreSQL en Docker)
docker compose up -d

# instalar dependencias
cd frontend && npm install
cd backend && go mod download

# levantar en local
cd backend && go run .
cd frontend && npm run dev

# correr los tests
cd backend && go test ./...
cd frontend && npm test
```

## Stack

- **Frontend**: React con JavaScript + Vite (`npm`).
- **Backend**: Go (Golang) con Gin y GORM.
- **Base de datos**: PostgreSQL (en Docker para entorno local).
- **Publicación / Despliegue**: Todavía por definir.

## Convenciones

- **Estructura del monorepo**:
  - `frontend/`: aplicación web en React (Vite).
  - `backend/`: servicio backend en Go (Gin + GORM).
  - `docs/specs/`: documentación y especificaciones de negocio (fuente de verdad funcional).
- **Nombrado de archivos y estilo de código**:
  - **React (JavaScript)**: `PascalCase` para componentes (ej. `TripForm.jsx`) y `camelCase` para utilidades, hooks y servicios (ej. `formatDate.js`).
  - **Go**: estándar oficial de Go (`gofmt`, archivos en `snake_case`, paquetes en minúsculas).
- **Idioma**:
  - Código, identificadores y nombres de archivos técnicos en **inglés**.
  - Comentarios, documentación y mensajes de commit en **español**.
- **Commits**: Usar **Conventional Commits** en español (ej. `feat: agregar registro de despachos de cisterna`, `fix: corregir cálculo mensual por kilómetro`).

## Qué no tocar

- La carpeta `docs/specs/` completa (incluyendo `realidad.md` y `spec.md`): no editar especificaciones sin pedido explícito.
- Credenciales, secretos y archivos `.env`.
- Migraciones de base de datos ya aplicadas.
- Datos de producción y configuración de facturación.
- `skills-lock.json`.

## Cómo verificar un cambio

Antes de dar un cambio por terminado deben correr y pasar sin errores:

- **Backend (Go)**: tests (`go test ./...`), verificación/lint (`go vet ./...` / `gofmt`) y compilación (`go build ./...`).
- **Frontend (React)**: lint (`npm run lint`), tests (`npm test`) y build (`npm run build`).
- **Cambios de UI**: además de lo anterior, realizar una verificación manual en el navegador.

## Antes de hacer algo irreversible

Pedir confirmación antes de:

- Borrar datos.
- Publicar en producción o hacer `git push` a `main`/producción.
- Mandar mensajes o mails.
- Cambiar permisos.
- Modificar migraciones existentes o cambiar el esquema de base de datos.
- Instalar nuevas dependencias externas.

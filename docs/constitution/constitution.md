# Constitución del Proyecto — Transporte López

1. **Fuente de verdad funcional**: Toda lógica responde a `docs/specs/00-analisis-requerimientos/spec.md`; no se inventan reglas ni se implementan exclusiones (Tarjeta RUTA, estados activo/inactivo).
2. **Stack acotado**: Monorepo con `frontend/` (React JS + Vite + npm), `backend/` (Go + Gin + GORM) y PostgreSQL en Docker local.
3. **Idioma y estilo**: Código e identificadores en inglés (`PascalCase`/`camelCase` en React, estándar Go en backend); comentarios, docs y Conventional Commits en español.
4. **Calidad automatizada**: Ningún cambio se cierra sin pasar `go vet ./...`, `gofmt`, `go build ./...`, `npm run lint` y `npm run build` sin errores.
5. **Pruebas obligatorias**: `go test ./...` y `npm test` deben pasar siempre; toda regla crítica (stock/medidor de cisterna, vencimientos a 30 días y costo bruto/km mensual) lleva test automatizado.
6. **Verificación de UI**: Todo cambio visual o de flujo en el frontend requiere comprobación manual en el navegador antes de darse por terminado.
7. **Zonas intocables**: Nunca modificar `docs/specs/` (sin pedido explícito), `.env`/credenciales, migraciones ya aplicadas, datos de producción ni `skills-lock.json`.
8. **Acciones irreversibles con aprobación**: Pedir confirmación previa antes de instalar dependencias externas, alterar esquemas/migraciones, borrar datos, cambiar permisos o hacer `git push` a `main`/producción.
9. **Simplicidad operativa**: Diseñar para un único usuario Administrador, preservando políticas no bloqueantes (alertas sin trabar carga de viajes).

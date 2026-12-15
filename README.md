# Gastos Reconciler Go

MVP B2B multi-empresa para México: conciliación de comprobantes de gasto
(CFDI, tickets, facturas, captura manual) y caja chica contra movimientos
del banco, por lotes mensuales, con cadena de custodia del original.

## Levantar (Docker obligatorio)

```bash
make up        # crea .env si falta, levanta Postgres 16 + API
```

- App y API: [API](http://localhost:8081)
- Base de datos (host): `localhost:5434`
- Salud: http://localhost:8081/health
- `make down` apaga sin borrar volúmenes. `make logs`, `make ps`,
  `make backup`, `make restore FILE=backups/...sql`, `make test`, `make vet`.
  Solo desarrollo: `make limpiar-tickets` (conserva usuarios, fuentes y
  lotes) y `make limpiar-datos` (conserva empresa, usuarios y contraseñas).

## Usuarios demo (SEED_DEMO=true, idempotente)

| Rol | Correo | Contraseña |
|---|---|---|
| admin | admin@demo.local | Admin123! |
| contador | contador@demo.local | Contador123! |
| operador | operador@demo.local | Operador123! |

La demo trae banco + caja chica, un lote del periodo actual, un CFDI y un
comprobante manual ya conciliados, uno pendiente, un duplicado por
contenido, uno que requiere revisión y movimientos sin conciliar.

## Roles

- **operador**: sube y captura comprobantes, corrige datos, consulta.
- **contador**: además concilia (manual/automática/grupo), importa el banco,
  cierra/reabre lotes y exporta.
- **admin**: todo lo anterior, más usuarios y fuentes de fondos.

## Reglas clave

- El `tenant_id` sale solo del JWT; datos de otra empresa responden 404.
- Montos siempre en centavos enteros (`*_cents`), fechas `YYYY-MM-DD`.
- Original guardado byte por byte en el volumen de archivos con SHA-256;
  subir el mismo archivo otra vez responde 409. Duplicado por contenido
  (emisor + UUID/folio + total + fecha) queda marcado `duplicado`.
- CFDI XML se parsea de verdad (UUID, RFCs, fecha, subtotal, impuestos,
  descuento, total, moneda, conceptos). Imagen/PDF sin Ollama queda
  `requiere_revision` pendiente de captura: nunca se inventan datos.
  Con `OLLAMA_URL`/`OLLAMA_MODEL` se intenta leer con el modelo local y,
  si falla, también queda pendiente. En el detalle de un comprobante en
  revisión, **«Volver a leer con IA»** (`POST /api/documents/{id}/reprocess`)
  relee el original ya guardado sin volver a subirlo (no choca con el
  duplicado por hash) y sin alterarlo; solo actualiza datos si la lectura
  trae total, si no, el comprobante queda como estaba con el motivo.
- Puerta aritmética: subtotal + impuestos − descuento = total (tolerancia
  1 centavo); si no cuadra, `requiere_revision` con motivo en español.
- CSV del banco flexible (fecha/descripción/cargo/abono/monto/saldo/
  referencia, `dd/mm/yyyy` o `yyyy-mm-dd`), duplicados por hash de fila.
- Conciliación exacta o con tolerancia, con puntaje y explicación en
  español; varios comprobantes contra un movimiento (la suma no puede
  superar el cargo); deshacer; sin doble conciliación aunque haya
  concurrencia (locks + único por comprobante).
- Cierre de lote solo si cuadra (diferencia cero, sin pendientes ni
  revisiones) o con autorización (`override`) y motivo de contador/admin.
  Folio por empresa `LOT-AAAA-MM-NNN`; lote complementario y reapertura
  quedan auditados en español legible (`GET /api/audit`).
- Refresh token rotativo guardado hasheado; cerrar sesión revoca también
  el access token; sesiones por dispositivo listables y revocables.
- Rate limit, CSP/headers de seguridad, subida máxima 15 MB por archivo
  (XML/PDF/JPG/PNG/WEBP), nombres de archivo seguros.

## API (resumen)

`POST /api/auth/{login,register,refresh,logout}`, `GET /api/auth/sessions`,
`DELETE /api/auth/sessions/{id}`, `GET /api/me`, `GET /api/dashboard`,
CRUD `/api/funding-sources`, `/api/batches` (+ `close`/`reopen`/
`complementary`), `/api/documents` (+ `manual`, `upload`, `{id}/original`),
`/api/transactions` (+ `import`), `/api/matches` (+ `suggestions`, `auto`),
`/api/users`, `/api/audit`, `GET /api/export?format=csv|xlsx&type=reconciliation|pending|differences`,
`GET /health`.

## Desarrollo y pruebas

```bash
go test ./...   # unitarias: dinero, reglas, CFDI, CSV, XLSX
TEST_DATABASE_URL=postgres://... go test ./test/integration/ -v
```

La integración levanta la app contra Postgres real y cubre aislamiento
entre empresas, RBAC, puerta aritmética, duplicados, CFDI, CSV duplicado,
conciliación automática/manual/grupo/deshacer, concurrencia de doble
conciliación, cierre con diferencia, refresh/logout y seed idempotente.

## Límites honestos del MVP

- Sin OCR propio: tickets en imagen/PDF requieren captura manual u Ollama.
- Sin validación contra el SAT ni descarga de CFDI; el XML se lee tal cual.
- Una moneda por comprobante sin conversión; el banco se compara por cargos.
- Exportación XLSX mínima generada a mano (sin estilos).

## Manual de uso paso a paso

### A. Cuando el sistema inicia vacío

1. Deja Ollama encendido en la Mac. El modelo de visión configurado por
   defecto es `qwen3.5:4b`; debe existir en `ollama list`.
2. Levanta la app con `make up` y abre http://localhost:8081.
   Recarga fuerte con Cmd + Shift + R si el navegador muestra una versión vieja.
3. Entra con tu usuario.
4. **Fuentes**: crea una fuente por cada cuenta de donde sale el dinero
   (banco, tarjeta o caja chica). En desarrollo el saldo inicial puede ser
   0.00; con datos reales pon el saldo al iniciar el periodo.
5. **Lotes**: crea un lote por periodo y por fuente. Selecciona el banco
   correcto. El total esperado es opcional: úsalo solo si ya sabes cuánto
   debe sumar el lote, por ejemplo el total del estado de cuenta.
6. Toca **Trabajar aquí** en el lote.
7. **Comprobantes**: sube los tickets, fotos, PDF o CFDI XML y toca
   **Subir al lote**. Verás una barra de progreso; al llegar a 100% la
   lectura con IA continúa ticket por ticket.
8. Al terminar, revisa el **resumen de lectura**: cantidad total, leídos
   sin error, incompletos o por revisar (con el dato que falta), duplicados
   y errores con su motivo. Cada renglón tiene **Ver y corregir**.

### B. Cuando ya hay datos

1. En el **Panel**, cada tarjeta es clicable y lleva a su detalle:
   conciliado/diferencias a Conciliación, por conciliar/revisión/duplicados
   a Comprobantes filtrados, lotes abiertos a Lotes y totales a su lista.
2. Corrige primero los comprobantes en **Requiere revisión**: abre el
   detalle, compara los datos con el original intacto y corrige lo que
   falte. Si la lectura falló, usa **Volver a leer con IA**; relee el
   original guardado sin volver a subirlo ni alterarlo.
3. **Movimientos**: importa el CSV del banco del mismo periodo y la misma
   fuente del lote, o captura movimientos a mano.
4. **Conciliación**: ejecuta la conciliación automática, acepta las
   sugerencias correctas y cruza a mano lo que falte. Revisa diferencias:
   comprobantes sin movimiento y movimientos sin comprobante.
5. Cuando cuadre, **cierra el lote** y exporta CSV o XLSX para el contador.
6. Si tienes varios bancos, repite el flujo con un lote separado por cada
   fuente; no mezcles tickets ni estados de cuenta de cuentas distintas.

### C. Errores frecuentes

- **409 al subir**: el mismo archivo ya existe (mismo contenido). No se
  guarda otra copia; el resumen de lectura lo muestra como error/duplicado.
- **Ollama error 400**: el modelo sí puede estar descargado; revisa el
  detalle que muestra el motivo de revisión y que `OLLAMA_MODEL` en `.env`
  sea un modelo con visión existente en `ollama list`.
- **Aviso CSP de fuentes de Google**: la app no carga fuentes externas;
  si aparece, viene de una extensión del navegador y no afecta la lectura.
- **Limpiar datos de desarrollo**: se pueden vaciar lotes, comprobantes,
  movimientos y fuentes conservando usuarios y contraseñas. En desarrollo
  el respaldo es opcional; con datos reales o de cliente, `make backup`
  es obligatorio antes de borrar.

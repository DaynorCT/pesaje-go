# Sistema de Pesaje — Go + Wails

Port del módulo Java `:pesaje` (`../jacobitus-escritorio/pesaje`) a **Go + Wails v2**, con paridad funcional y visual.

**Target:** Windows 10 y 11 (`.exe`); desarrollo también en macOS.

| Documento | Para qué sirve |
|-----------|----------------|
| [`odd/tasks/pesaje-go.md`](odd/tasks/pesaje-go.md) | Spec **ODD**: requisitos S1–S6, tareas T1–T12, bitácora |
| [`docs/T12-VERIFICACION.md`](docs/T12-VERIFICACION.md) | Checklist paridad Java vs Go + mapa de tests |
| [`README-WINDOWS.md`](README-WINDOWS.md) | Build e instalación en clientes Windows |
| [`../sistema-pesaje-go-web/README.md`](../sistema-pesaje-go-web/README.md) | Servidor centralizador: API, CRUD web, sync |
| [`docs/balanza-pruebas.ejemplo.json`](docs/balanza-pruebas.ejemplo.json) | Báscula simulada (`SIM`) sin hardware |

---

## Arquitectura

Aplicación **escritorio** en tres capas. El frontend solo habla con Go vía **bindings Wails** (`App` en `main`); la lógica de negocio y SQLite viven en Go.

```
┌─────────────────────────────────────────────────────────────────┐
│  Presentación (TypeScript + CSS)   frontend/src/                │
│  login · modo-integrado · shell · modulos/*.ts                  │
└────────────────────────────┬────────────────────────────────────┘
                             │ Wails Bindings (JSON/RPC)
┌────────────────────────────▼────────────────────────────────────┐
│  Aplicación / adaptadores        package main                    │
│  app.go          sesión, login, DTOs, modo integrado              │
│  app_shell.go    ventanas, navegación, sesión expuesta           │
│  app_pesaje.go   módulo operativo de pesaje                       │
│  app_balanza.go  conectar báscula, elegir lector SIM/COM        │
│  app_abm.go      catálogos y config báscula                       │
│  app_reportes.go dashboard, PDFs                                   │
│  app_sync.go     cola sync hacia la web                           │
└────────────────────────────┬────────────────────────────────────┘
                             │
┌────────────────────────────▼────────────────────────────────────┐
│  Dominio + infraestructura       internal/                        │
│  auth            login PBKDF2                                    │
│  datos           SQLite (pesaje.db), ABM, pesajes, outbox          │
│  modelo          validación bruto/tara/neto (kg)                  │
│  balanza         RS232, parser, servicio en vivo, simulador SIM   │
│  reportes        generación PDF (boletas / reportes)               │
│  sync            política + motor HTTP hacia sistema web          │
│  config          config.json (%APPDATA% / Application Support)   │
│  clave           hashes compatibles con Java                      │
└────────────────────────────┬────────────────────────────────────┘
                             │
┌────────────────────────────▼────────────────────────────────────┐
│  Runtime externo                                                │
│  Báscula RS232 (COMx)  o  FuenteSimulada (puerto SIM / env)       │
│  Servidor web (opcional, config URL + apikey)                     │
└─────────────────────────────────────────────────────────────────┘
```

### Flujo de peso (báscula)

1. **Config** en SQLite (`config_balanza`) o defaults (`internal/balanza/config.go`).
2. `app_balanza.crearLector` elige **serie real** vs **`FuenteSimulada`** (`SIM`, `PESAJE_BALANZA_SIM=1`).
3. `balanza.Servicio` lee tramas cada ~200 ms → `Parser` → peso en **kg** (enteros, paridad Java).
4. Callback actualiza `integrado.pesoVivo`; la UI captura bruto/tara y `datos.GuardarPesaje` persiste en `pesajes`.

### Pantallas ↔ archivos Go

| Pantalla / módulo UI | Frontend | Bindings Go |
|----------------------|----------|-------------|
| Login | `login.ts` | `app.go` (`Autenticar`, …) |
| Modo integrado | `modo-integrado.ts` | `app.go` + `app_balanza.go` |
| Shell / menú | `shell.ts`, `navegacion.ts` | `app_shell.go` |
| Pesaje | `modulos/pesaje.ts` | `app_pesaje.go` |
| Báscula (ABM) | `modulos/balanza.ts` | `app_abm.go` + `app_balanza.go` |
| Catálogos | `modulos/catalogos.ts`, `abm.ts` | `app_abm.go` |
| Inicio / dashboard | `modulos/inicio.ts` | `app_reportes.go` (métricas) |
| Reportes / boleta | `modulos/reportes.ts` | `app_reportes.go` |
| Sync | (integrado + shell) | `app_sync.go` |

### Datos en disco (paridad Java)

| Archivo | Ubicación típica |
|---------|------------------|
| `pesaje.db` | `%APPDATA%\SistemaPesaje\` (Win) · `~/Library/Application Support/SistemaPesaje/` (mac) |
| `config.json` | Misma carpeta |
| Esquema SQL | `internal/datos/schema.sql` |

### ODD (cómo se gobierna el proyecto)

Este repo usa **Organic Driven Development**: la verdad funcional está en `odd/tasks/pesaje-go.md` (specs **S#**, tareas **T#**, **Log**). El README es la **vista de arquitectura**; T12 es la **evidencia de paridad** con Java.

**Gentle Shell / Pi** (harness del agente en Cursor) **no** forma parte del binario de pesaje: sirve para desarrollar y correr tests; la app en producción es solo `sistema-pesaje.exe` + datos locales.

### Verificación automática

```bash
./scripts/verify.sh    # go test ./... + build frontend
# o:
go test ./... -count=1
```

| Paquete | Tests destacados |
|---------|------------------|
| `internal/auth` | Login, admin sembrado |
| `internal/balanza` | Parser, simulador, servicio + SIM |
| `internal/datos` | Reglas `SIM`, semilla `PESAJE_BALANZA_SIM` |
| `internal/modelo` | Cálculo neto |
| `internal/reportes` | PDF |
| `internal/sync` | Política y motor |
| `package main` (raíz) | E2E báscula simulada + **registro de pesaje** en SQLite |

Detalle y checklist visual: [`docs/T12-VERIFICACION.md`](docs/T12-VERIFICACION.md).

---

## Requisitos

| Herramienta | Versión |
|-------------|---------|
| [Go](https://go.dev/dl/) | 1.21+ |
| [Node.js](https://nodejs.org/) | 18+ |
| [Wails CLI](https://wails.io/docs/gettingstarted/installation/) | v2.17+ |

### Windows 10/11 (build del `.exe`)

Guía completa: [`README-WINDOWS.md`](README-WINDOWS.md).

```bash
./scripts/build-windows.sh          # macOS/Linux → build/bin/sistema-pesaje.exe
# o en PowerShell: .\scripts\build-windows.ps1
```

## Desarrollo

Desde la raíz (`pesaje-go/`):

```bash
export PATH="$HOME/go/bin:$PATH"   # macOS/Linux
wails dev
```

Frontend (Vite) en caliente; bindings Go vía Wails.

### Báscula en desarrollo (sin pesador real)

Guía completa: [`docs/desarrollo-sin-balanza.md`](docs/desarrollo-sin-balanza.md).

```bash
export PESAJE_MODO_DESARROLLO=1   # SIM + catálogos demo en DB nueva
wails dev
```

Solo báscula simulada:

```bash
export PESAJE_BALANZA_SIM=1
wails dev
```

O `puerto_com` = **`SIM`** en ABM Balanza (`docs/balanza-pruebas.ejemplo.json`). En el **primer** arranque con esa variable, la base nueva puede quedar con `SIM` automáticamente. Pesos en pantalla: **kg** (como Java). En Windows con hardware: puerto COM real (`COM1`, `COM3`, …).

## Build producción

```bash
wails build
```

| SO | Salida |
|----|--------|
| Windows amd64 | `build/bin/sistema-pesaje.exe` |
| macOS arm64 | `build/bin/sistema-pesaje.app` |

Cross-compile desde macOS:

```bash
./scripts/build-windows.sh
```

## Estructura de carpetas

| Ruta | Rol |
|------|-----|
| `main.go` | Entrada Wails, embed `frontend/dist` |
| `app*.go` | Bindings por módulo (ver tabla arriba) |
| `frontend/src/` | UI web (TypeScript + CSS) |
| `internal/*` | Dominio e infraestructura (sin dependencia de Wails) |
| `assets/images/logo-pesaje.jpg` | Logo canónico (UI + PDF) |
| `scripts/` | Build Windows, `verify.sh`, utilidades CSS desde JavaFX |
| `odd/tasks/pesaje-go.md` | Spec ODD migración |
| `docs/` | Verificación T12, ejemplos de config |

### Árbol actual (resumen)

```text
pesaje-go/
├── main.go                 # Wails, expone struct App
├── app.go                  # Login, modo integrado, sesión
├── app_shell.go            # Ventanas y navegación shell
├── app_pesaje.go           # Pesaje operativo
├── app_abm.go              # ABM catálogos + config báscula
├── app_balanza.go          # Lector RS232 / SIM
├── app_reportes.go         # Inicio, reportes, boleta PDF
├── app_sync.go             # Cola sync → servidor web
├── app_modo_sync.go        # web | offline_first en config.json
├── frontend/src/
│   ├── login.ts, modo-integrado.ts, shell.ts, navegacion.ts
│   └── modulos/            # Una pantalla por archivo .ts
├── internal/
│   ├── datos/              # SQLite: fuente de verdad local
│   ├── sync/               # outbox + motor HTTP
│   ├── balanza/, auth/, reportes/, modelo/, config/
└── ../sistema-pesaje-go-web/   # Centralizador (repo hermano)
```

## Rol en el ecosistema

| Repo | Rol **principal** | Base de datos |
|------|---------------------|---------------|
| **pesaje-go** (este) | Cliente de **planta**: báscula, pesaje, offline, PDF boleta | `pesaje.db` local |
| **[sistema-pesaje-go-web](../sistema-pesaje-go-web/)** | **Centralizador**: usuarios web, administración, API sync | `servidor.db` |

- **Modo `web`**: catálogos desde el centralizador (pull); pesajes finalizados **suben** por sync.
- **Modo `offline_first`**: la planta **crea** maestros locales y los **sube** en cola (antes que pesajes).

Contrato HTTP: README del servidor (`/api/auth/token`, `/api/pesajes`, `/api/sync/{recurso}`, `/api/pesajes/ultimo-peso`).

## Arquitectura CRUD por módulo (escritorio)

```text
  modulos/*.ts  ──►  app_*.go  ──►  internal/datos  ──►  SQLite
```

Sin REST en escritorio: solo **bindings Wails**. Leyenda: **L** listar, **C** crear, **R** leer, **U** actualizar, **E** estado, **F** finalizar.

| Menú (`navegacion.ts`) | UI | Binding | Datos | CRUD | Sync (si hay URL) |
|------------------------|-----|---------|-------|------|-------------------|
| Login | `login.ts` | `app.go` | `auth` | auth | Prepara sync con credencial web |
| Integrado | `modo-integrado.ts` | `app.go`, `app_balanza.go` | `balanza` | peso vivo | `ultimo-peso` |
| Inicio | `modulos/inicio.ts` | `app_reportes.go` | métricas | L | — |
| Pesaje | `modulos/pesaje.ts` | `app_pesaje.go` | `pesajes` | L,R,C,U,E,**F** | Encola al finalizar; quick-add → cola catálogo |
| Usuarios, Empresas | `catalogos.ts`, `abm.ts` | `app_abm.go` | `abm.go` | L,C,U | Empresas/usuarios **no** van en sync |
| Catálogos | idem | `app_abm.go` | `abm.go` | L,C,U | `encolarCatalogoWeb` + `pendiente_push` |
| Reportes | `modulos/reportes.ts` | `app_reportes.go` | `reportes` | L + PDF | — |
| Boleta config | `boleta-config.ts` | `app_reportes.go` | config DB | R,U | — |
| Balanza config | `modulos/balanza.ts` | `app_abm.go` | `config_balanza` | R,U | Solo local |
| Sync | integrado/shell | `app_sync.go` | `internal/sync` | cola | `SincronizarAhora` |

### Qué tocar para cambiar un módulo

| Cambio | Empezar | Después | Evitar |
|--------|---------|---------|--------|
| UX pantalla | `frontend/src/modulos/*.ts` | `app_*.go` | SQL en TS |
| Reglas peso | `internal/modelo/` | `app_pesaje.go` | — |
| Persistencia | `internal/datos/`, `schema.sql` | DTOs en `app_*.go` | Copiar lógica del servidor web |
| PDF | `internal/reportes/` | `app_reportes.go` | — |
| Báscula | `internal/balanza/`, `app_balanza.go` | ABM config | — |
| Sync nube | `internal/sync/`, `config.json` | `app_sync.go` | — |
| Menú | `navegacion.ts`, `shell.ts` | — | — |

**Capa principal en planta:** `internal/datos` (negocio); `app_*.go` = adaptadores; TS = presentación.

## Estilos y paridad visual

- Referencia Java: `../jacobitus-escritorio/odd/tasks/pesaje-java.md`.
- Variables de tema: `frontend/src/css/tema.css` (desde `Tema.java`).
- `pesaje.css` / `jacobitus.css` web: script `scripts/javafx-css-to-web.py`.

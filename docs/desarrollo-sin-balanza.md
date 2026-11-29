# Desarrollo sin báscula real

## Modo recomendado (todo en uno)

```bash
cd pesaje-go
export PESAJE_MODO_DESARROLLO=1
wails dev
```

En una **base nueva** esto:

- Configura puerto **SIM** en `config_balanza`
- Inserta datos demo (vehículo `DEMO-001`, productos, chofer, proveedor, empresa)
- Muestra la contraseña del admin en consola (primer arranque)

## Variables

| Variable | Efecto |
|----------|--------|
| `PESAJE_MODO_DESARROLLO=1` | SIM + datos demo en DB nueva |
| `PESAJE_BALANZA_SIM=1` | Solo SIM en DB nueva |
| `PESAJE_DATOS_DEMO=1` | Solo datos demo en DB nueva |

## Sin cable RS232 (peso aleatorio automático)

En **Pesaje**, activá el switch **Conexión** para conectar. Si el puerto es `COM1` y no hay hardware, el backend **pasa a SIM** (peso aleatorio). Al **desactivar** el switch, la báscula se desconecta y **no** vuelve a encender sola (el poll solo refresca peso y etiquetas, no reconecta).

## Probar pesaje (flujo manual)

1. Login con `admin@sistema.com` (contraseña de consola si es DB nueva).
2. Contraseña → **sistema completo** → menú **Pesaje**.
3. Vehículo **DEMO-001** (o creá uno). Datos demo: `PESAJE_MODO_DESARROLLO=1` o `InstalarDatosDemo()`.
4. Capturar bruto/tara → registrar → finalizar.

## Base que ya existe (sin datos demo)

Desde consola del navegador de Wails (o añadir botón), binding:

- `InstalarDatosDemo()` — catálogos demo (no duplica si ya hay `DEMO-001`).
- `AsegurarBalanzaSim()` — fuerza puerto SIM en config.

Tras `wails dev`, regenerar bindings: `wails generate module` (expone los métodos nuevos en `frontend/wailsjs`).

## Sync con centralizador local

Copiá [`config.ejemplo.json`](config.ejemplo.json) a la carpeta de datos del sistema y ajustá:

```json
"url": "http://localhost:8080"
```

Levantá el servidor web y usá el mismo usuario web para login y sync.

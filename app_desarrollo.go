package main

import (
	"context"
	"os"

	"sistema-pesaje/internal/balanza"
	"sistema-pesaje/internal/datos"
)

// InstalarDatosDemo carga catálogos de laboratorio (idempotente). Útil en bases ya existentes.
func (a *App) InstalarDatosDemo() AccionDTO {
	if a.db == nil {
		return AccionDTO{OK: false, Aviso: &AvisoDTO{Titulo: "Demo", Mensaje: "Base no disponible.", EsError: true}}
	}
	ctx := context.Background()
	creado, err := datos.SembrarDatosDemo(ctx, a.db.Conn())
	if err != nil {
		return AccionDTO{OK: false, Aviso: &AvisoDTO{Titulo: "Demo", Mensaje: err.Error(), EsError: true}}
	}
	msg := "Los datos demo ya estaban instalados."
	if creado {
		msg = "Datos demo instalados: vehículo DEMO-001, productos, chofer y proveedor."
	}
	return AccionDTO{OK: true, Aviso: &AvisoDTO{Titulo: "Demo", Mensaje: msg}}
}

// ModoDesarrollo indica si la app se lanzó con variables de laboratorio.
func (a *App) ModoDesarrollo() bool {
	return datos.ModoDesarrolloActivo() || datos.DatosDemoActivos() || datos.BalanzaSimActivadaPorEntorno()
}

// AsegurarBalanzaSim configura puerto SIM si no hay fila (desarrollo).
func (a *App) AsegurarBalanzaSim() AbmResultadoDTO {
	if a.db == nil {
		return AbmResultadoDTO{OK: false, Mensaje: "Base no disponible.", EsError: true}
	}
	if os.Getenv("PESAJE_BALANZA_SIM") != "1" && !datos.ModoDesarrolloActivo() {
		return AbmResultadoDTO{OK: false, Mensaje: "Actívelo con PESAJE_MODO_DESARROLLO=1 o PESAJE_BALANZA_SIM=1.", EsError: true}
	}
	ctx := context.Background()
	var n int
	if err := a.db.Conn().QueryRowContext(ctx, `SELECT COUNT(*) FROM config_balanza`).Scan(&n); err != nil {
		return AbmResultadoDTO{OK: false, Mensaje: err.Error(), EsError: true}
	}
	cfg := balanza.ConfigPorDefecto()
	cfg.PuertoCOM = "SIM"
	if n == 0 {
		if err := datos.GuardarConfigBalanza(ctx, a.db.Conn(), cfg); err != nil {
			return AbmResultadoDTO{OK: false, Mensaje: err.Error(), EsError: true}
		}
		return AbmResultadoDTO{OK: true, Mensaje: "Báscula SIM configurada."}
	}
	if err := datos.GuardarConfigBalanza(ctx, a.db.Conn(), cfg); err != nil {
		return AbmResultadoDTO{OK: false, Mensaje: err.Error(), EsError: true}
	}
	return AbmResultadoDTO{OK: true, Mensaje: "Puerto actualizado a SIM."}
}

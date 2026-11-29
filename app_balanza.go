package main

import (
	"context"
	"strings"

	"sistema-pesaje/internal/balanza"
	"sistema-pesaje/internal/datos"
)

func (a *App) detenerBalanza() {
	if a.balanzaSvc != nil {
		a.balanzaSvc.Cerrar()
		a.balanzaSvc = nil
	}
}

func (a *App) crearLector(cfg balanza.Config) balanza.LectorPeso {
	if datos.UsarBalanzaSimulada(cfg) {
		return balanza.NuevaFuenteSimulada()
	}
	return balanza.NuevoLectorSerie(cfg)
}

func (a *App) iniciarBalanza(cfg balanza.Config) bool {
	a.detenerBalanza()
	lector := a.crearLector(cfg)
	svc := balanza.NuevoServicio(lector, cfg)
	svc.AlPeso(func(peso int) {
		a.muIntegrado.Lock()
		a.integrado.pesoVivo = peso
		a.muIntegrado.Unlock()
	})
	if !svc.Conectar() {
		a.detenerBalanza()
		return false
	}
	a.balanzaSvc = svc
	a.muIntegrado.Lock()
	a.integrado.conectado = true
	a.muIntegrado.Unlock()
	return true
}

// conectarBalanzaPreferida intenta serie; si falla COM*, pasa a SIM (peso aleatorio) para pruebas.
func (a *App) conectarBalanzaPreferida() bool {
	if a.db == nil {
		return false
	}
	ctx := context.Background()
	_ = datos.ForzarConfigBalanzaSIM(ctx, a.db.Conn())
	cfg := a.db.ObtenerConfigBalanza()
	if a.iniciarBalanza(cfg) {
		return true
	}
	if datos.UsarBalanzaSimulada(cfg) {
		return false
	}
	puerto := strings.ToUpper(strings.TrimSpace(cfg.PuertoCOM))
	if !strings.HasPrefix(puerto, "COM") {
		return false
	}
	cfg.PuertoCOM = "SIM"
	if err := datos.GuardarConfigBalanza(ctx, a.db.Conn(), cfg); err != nil {
		return false
	}
	return a.iniciarBalanza(cfg)
}

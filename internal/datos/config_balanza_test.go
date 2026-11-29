package datos

import (
	"os"
	"testing"

	"sistema-pesaje/internal/balanza"
)

func TestUsarBalanzaSimuladaPuertoSIM(t *testing.T) {
	cfg := balanza.ConfigPorDefecto()
	cfg.PuertoCOM = "SIM"
	if !UsarBalanzaSimulada(cfg) {
		t.Fatal("puerto SIM debe activar simulación")
	}
}

func TestUsarBalanzaSimuladaVariableEntorno(t *testing.T) {
	t.Setenv("PESAJE_BALANZA_SIM", "1")
	cfg := balanza.ConfigPorDefecto()
	cfg.PuertoCOM = "COM1"
	if !UsarBalanzaSimulada(cfg) {
		t.Fatal("PESAJE_BALANZA_SIM debe activar simulación")
	}
}

func TestUsarBalanzaSimuladaModoDesarrollo(t *testing.T) {
	t.Setenv("PESAJE_BALANZA_SIM", "")
	t.Setenv("PESAJE_MODO_DESARROLLO", "1")
	t.Cleanup(func() { _ = os.Unsetenv("PESAJE_MODO_DESARROLLO") })
	cfg := balanza.ConfigPorDefecto()
	if !UsarBalanzaSimulada(cfg) {
		t.Fatal("PESAJE_MODO_DESARROLLO debe activar simulación")
	}
}

func TestUsarBalanzaSimuladaHardwarePorDefecto(t *testing.T) {
	t.Setenv("PESAJE_BALANZA_SIM", "")
	cfg := balanza.ConfigPorDefecto()
	if UsarBalanzaSimulada(cfg) {
		t.Fatal("COM1 sin env no debe forzar simulación")
	}
}

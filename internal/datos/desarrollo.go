package datos

import "os"

// ModoDesarrolloActivo agrupa flags para pruebas sin hardware.
func ModoDesarrolloActivo() bool {
	return os.Getenv("PESAJE_MODO_DESARROLLO") == "1"
}

func DatosDemoActivos() bool {
	return ModoDesarrolloActivo() || os.Getenv("PESAJE_DATOS_DEMO") == "1"
}

func BalanzaSimActivadaPorEntorno() bool {
	return ModoDesarrolloActivo() || os.Getenv("PESAJE_BALANZA_SIM") == "1"
}

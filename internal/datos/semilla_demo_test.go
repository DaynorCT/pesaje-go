package datos

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestSembrarDatosDemoIdempotente(t *testing.T) {
	dir := t.TempDir()
	ruta := filepath.Join(dir, "pesaje.db")
	t.Setenv(PropiedadSistemaRuta, ruta)
	CerrarInstancia()
	db, err := ObtenerInstancia()
	if err != nil {
		t.Fatal(err)
	}
	defer CerrarInstancia()
	ctx := context.Background()
	c1, err := SembrarDatosDemo(ctx, db.Conn())
	if err != nil || !c1 {
		t.Fatalf("primera semilla c1=%v err=%v", c1, err)
	}
	c2, err := SembrarDatosDemo(ctx, db.Conn())
	if err != nil || c2 {
		t.Fatalf("segunda semilla c2=%v err=%v", c2, err)
	}
	n, err := db.Contar(ctx, `SELECT COUNT(*) FROM vehiculos WHERE placa = ?`, placaDemoVehiculo)
	if err != nil || n != 1 {
		t.Fatalf("vehiculo demo n=%d err=%v", n, err)
	}
}

func TestModoDesarrolloCargaDemoEnBaseNueva(t *testing.T) {
	t.Setenv("PESAJE_MODO_DESARROLLO", "1")
	t.Cleanup(func() { _ = os.Unsetenv("PESAJE_MODO_DESARROLLO") })
	dir := t.TempDir()
	ruta := filepath.Join(dir, "pesaje.db")
	t.Setenv(PropiedadSistemaRuta, ruta)
	CerrarInstancia()
	db, err := ObtenerInstancia()
	if err != nil {
		t.Fatal(err)
	}
	defer CerrarInstancia()
	n, err := db.Contar(context.Background(), `SELECT COUNT(*) FROM vehiculos WHERE placa = ?`, placaDemoVehiculo)
	if err != nil || n != 1 {
		t.Fatalf("auto demo n=%d err=%v", n, err)
	}
}

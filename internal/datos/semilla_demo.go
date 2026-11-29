package datos

import (
	"context"
	"database/sql"
	"fmt"
	"os"
)

const placaDemoVehiculo = "DEMO-001"

// SembrarDatosDemo inserta catálogos mínimos para probar Pesaje y ABM (idempotente).
// No marca pendiente_push: es solo para laboratorio local.
func SembrarDatosDemo(ctx context.Context, db *sql.DB) (creado bool, err error) {
	if db == nil {
		return false, fmt.Errorf("base no disponible")
	}
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM vehiculos WHERE placa = ?`, placaDemoVehiculo).Scan(&n); err != nil {
		return false, err
	}
	if n > 0 {
		return false, nil
	}
	fecha := Ahora()
	insertCat := func(tabla, nombre, desc string) error {
		_, err := db.ExecContext(ctx, fmt.Sprintf(`
INSERT INTO %s (nombre, descripcion, estado, pendiente_push, fecha_creacion, fecha_modificacion)
VALUES (?, ?, 'ACTIVO', 0, ?, ?)`, tabla), nombre, desc, fecha, fecha)
		return err
	}
	for _, row := range []struct{ tabla, nom, desc string }{
		{"productos", "Maíz", "Grano demo"},
		{"productos", "Soja", "Grano demo"},
		{"origenes", "Campo Norte", "Origen demo"},
		{"destinos", "Planta Central", "Destino demo"},
	} {
		if err := insertCat(row.tabla, row.nom, row.desc); err != nil {
			return false, err
		}
	}
	_, err = db.ExecContext(ctx, `
INSERT INTO vehiculos (placa, tipo_vehiculo, tara, estado, pendiente_push, fecha_creacion, fecha_modificacion)
VALUES (?, 'Camión', 8000, 'ACTIVO', 0, ?, ?)`, placaDemoVehiculo, fecha, fecha)
	if err != nil {
		return false, err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `
INSERT INTO personas (nombre, apellido_paterno, apellido_materno, ci, telefono, estado, fecha_creacion, fecha_modificacion)
VALUES (?, ?, ?, ?, ?, 'ACTIVO', ?, ?)`, "Juan", "Pérez", "Demo", "1234567", "70000001", fecha, fecha)
	if err != nil {
		return false, err
	}
	personaChofer, _ := res.LastInsertId()
	_, err = tx.ExecContext(ctx, `
INSERT INTO choferes (persona_id, licencia, telefono, estado, pendiente_push, fecha_creacion, fecha_modificacion)
VALUES (?, ?, ?, 'ACTIVO', 0, ?, ?)`, personaChofer, "LIC-DEMO-01", "70000001", fecha, fecha)
	if err != nil {
		return false, err
	}
	res, err = tx.ExecContext(ctx, `
INSERT INTO personas (nombre, apellido_paterno, apellido_materno, ci, telefono, estado, fecha_creacion, fecha_modificacion)
VALUES (?, ?, ?, ?, ?, 'ACTIVO', ?, ?)`, "María", "López", "", "7654321", "70000002", fecha, fecha)
	if err != nil {
		return false, err
	}
	personaProv, _ := res.LastInsertId()
	_, err = tx.ExecContext(ctx, `
INSERT INTO proveedores (persona_id, nombre_empresa, descripcion, estado, pendiente_push, fecha_creacion, fecha_modificacion)
VALUES (?, ?, ?, 'ACTIVO', 0, ?, ?)`, personaProv, "Transportes ACME", "Proveedor demo", fecha, fecha)
	if err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM empresas`).Scan(&n)
	if err != nil {
		return false, err
	}
	if n == 0 {
		_, err = db.ExecContext(ctx, `
INSERT INTO empresas (nombre_empresa, actividad_economica, correo_electronico, telefono, logo, estado, fecha_creacion, fecha_modificacion)
VALUES (?, ?, ?, ?, '', 'ACTIVO', ?, ?)`,
			"Planta Demo S.A.", "Pesaje industrial", "demo@planta.local", "44443333", fecha, fecha)
		if err != nil {
			return false, err
		}
	}
	fmt.Fprintf(os.Stderr, "[SistemaPesaje] Datos demo cargados (vehículo %s, catálogos, chofer/proveedor).\n", placaDemoVehiculo)
	return true, nil
}

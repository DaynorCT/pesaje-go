package sync

import (
	"strings"
	"testing"
)

func TestFusionarClientEventEnCatalogo(t *testing.T) {
	base := `{"id":7,"placa":"ABC123","estado":"ACTIVO"}`
	out, err := FusionarCampoJSON(base, "client_event_id", "catalogo-vehiculos-7")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"client_event_id":"catalogo-vehiculos-7"`) {
		t.Fatalf("sin client_event_id: %s", out)
	}
}

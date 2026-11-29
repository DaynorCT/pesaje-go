package sync

import "encoding/json"

// FusionarCampoJSON agrega o reemplaza una clave en un objeto JSON.
func FusionarCampoJSON(jsonBase, clave string, valor any) (string, error) {
	var m map[string]any
	if err := json.Unmarshal([]byte(jsonBase), &m); err != nil {
		return "", err
	}
	if m == nil {
		m = map[string]any{}
	}
	m[clave] = valor
	b, err := json.Marshal(m)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

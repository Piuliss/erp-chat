package contextmap

import (
	"encoding/json"
	"strings"
)

// Layer represents one of the five context-mapping layers from the MVP plan.
type Layer string

const (
	LayerConnection Layer = "connection"
	LayerConnector  Layer = "connector"
	LayerSchema     Layer = "schema"
	LayerSemantic   Layer = "semantic"
	LayerValidation Layer = "validation"
)

type State struct {
	Connection  map[string]interface{} `json:"connection"`
	Connector   map[string]interface{} `json:"connector"`
	Schema      map[string]interface{} `json:"schema"`
	Semantic    map[string]interface{} `json:"semantic"`
	Validation  map[string]interface{} `json:"validation"`
	CurrentStep string                 `json:"current_step"`
}

func DefaultState() State {
	return State{
		Connection:  map[string]interface{}{"status": "pending"},
		Connector:   map[string]interface{}{"status": "pending"},
		Schema:      map[string]interface{}{"status": "pending"},
		Semantic:    map[string]interface{}{"status": "pending"},
		Validation:  map[string]interface{}{"status": "pending"},
		CurrentStep: string(LayerConnection),
	}
}

func MergeLayer(st State, layer Layer, data map[string]interface{}) State {
	data["status"] = "done"
	switch layer {
	case LayerConnection:
		st.Connection = data
	case LayerConnector:
		st.Connector = data
	case LayerSchema:
		st.Schema = data
	case LayerSemantic:
		st.Semantic = data
	case LayerValidation:
		st.Validation = data
	}
	st.CurrentStep = string(NextLayer(layer))
	return st
}

func NextLayer(current Layer) Layer {
	order := []Layer{LayerConnection, LayerConnector, LayerSchema, LayerSemantic, LayerValidation}
	for i, l := range order {
		if l == current && i+1 < len(order) {
			return order[i+1]
		}
	}
	return LayerValidation
}

func BuildPromptContext(erp map[string]interface{}, page map[string]interface{}, catalogSummary string) string {
	var b strings.Builder
	if len(erp) > 0 {
		raw, _ := json.Marshal(erp)
		b.WriteString("ERP context: ")
		b.Write(raw)
		b.WriteString("\n")
	}
	if len(page) > 0 {
		raw, _ := json.Marshal(page)
		b.WriteString("Page context: ")
		b.Write(raw)
		b.WriteString("\n")
	}
	if catalogSummary != "" {
		b.WriteString("Catalog: ")
		b.WriteString(catalogSummary)
	}
	return b.String()
}

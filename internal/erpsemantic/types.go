package erpsemantic

import "github.com/Piuliss/erp-chat/internal/datasource"

type SemanticEntity struct {
	EntityType   string
	SchemaName   string
	TableName    string
	BusinessName string
	Module       string
	Description  string
	Synonyms     []string
	Columns      []datasource.ColumnMeta
	Status       string
}

type MetricDef struct {
	Name        string
	SQLTemplate string
	Module      string
	Description string
}

type Connector interface {
	Type() string
	ApplySemanticLayer(tables []datasource.TableMeta) []SemanticEntity
	DefaultMetrics() []MetricDef
}

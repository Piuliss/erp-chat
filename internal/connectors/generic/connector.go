package generic

import (
	"strings"

	"github.com/Piuliss/erp-chat/internal/datasource"
	"github.com/Piuliss/erp-chat/internal/erpsemantic"
)

type Connector struct{}

func New() *Connector { return &Connector{} }

func (c *Connector) Type() string { return "generic_pg" }

func (c *Connector) ApplySemanticLayer(tables []datasource.TableMeta) []erpsemantic.SemanticEntity {
	out := make([]erpsemantic.SemanticEntity, 0, len(tables))
	for _, t := range tables {
		out = append(out, erpsemantic.SemanticEntity{
			EntityType:   "table",
			SchemaName:   t.Schema,
			TableName:    t.Table,
			BusinessName: humanize(t.Table),
			Description:  "Auto-discovered table",
			Columns:      t.Columns,
			Status:       "discovered",
		})
	}
	return out
}

func (c *Connector) DefaultMetrics() []erpsemantic.MetricDef { return nil }

func humanize(s string) string {
	return strings.ReplaceAll(s, "_", " ")
}

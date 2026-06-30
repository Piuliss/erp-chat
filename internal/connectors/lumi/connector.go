package lumi

import (
	"strings"

	"github.com/Piuliss/erp-chat/internal/datasource"
	"github.com/Piuliss/erp-chat/internal/erpsemantic"
)

var manifest = map[string]entityDef{
	"sales_sale":            {BusinessName: "Venta", Module: "sales", Description: "Encabezado de venta", Synonyms: []string{"factura", "ticket"}, Status: "mapped"},
	"sales_saleitem":        {BusinessName: "Ítem de venta", Module: "sales", Description: "Línea de detalle de venta", Status: "mapped"},
	"sales_client":          {BusinessName: "Cliente", Module: "sales", Description: "Cliente del ERP", Status: "mapped"},
	"stock_product":         {BusinessName: "Producto", Module: "stock", Description: "Producto en inventario", Synonyms: []string{"artículo", "SKU"}, Status: "mapped"},
	"stock_stockbatch":      {BusinessName: "Lote de stock", Module: "stock", Description: "Lote con cantidad", Status: "mapped"},
	"stock_warehouse":       {BusinessName: "Almacén", Module: "stock", Description: "Depósito o sucursal", Status: "mapped"},
	"cashflow_cashregister": {BusinessName: "Caja", Module: "cashflow", Description: "Registro de caja", Status: "mapped"},
	"v_sales_daily":         {BusinessName: "Ventas diarias", Module: "sales", Description: "Ventas agregadas por día", Status: "approved"},
	"v_stock_current":       {BusinessName: "Stock actual", Module: "stock", Description: "Stock por producto y almacén", Status: "approved"},
	"v_sales_by_product":    {BusinessName: "Ventas por producto", Module: "sales", Description: "Ranking de productos vendidos", Status: "approved"},
	"v_cash_register_summary": {BusinessName: "Resumen de caja", Module: "cashflow", Description: "Cierres y movimientos de caja", Status: "approved"},
	"v_pharmacy_expiring":   {BusinessName: "Lotes por vencer", Module: "pharmacy", Description: "Lotes farmacia próximos a vencer", Status: "approved"},
}

type entityDef struct {
	BusinessName string
	Module       string
	Description  string
	Synonyms     []string
	Status       string
}

type Connector struct{}

func New() *Connector { return &Connector{} }

func (c *Connector) Type() string { return "lumi" }

func (c *Connector) ApplySemanticLayer(tables []datasource.TableMeta) []erpsemantic.SemanticEntity {
	out := make([]erpsemantic.SemanticEntity, 0, len(tables))
	for _, t := range tables {
		key := t.Table
		def, ok := manifest[key]
		if !ok {
			def = entityDef{
				BusinessName: humanize(t.Table),
				Module:       guessModule(t.Schema, t.Table),
				Description:  "Tabla Lumi auto-descubierta",
				Status:       "discovered",
			}
		}
		out = append(out, erpsemantic.SemanticEntity{
			EntityType:   "table",
			SchemaName:   t.Schema,
			TableName:    t.Table,
			BusinessName: def.BusinessName,
			Module:       def.Module,
			Description:  def.Description,
			Synonyms:     def.Synonyms,
			Columns:      t.Columns,
			Status:       def.Status,
		})
	}
	return out
}

func (c *Connector) DefaultMetrics() []erpsemantic.MetricDef {
	return []erpsemantic.MetricDef{
		{Name: "daily_sales", Module: "sales", Description: "Total ventas del día", SQLTemplate: "SELECT SUM(total) FROM lumi_analytics.v_sales_daily WHERE day = CURRENT_DATE"},
		{Name: "low_stock", Module: "stock", Description: "Productos con stock bajo", SQLTemplate: "SELECT * FROM lumi_analytics.v_stock_current WHERE qty < 10 LIMIT 50"},
	}
}

func guessModule(schema, table string) string {
	if schema == "lumi_analytics" {
		if strings.Contains(table, "sales") {
			return "sales"
		}
		if strings.Contains(table, "stock") {
			return "stock"
		}
	}
	if strings.HasPrefix(table, "sales_") {
		return "sales"
	}
	if strings.HasPrefix(table, "stock_") {
		return "stock"
	}
	if strings.HasPrefix(table, "cashflow_") {
		return "cashflow"
	}
	return "general"
}

func humanize(s string) string {
	s = strings.TrimPrefix(s, "v_")
	return strings.ReplaceAll(s, "_", " ")
}

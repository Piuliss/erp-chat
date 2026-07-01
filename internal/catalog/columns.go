package catalog

import (
	"encoding/json"
	"fmt"
	"strings"
)

type columnDef struct {
	Name             string `json:"name"`
	DataType         string `json:"data_type"`
	BusinessName     string `json:"business_name"`
	Description      string `json:"description"`
	IncludeInQueries *bool  `json:"include_in_queries"`
}

func filterColumnsForNL(columns json.RawMessage) []columnDef {
	if len(columns) == 0 {
		return nil
	}
	var cols []columnDef
	if err := json.Unmarshal(columns, &cols); err != nil {
		return nil
	}
	out := make([]columnDef, 0, len(cols))
	for _, c := range cols {
		if c.Name == "" {
			continue
		}
		if c.IncludeInQueries != nil && !*c.IncludeInQueries {
			continue
		}
		out = append(out, c)
	}
	return out
}

func formatEntitySchemaLine(e Entity) string {
	cols := filterColumnsForNL(e.Columns)
	var colParts []string
	for _, c := range cols {
		label := c.BusinessName
		if label == "" {
			label = c.Name
		}
		part := fmt.Sprintf("%s (%s)", label, c.DataType)
		if c.Description != "" {
			part += ": " + c.Description
		}
		colParts = append(colParts, part)
	}
	line := fmt.Sprintf("- %s.%s (%s): %s", e.SchemaName, e.TableName, e.BusinessName, e.Description)
	if len(colParts) > 0 {
		line += "\n  columns: " + strings.Join(colParts, "; ")
	}
	return line
}

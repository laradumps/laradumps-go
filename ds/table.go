package ds

import "sort"

func Table(rows []map[string]any) *Dump {
	return TableWithName("Table", rows)
}

func TableWithName(name string, rows []map[string]any) *Dump {
	client := New()
	if len(rows) == 0 {
		return &Dump{client: client}
	}

	if name == "" {
		name = "Table"
	}

	columns := extractColumns(rows)
	cellRows := make([][]any, 0, len(rows))
	for _, row := range rows {
		cells := make([]any, len(columns))
		for i, col := range columns {
			cells[i] = row[col]
		}
		cellRows = append(cellRows, cells)
	}

	var ui *UiV5
	if name != "Table" {
		ui = &UiV5{Label: name}
	}

	src := callerSource()
	ids := client.sendItems([]pendingItem{{
		itemType: "table",
		ui:       ui,
		body: map[string]any{
			"name":    name,
			"columns": columns,
			"rows":    cellRows,
		},
	}}, src)
	client.setLastIDs(ids)

	return &Dump{client: client, ids: ids}
}

func TablePairs(name string, pairs map[string]any) *Dump {
	client := New()
	if len(pairs) == 0 {
		return &Dump{client: client}
	}

	if name == "" {
		name = "Table"
	}

	keys := make([]string, 0, len(pairs))
	for k := range pairs {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	cellRows := make([][]any, 0, len(keys))
	for _, k := range keys {
		cellRows = append(cellRows, []any{k, pairs[k]})
	}

	var ui *UiV5
	if name != "Table" {
		ui = &UiV5{Label: name}
	}

	src := callerSource()
	ids := client.sendItems([]pendingItem{{
		itemType: "table",
		ui:       ui,
		body: map[string]any{
			"name":    name,
			"columns": []string{},
			"rows":    cellRows,
		},
	}}, src)
	client.setLastIDs(ids)

	return &Dump{client: client, ids: ids}
}

func extractColumns(rows []map[string]any) []string {
	seen := make(map[string]struct{})
	columns := make([]string, 0)
	for _, row := range rows {
		for k := range row {
			if _, ok := seen[k]; !ok {
				seen[k] = struct{}{}
				columns = append(columns, k)
			}
		}
	}
	sort.Strings(columns)
	return columns
}

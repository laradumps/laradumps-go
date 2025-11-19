package ds

func Table(rows []map[string]any) {
	client := New()

	if len(rows) == 0 {
		return
	}

	fields := extractFields(rows[0])

	data := map[string]any{
		"table": map[string]any{
			"fields": fields,
			"header": fields,
			"values": rows,
		},
	}

	client.send("table", data)
}

func extractFields(row map[string]any) []string {
	fields := make([]string, 0, len(row))
	for k := range row {
		fields = append(fields, k)
	}
	return fields
}

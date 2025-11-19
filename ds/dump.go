package ds

import "os"

func Ds(values ...any) {
	client := New()

	for _, v := range values {
		if isObject(v) {
			client.jsonSingle(v)
			continue
		}
		client.dumpSingle(v)
	}
}

func Dsd(values ...any) {
	Ds(values...)
	os.Exit(0)
}

func (c *Client) dumpSingle(value any) {
	data := map[string]any{
		"dump": map[string]any{
			"dump":             value,
			"original_content": value,
			"variable_type":    detectType(value),
		},
	}

	c.send("dump", data)
}

func isObject(v any) bool {
	switch v.(type) {
	case map[string]any:
		return true
	case []any:
		return true
	case struct{}:
		return true
	}

	kind := detectType(v)
	return kind == "object"
}

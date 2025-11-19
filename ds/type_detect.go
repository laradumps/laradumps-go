package ds

func detectType(v any) string {
	switch v.(type) {
	case string:
		return "string"
	case bool:
		return "boolean"
	case int, int8, int16, int32, int64:
		return "number"
	case float32, float64:
		return "number"
	case map[string]any, []any, struct{}:
		return "object"
	default:
		return "object"
	}
}

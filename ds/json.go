package ds

import "encoding/json"

func Json(value any) *Dump {
	client := New()
	src := callerSource()

	var payload any = value
	if raw, ok := value.(string); ok {
		var parsed any
		if err := json.Unmarshal([]byte(raw), &parsed); err == nil {
			payload = parsed
		}
	}

	ids := client.sendItems([]pendingItem{{
		itemType: "json",
		value:    value,
		body: map[string]any{
			"string": payload,
		},
	}}, src)
	client.setLastIDs(ids)

	return &Dump{client: client, ids: ids}
}

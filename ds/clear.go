package ds

func Clear() {
	client := New()
	client.sendItems([]pendingItem{{
		itemType: "clear",
		body:     map[string]any{},
	}}, nil)
}

package ds

func Label(label string) {
	client := New()

	data := map[string]any{
		"with_label": map[string]any{
			"label": label,
		},
	}

	client.send("label", data)
}

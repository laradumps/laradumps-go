package ds

func Screen(name string) {
	client := New()

	data := map[string]any{
		"screen": map[string]any{
			"screen_name": name,
			"raise_in":    0,
			"new_window":  false,
		},
	}

	client.send("screen", data)
}

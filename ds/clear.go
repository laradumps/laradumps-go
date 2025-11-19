package ds

func Clear() {
	client := New()

	data := map[string]any{
		"clear": map[string]any{},
	}

	client.send("clear", data)
}

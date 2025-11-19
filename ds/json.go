package ds

func (c *Client) jsonSingle(value any) {
	data := map[string]any{
		"json": map[string]any{
			"string": value,
		},
	}

	c.send("json", data)
}

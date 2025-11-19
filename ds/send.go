package ds

import (
	"bytes"
	"encoding/json"
	"net/http"
)

func (c *Client) send(t string, data map[string]any) {
	body := map[string]any{
		"id":               c.instanceID,
		"request_id":       c.requestID,
		"application_path": "",
		"auto_invoke_app":  "",
		"ide_handle": map[string]any{
			"separator":    "/",
			"line":         1,
			"real_path":    "Go",
			"class_name":   "Go",
			"project_path": "Go",
			"workdir":      "",
			"wsl_config":   "",
		},
		"type": t,
		"with_label": map[string]any{
			"label": "",
		},
		"to_screen": map[string]any{
			"screen_name": "home",
			"raise_in":    0,
			"new_window":  false,
		},
		"extra":        map[string]any{},
		"code_snippet": "",
	}

	for k, v := range data {
		body[k] = v
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return
	}

	req, err := http.NewRequest(http.MethodPost, c.serverURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return
	}

	req.Header.Set("Content-Type", "application/json")
	_, _ = c.httpClient.Do(req)
}

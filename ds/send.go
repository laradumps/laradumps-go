package ds

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"time"
	"unicode/utf16"

	"github.com/google/uuid"
)

const (
	contractVersion = 5
	clientName      = "laradumps-go"
)

type ProjectV5 struct {
	Name      string `json:"name,omitempty"`
	Path      string `json:"path,omitempty"`
	Workdir   string `json:"workdir,omitempty"`
	WSL       string `json:"wsl,omitempty"`
	Separator string `json:"separator,omitempty"`
}

type SourceV5 struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Fn   string `json:"fn,omitempty"`
}

type UiV5 struct {
	Screen string `json:"screen,omitempty"`
	Label  string `json:"label,omitempty"`
	Color  string `json:"color,omitempty"`
	Raise  bool   `json:"raise,omitempty"`
	Window bool   `json:"window,omitempty"`
}

type EnvelopeV5 struct {
	ID    string    `json:"id"`
	Type  string    `json:"type"`
	At    int64     `json:"at,omitempty"`
	Trace string    `json:"trace,omitempty"`
	Src   *SourceV5 `json:"src,omitempty"`
	Ui    *UiV5     `json:"ui,omitempty"`
	Body  any       `json:"body"`
}

type FrameV5 struct {
	V       int          `json:"v"`
	Client  string       `json:"client"`
	Project ProjectV5    `json:"project"`
	Items   []EnvelopeV5 `json:"items"`
}

type pendingItem struct {
	itemType string
	body     any
	value    any
	ui       *UiV5
}

func (c *Client) sendItems(pending []pendingItem, src *SourceV5) []string {
	if len(pending) == 0 {
		return nil
	}

	c.mu.Lock()
	autoInvoke := c.autoInvoke
	c.mu.Unlock()

	now := time.Now().UnixMilli()
	items := make([]EnvelopeV5, 0, len(pending))
	ids := make([]string, 0, len(pending))

	for _, entry := range pending {
		id := uuid.NewString()
		ids = append(ids, id)

		itemType, body := encodeBody(entry)
		ui := limitUi(entry.ui)
		if autoInvoke {
			if ui == nil {
				ui = &UiV5{Raise: true}
			} else {
				copyUi := *ui
				copyUi.Raise = true
				ui = &copyUi
			}
		}

		items = append(items, EnvelopeV5{
			ID:    id,
			Type:  itemType,
			At:    now,
			Trace: c.requestID,
			Src:   src,
			Ui:    ui,
			Body:  body,
		})
	}

	c.postItems(items)
	return ids
}

func (c *Client) sendPatch(refs []string, suffix string, set UiV5) {
	if len(refs) == 0 {
		return
	}

	set = *limitUi(&set)
	items := make([]EnvelopeV5, 0, len(refs))
	for _, ref := range refs {
		items = append(items, EnvelopeV5{
			ID:   ref + ":" + suffix,
			Type: "patch",
			Body: map[string]any{
				"ref": ref,
				"set": set,
			},
		})
	}

	c.postItems(items)
}

func encodeBody(entry pendingItem) (string, json.RawMessage) {
	raw, err := json.Marshal(entry.body)
	if err == nil {
		return entry.itemType, raw
	}

	value := entry.value
	if value == nil {
		value = entry.body
	}
	text := fmt.Sprintf("%+v", value)
	raw, _ = json.Marshal(map[string]any{
		"dump":             text,
		"original_content": text,
		"variable_type":    "string",
	})
	return "dump", raw
}

func limitUi(ui *UiV5) *UiV5 {
	if ui == nil {
		return nil
	}
	out := *ui
	out.Label = limitText(out.Label, 400)
	out.Screen = limitText(out.Screen, 120)
	out.Color = limitText(out.Color, 40)
	return &out
}

func limitText(text string, max int) string {
	units := 0
	for i, r := range text {
		units += len(utf16.Encode([]rune{r}))
		if units > max {
			return text[:i]
		}
	}
	return text
}

func (c *Client) postItems(items []EnvelopeV5) {
	c.mu.Lock()
	legacy := c.legacy
	host := c.host
	token := c.token
	project := c.project()
	requestID := c.requestID
	c.mu.Unlock()

	if legacy {
		c.postLegacy(host, token, project, requestID, items)
		return
	}

	frame := FrameV5{
		V:       contractVersion,
		Client:  clientName,
		Project: project,
		Items:   items,
	}

	status, ok := c.postJSON(host+"/v5/ingest", token, frame)
	if ok && status == http.StatusNotFound {
		c.mu.Lock()
		c.legacy = true
		c.mu.Unlock()
		c.postLegacy(host, token, project, requestID, items)
	}
}

func (c *Client) postLegacy(host, token string, project ProjectV5, requestID string, items []EnvelopeV5) {
	for _, item := range items {
		if item.Type == "patch" {
			bodyMap, _ := item.Body.(map[string]any)
			ref, _ := bodyMap["ref"].(string)
			set, _ := bodyMap["set"].(UiV5)
			if set.Label != "" {
				c.postJSON(host+"/api/dumps", token, legacyEnvelope(ref, requestID, project, item.Src, "label", map[string]any{
					"with_label": map[string]any{"label": set.Label},
				}))
			}
			if set.Color != "" {
				c.postJSON(host+"/api/dumps", token, legacyEnvelope(ref, requestID, project, item.Src, "color", map[string]any{
					"color": map[string]any{"color": set.Color},
				}))
			}
			if set.Screen != "" {
				c.postJSON(host+"/api/dumps", token, legacyEnvelope(ref, requestID, project, item.Src, "screen", map[string]any{
					"screen": map[string]any{"screen_name": set.Screen, "raise_in": 0, "new_window": set.Window},
				}))
			}
			continue
		}

		extra := map[string]any{item.Type: item.Body}
		if item.Ui != nil {
			if item.Ui.Label != "" {
				extra["with_label"] = map[string]any{"label": item.Ui.Label}
			}
			if item.Ui.Screen != "" {
				extra["to_screen"] = map[string]any{"screen_name": item.Ui.Screen, "raise_in": 0, "new_window": item.Ui.Window}
			}
		}
		c.postJSON(host+"/api/dumps", token, legacyEnvelope(item.ID, requestID, project, item.Src, item.Type, extra))
	}
}

func legacyEnvelope(id, requestID string, project ProjectV5, src *SourceV5, itemType string, extra map[string]any) map[string]any {
	file := "Go"
	line := 1
	if src != nil && src.File != "" {
		file = src.File
		line = src.Line
	}

	body := map[string]any{
		"id":               id,
		"request_id":       requestID,
		"application_path": project.Path,
		"auto_invoke_app":  false,
		"ide_handle": map[string]any{
			"separator":    string(filepath.Separator),
			"line":         line,
			"real_path":    file,
			"class_name":   filepath.Base(file),
			"project_path": project.Path,
			"workdir":      project.Workdir,
			"wsl_config":   project.WSL,
		},
		"type":       itemType,
		"with_label": map[string]any{"label": ""},
		"to_screen": map[string]any{
			"screen_name": "home",
			"raise_in":    0,
			"new_window":  false,
		},
		"extra":        map[string]any{},
		"code_snippet": "",
	}
	for k, v := range extra {
		body[k] = v
	}
	return body
}

func (c *Client) postJSON(url, token string, payload any) (int, bool) {
	jsonBody, err := json.Marshal(payload)
	if err != nil {
		return 0, false
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return 0, false
	}

	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("X-LaraDumps-Token", token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, false
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()

	return resp.StatusCode, true
}

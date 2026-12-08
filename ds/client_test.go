package ds

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf16"
	"unicode/utf8"
)

type recordedRequest struct {
	path  string
	token string
	body  map[string]any
}

func setupTestServer(t *testing.T, statusForV5 int) (*Client, *[]recordedRequest, *sync.Mutex) {
	t.Helper()

	var mu sync.Mutex
	var recorded []recordedRequest

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)

		mu.Lock()
		recorded = append(recorded, recordedRequest{
			path:  r.URL.Path,
			token: r.Header.Get("X-LaraDumps-Token"),
			body:  payload,
		})
		mu.Unlock()

		if r.URL.Path == "/v5/ingest" && statusForV5 != http.StatusOK {
			w.WriteHeader(statusForV5)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	client := newClient(Config{
		Host:        srv.URL,
		Token:       "test-token",
		ProjectPath: "/Users/ada/acme-shop",
	})
	return client, &recorded, &mu
}

func withSingleton(t *testing.T, c *Client) {
	t.Helper()
	prev := singleton
	once.Do(func() {})
	singleton = c
	t.Cleanup(func() {
		singleton = prev
	})
}

func TestV5FrameAndTypes(t *testing.T) {
	client, recorded, mu := setupTestServer(t, http.StatusOK)
	withSingleton(t, client)

	d := Ds("hello", 42, nil, uint(7), struct{ Name string }{"Luan"})
	d.Label("greeting").Green().Screen("custom")

	mu.Lock()
	defer mu.Unlock()

	if len(*recorded) != 4 {
		t.Fatalf("expected 4 requests, got %d", len(*recorded))
	}

	first := (*recorded)[0]
	if first.path != "/v5/ingest" {
		t.Fatalf("expected /v5/ingest, got %s", first.path)
	}
	if first.token != "test-token" {
		t.Fatalf("expected X-LaraDumps-Token test-token, got %q", first.token)
	}
	if first.body["v"] != float64(5) || first.body["client"] != "laradumps-go" {
		t.Fatalf("unexpected frame header: %+v", first.body)
	}

	items := first.body["items"].([]any)
	if len(items) != 5 {
		t.Fatalf("expected 5 items, got %d", len(items))
	}

	strItem := items[0].(map[string]any)
	if strItem["type"] != "dump" || strItem["body"].(map[string]any)["variable_type"] != "string" {
		t.Fatalf("unexpected string item: %+v", strItem)
	}
	nilItem := items[2].(map[string]any)
	if nilItem["type"] != "dump" || nilItem["body"].(map[string]any)["variable_type"] != "null" {
		t.Fatalf("unexpected nil item: %+v", nilItem)
	}
	uintItem := items[3].(map[string]any)
	if uintItem["type"] != "dump" || uintItem["body"].(map[string]any)["variable_type"] != "number" {
		t.Fatalf("unexpected uint item: %+v", uintItem)
	}
	structItem := items[4].(map[string]any)
	if structItem["type"] != "json" {
		t.Fatalf("expected struct to be json, got %v", structItem["type"])
	}
	if structItem["src"] == nil {
		t.Fatalf("expected src on item")
	}

	labelReq := (*recorded)[1]
	labelItems := labelReq.body["items"].([]any)
	if len(labelItems) != 5 {
		t.Fatalf("expected 5 patch items for label, got %d", len(labelItems))
	}
	firstPatch := labelItems[0].(map[string]any)
	if firstPatch["type"] != "patch" {
		t.Fatalf("expected patch type, got %v", firstPatch["type"])
	}
	patchBody := firstPatch["body"].(map[string]any)
	if patchBody["ref"] != strItem["id"] {
		t.Fatalf("expected patch ref %v, got %v", strItem["id"], patchBody["ref"])
	}
	if patchBody["set"].(map[string]any)["label"] != "greeting" {
		t.Fatalf("unexpected label patch: %+v", patchBody)
	}
}

func TestTopLevelLabelScreenTableAndClear(t *testing.T) {
	client, recorded, mu := setupTestServer(t, http.StatusOK)
	withSingleton(t, client)

	Ds("val")
	Label("top-label")
	Screen("top-screen")
	Table([]map[string]any{
		{"Name": "Alice", "Age": 30},
		{"Name": "Bob", "Role": "admin"},
	})
	TablePairs("Metrics", map[string]any{"b": 2, "a": 1})
	Clear()

	mu.Lock()
	defer mu.Unlock()

	if len(*recorded) != 6 {
		t.Fatalf("expected 6 requests, got %d", len(*recorded))
	}

	dumpID := (*recorded)[0].body["items"].([]any)[0].(map[string]any)["id"]

	topLabel := (*recorded)[1].body["items"].([]any)[0].(map[string]any)
	if topLabel["type"] != "patch" || topLabel["body"].(map[string]any)["ref"] != dumpID {
		t.Fatalf("expected top-level Label to patch %v, got %+v", dumpID, topLabel)
	}

	topScreen := (*recorded)[2].body["items"].([]any)[0].(map[string]any)
	if topScreen["type"] != "patch" || topScreen["body"].(map[string]any)["set"].(map[string]any)["screen"] != "top-screen" {
		t.Fatalf("unexpected top-level Screen patch: %+v", topScreen)
	}

	tableItem := (*recorded)[3].body["items"].([]any)[0].(map[string]any)
	if tableItem["type"] != "table" {
		t.Fatalf("expected table item, got %v", tableItem["type"])
	}
	tableBody := tableItem["body"].(map[string]any)
	cols := tableBody["columns"].([]any)
	if len(cols) != 3 || cols[0] != "Age" || cols[1] != "Name" || cols[2] != "Role" {
		t.Fatalf("expected sorted columns [Age Name Role], got %+v", cols)
	}

	pairsItem := (*recorded)[4].body["items"].([]any)[0].(map[string]any)
	pairsBody := pairsItem["body"].(map[string]any)
	if pairsBody["name"] != "Metrics" || len(pairsBody["columns"].([]any)) != 0 {
		t.Fatalf("unexpected TablePairs body: %+v", pairsBody)
	}

	clearItem := (*recorded)[5].body["items"].([]any)[0].(map[string]any)
	if clearItem["type"] != "clear" {
		t.Fatalf("expected clear item, got %v", clearItem["type"])
	}
}

func TestFallbackToV4On404(t *testing.T) {
	client, recorded, mu := setupTestServer(t, http.StatusNotFound)
	withSingleton(t, client)

	Ds("legacy-1")
	Ds("legacy-2")

	mu.Lock()
	defer mu.Unlock()

	if len(*recorded) != 3 {
		t.Fatalf("expected 3 requests (404 + v4 fallback + cached v4), got %d", len(*recorded))
	}
	if (*recorded)[0].path != "/v5/ingest" || (*recorded)[1].path != "/api/dumps" || (*recorded)[2].path != "/api/dumps" {
		t.Fatalf("unexpected fallback paths: %s, %s, %s", (*recorded)[0].path, (*recorded)[1].path, (*recorded)[2].path)
	}
}

func TestUnencodableValuesStillArriveAsText(t *testing.T) {
	client, recorded, mu := setupTestServer(t, http.StatusOK)
	withSingleton(t, client)

	Ds(math.NaN(), map[string]any{"ch": make(chan int)}, "ok")

	mu.Lock()
	defer mu.Unlock()

	if len(*recorded) != 1 {
		t.Fatalf("expected 1 request, got %d", len(*recorded))
	}
	items := (*recorded)[0].body["items"].([]any)
	if len(items) != 3 {
		t.Fatalf("expected 3 items, got %d", len(items))
	}
	nan := items[0].(map[string]any)["body"].(map[string]any)
	if nan["dump"] != "NaN" || nan["variable_type"] != "number" {
		t.Fatalf("unexpected NaN body: %+v", nan)
	}
	ch := items[1].(map[string]any)
	if ch["type"] != "dump" || !strings.HasPrefix(ch["body"].(map[string]any)["dump"].(string), "map[ch:0x") {
		t.Fatalf("expected chan map to fall back to a text dump, got %+v", ch)
	}
	if items[2].(map[string]any)["body"].(map[string]any)["dump"] != "ok" {
		t.Fatalf("expected the encodable value untouched, got %+v", items[2])
	}
}

func TestLabelsAreCutToTheContractLimit(t *testing.T) {
	client, recorded, mu := setupTestServer(t, http.StatusOK)
	withSingleton(t, client)

	Ds("x").Label(strings.Repeat("é", 500)).Screen(strings.Repeat("s", 200))
	TableWithName(strings.Repeat("😀", 300), []map[string]any{{"a": 1}})

	mu.Lock()
	defer mu.Unlock()

	label := (*recorded)[1].body["items"].([]any)[0].(map[string]any)["body"].(map[string]any)["set"].(map[string]any)["label"].(string)
	if utf8.RuneCountInString(label) != 400 {
		t.Fatalf("expected 400 runes, got %d", utf8.RuneCountInString(label))
	}
	screen := (*recorded)[2].body["items"].([]any)[0].(map[string]any)["body"].(map[string]any)["set"].(map[string]any)["screen"].(string)
	if len(screen) != 120 {
		t.Fatalf("expected screen cut to 120, got %d", len(screen))
	}
	tableLabel := (*recorded)[3].body["items"].([]any)[0].(map[string]any)["ui"].(map[string]any)["label"].(string)
	if len(utf16.Encode([]rune(tableLabel))) != 400 {
		t.Fatalf("expected 400 UTF-16 units, got %d", len(utf16.Encode([]rune(tableLabel))))
	}
}

func TestConcurrentHandlersKeepEveryDumpAndItsLabel(t *testing.T) {
	client, recorded, mu := setupTestServer(t, http.StatusOK)
	withSingleton(t, client)

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if i%10 == 0 {
				Configure(Config{AutoInvoke: i%20 == 0})
			}
			Ds(fmt.Sprintf("req-%d", i)).Label(fmt.Sprintf("label-%d", i))
		}(i)
	}
	wg.Wait()

	mu.Lock()
	defer mu.Unlock()

	dumps := map[string]string{}
	labels := map[string]string{}
	for _, req := range *recorded {
		item := req.body["items"].([]any)[0].(map[string]any)
		body := item["body"].(map[string]any)
		if item["type"] == "patch" {
			labels[body["ref"].(string)] = body["set"].(map[string]any)["label"].(string)
			continue
		}
		dumps[item["id"].(string)] = body["dump"].(string)
	}
	if len(dumps) != 50 || len(labels) != 50 {
		t.Fatalf("expected 50 dumps and 50 labels, got %d and %d", len(dumps), len(labels))
	}
	for id, value := range dumps {
		if labels[id] != strings.Replace(value, "req-", "label-", 1) {
			t.Fatalf("label %q landed on dump %q", labels[id], value)
		}
	}
}

func TestUnreachableAppDoesNotBlockOrPanic(t *testing.T) {
	client := newClient(Config{Host: "http://127.0.0.1:1"})
	withSingleton(t, client)

	start := time.Now()
	Ds("nobody listening").Label("x")
	Clear()
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("expected refused connections to return fast, took %s", elapsed)
	}
}

func TestDefaultClientSendsNoProjectPath(t *testing.T) {
	t.Setenv("LARADUMPS_PROJECT_PATH", "")
	c := newClient(Config{Host: "http://127.0.0.1:1", ProjectPath: os.Getenv("LARADUMPS_PROJECT_PATH")})
	body, _ := json.Marshal(c.project())
	if strings.Contains(string(body), `"path"`) {
		t.Fatalf("expected no project path without LARADUMPS_PROJECT_PATH, got %s", body)
	}
}

package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/txlog/agent/dnf"
	"github.com/txlog/agent/host"
)

// serve starts a server that answers /v1/version with version and records
// the headers of the last request.
func serve(t *testing.T, version string) (*httptest.Server, *http.Header) {
	var headers http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		headers = r.Header.Clone()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"version":"` + version + `"}`))
	}))
	t.Cleanup(srv.Close)
	return srv, &headers
}

func TestAuthentication(t *testing.T) {
	tests := []struct {
		name          string
		auth          Auth
		apiKey        string
		authorization bool
	}{
		{name: "api key wins over basic auth", auth: Auth{APIKey: "txlog_key", Username: "u", Password: "p"}, apiKey: "txlog_key"},
		{name: "basic auth", auth: Auth{Username: "u", Password: "p"}, authorization: true},
		{name: "no auth", auth: Auth{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, headers := serve(t, "1.0.0")
			if _, err := New(srv.URL, tt.auth).Version(); err != nil {
				t.Fatal(err)
			}
			if got := headers.Get("X-API-Key"); got != tt.apiKey {
				t.Errorf("X-API-Key = %q, want %q", got, tt.apiKey)
			}
			if got := headers.Get("Authorization") != ""; got != tt.authorization {
				t.Errorf("Authorization sent = %v, want %v", got, tt.authorization)
			}
		})
	}
}

func TestRequireVersion(t *testing.T) {
	tests := map[string]bool{
		"1.14.0":  true,
		"1.14.1":  true,
		"2.0.0":   true,
		"27.01.0": true,
		"1.13.99": false,
		"1.0.0":   false,
		"invalid": false,
		"":        false,
	}
	for version, ok := range tests {
		srv, _ := serve(t, version)
		if err := New(srv.URL, Auth{}).RequireVersion(MinVersionAPIKey); (err == nil) != ok {
			t.Errorf("server %q: RequireVersion(%s) = %v, want ok %v", version, MinVersionAPIKey, err, ok)
		}
	}
}

// TestSendTransaction pins the JSON the server stores a transaction from.
func TestSendTransaction(t *testing.T) {
	var query url.Values
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.Query()
		json.NewDecoder(r.Body).Decode(&body)
	}))
	defer srv.Close()

	transaction := dnf.Transaction{
		Entry:           dnf.Entry{ID: 7, Actions: "Install", Altered: "1"},
		BeginTime:       "2026-05-12T15:14:26-03:00",
		ScriptletOutput: []string{"a", "b"},
		Packages:        []dnf.Package{{Action: "Removed", Name: "bar", FromRepo: "System"}},
	}
	h := host.Identity{MachineID: "m1", Hostname: "h1"}
	if err := New(srv.URL, Auth{}).SendTransaction(h, transaction); err != nil {
		t.Fatal(err)
	}

	if query.Get("replace") != "true" {
		t.Errorf("replace = %q, want true", query.Get("replace"))
	}
	for key, want := range map[string]any{
		"transaction_id":   "7",
		"machine_id":       "m1",
		"hostname":         "h1",
		"actions":          "Install",
		"altered":          "1",
		"begin_time":       "2026-05-12T15:14:26-03:00",
		"scriptlet_output": "a\nb",
	} {
		if body[key] != want {
			t.Errorf("%s = %#v, want %#v", key, body[key], want)
		}
	}
	items, _ := body["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["from_repo"] != "System" {
		t.Errorf("items = %#v", body["items"])
	}
}

func TestSaveExecutionSendsNeedsRestartingOnlyWhenSet(t *testing.T) {
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body = nil
		json.NewDecoder(r.Body).Decode(&body)
	}))
	defer srv.Close()
	client := New(srv.URL, Auth{})

	if err := client.SaveExecution(host.Identity{}, Execution{Success: true, Sent: 2}); err != nil {
		t.Fatal(err)
	}
	if _, found := body["needs_restarting"]; found {
		t.Error("needs_restarting sent although unset")
	}
	if body["transactions_sent"] != 2.0 || body["success"] != true {
		t.Errorf("body = %#v", body)
	}

	restart := false
	if err := client.SaveExecution(host.Identity{}, Execution{NeedsRestarting: &restart, RestartingReason: "ok"}); err != nil {
		t.Fatal(err)
	}
	if body["needs_restarting"] != false || body["restarting_reason"] != "ok" {
		t.Errorf("body = %#v", body)
	}
}

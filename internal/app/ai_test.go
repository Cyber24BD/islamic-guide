package app_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"islamic-guide/internal/ai"
)

type mockLLM struct {
	mu        sync.Mutex
	responses []string
	requests  []map[string]any
	calls     int
}

func (m *mockLLM) handler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/v1/models" && r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"test-model","display_name":"Test Model","context_length":32000},{"id":"other-model"}]}`))
		return
	}
	if r.URL.Path != "/v1/chat/completions" || r.Method != http.MethodPost {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":{"message":"not found"}}`))
		return
	}
	var req map[string]any
	_ = json.NewDecoder(r.Body).Decode(&req)
	m.mu.Lock()
	m.requests = append(m.requests, req)
	idx := m.calls
	m.calls++
	body := ""
	if idx < len(m.responses) {
		body = m.responses[idx]
	}
	m.mu.Unlock()
	w.Header().Set("Content-Type", "text/event-stream")
	_, _ = w.Write([]byte(body))
}

func (m *mockLLM) request(i int) map[string]any {
	m.mu.Lock()
	defer m.mu.Unlock()
	if i < 0 || i >= len(m.requests) {
		return nil
	}
	return m.requests[i]
}

func (m *mockLLM) callCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.calls
}

func sseLine(v any) string {
	b, _ := json.Marshal(v)
	return "data: " + string(b) + "\n\n"
}

func sseText(parts ...string) string {
	var b strings.Builder
	for _, p := range parts {
		b.WriteString(sseLine(map[string]any{"choices": []any{map[string]any{"index": 0, "delta": map[string]any{"content": p}}}}))
	}
	b.WriteString(sseLine(map[string]any{"choices": []any{map[string]any{"index": 0, "delta": map[string]any{}, "finish_reason": "stop"}}}))
	b.WriteString("data: [DONE]\n\n")
	return b.String()
}

func sseTool(id, name string, args any) string {
	argJSON, _ := json.Marshal(args)
	chunk := map[string]any{"choices": []any{map[string]any{"index": 0, "delta": map[string]any{
		"tool_calls": []any{map[string]any{"index": 0, "id": id, "type": "function",
			"function": map[string]any{"name": name, "arguments": string(argJSON)}}},
	}}}}
	fin := map[string]any{"choices": []any{map[string]any{"index": 0, "delta": map[string]any{}, "finish_reason": "tool_calls"}}}
	return sseLine(chunk) + sseLine(fin) + "data: [DONE]\n\n"
}

func newMockProvider(t *testing.T, rt interface {
	CreateProvider(ai.ProviderInput) (ai.Provider, error)
}, baseURL, key, model string) ai.Provider {
	t.Helper()
	p, err := rt.CreateProvider(ai.ProviderInput{Name: "Mock Provider", BaseURL: baseURL, APIKey: key, DefaultModel: model, Enabled: true})
	if err != nil {
		t.Fatalf("create provider: %v", err)
	}
	return p
}

func TestAIKeyRoutePresetAndProviderSecrets(t *testing.T) {
	rt := startTestRuntime(t)
	providers, err := rt.AI.ListProviders()
	if err != nil {
		t.Fatal(err)
	}
	if len(providers) != 1 {
		t.Fatalf("providers = %+v", providers)
	}
	preset := providers[0]
	if preset.Name != ai.KeyRouteName || preset.BaseURL != ai.KeyRouteBaseURL || preset.DefaultModel != ai.KeyRouteModel ||
		!preset.IsKeyRoutePreset || !preset.Enabled || preset.HasKey {
		t.Fatalf("keyroute preset = %+v", preset)
	}
	created, err := rt.AI.CreateProvider(ai.ProviderInput{Name: "My Provider", BaseURL: "https://api.example.com/v1/", APIKey: "sk-super-secret-value", DefaultModel: "gpt-x", Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if !created.HasKey || created.BaseURL != "https://api.example.com/v1" || created.IsKeyRoutePreset {
		t.Fatalf("created = %+v", created)
	}
	raw, _ := json.Marshal(created)
	if strings.Contains(string(raw), "sk-super-secret") || strings.Contains(string(raw), "ai_provider_") || !strings.Contains(string(raw), `"hasKey":true`) {
		t.Fatalf("provider json leaks key or misses hasKey: %s", raw)
	}
	var keyRef string
	if err := rt.Store.DB().QueryRow(`SELECT key_ref FROM ai_providers WHERE id=?`, created.ID).Scan(&keyRef); err != nil {
		t.Fatal(err)
	}
	if keyRef != "ai_provider_"+fmt.Sprint(created.ID) {
		t.Fatalf("key_ref = %q", keyRef)
	}
	secret, err := rt.Secrets.Get(keyRef)
	if err != nil || secret != "sk-super-secret-value" {
		t.Fatalf("secret = %q err=%v", secret, err)
	}
	var leaks int
	if err := rt.Store.DB().QueryRow(`SELECT COUNT(*) FROM ai_providers WHERE name LIKE '%sk-super%' OR base_url LIKE '%sk-super%' OR default_model LIKE '%sk-super%' OR key_ref LIKE '%sk-super%'`).Scan(&leaks); err != nil || leaks != 0 {
		t.Fatalf("secret leaked into db: leaks=%d err=%v", leaks, err)
	}

	// Updating without a key keeps the stored secret.
	updated, err := rt.AI.UpdateProvider(created.ID, ai.ProviderInput{Name: "My Provider 2", BaseURL: "https://api.example.com/v2", DefaultModel: "gpt-y", Enabled: false})
	if err != nil || !updated.HasKey || updated.Enabled || updated.Name != "My Provider 2" {
		t.Fatalf("updated = %+v err=%v", updated, err)
	}
	if secret, _ := rt.Secrets.Get(keyRef); secret != "sk-super-secret-value" {
		t.Fatalf("secret after keep-update = %q", secret)
	}
	// Clearing removes it.
	cleared, err := rt.AI.UpdateProvider(created.ID, ai.ProviderInput{Name: "My Provider 2", BaseURL: "https://api.example.com/v2", ClearKey: true})
	if err != nil || cleared.HasKey {
		t.Fatalf("cleared = %+v err=%v", cleared, err)
	}
	if rt.Secrets.Has(keyRef) {
		t.Fatal("secret should be deleted after clear")
	}
	// SetProviderKey stores and clears.
	if _, err := rt.AI.SetProviderKey(created.ID, "sk-second"); err != nil {
		t.Fatal(err)
	}
	if p, _ := rt.AI.GetProvider(created.ID); !p.HasKey {
		t.Fatal("HasKey should be true after SetProviderKey")
	}
	if got, _ := rt.Secrets.Get(keyRef); got != "sk-second" {
		t.Fatalf("secret = %q", got)
	}
	if p, err := rt.AI.SetProviderKey(created.ID, ""); err != nil || p.HasKey {
		t.Fatalf("clear via SetProviderKey = %+v err=%v", p, err)
	}
	if p, err := rt.AI.SetDefaultModel(created.ID, "gpt-z"); err != nil || p.DefaultModel != "gpt-z" {
		t.Fatalf("set default model = %+v err=%v", p, err)
	}

	// Validation.
	for _, in := range []ai.ProviderInput{
		{Name: "", BaseURL: "https://x.test/v1"},
		{Name: "x", BaseURL: "ftp://x.test"},
		{Name: "x", BaseURL: "http://"},
		{Name: strings.Repeat("ক", 81), BaseURL: "https://x.test/v1"},
	} {
		if _, err := rt.AI.CreateProvider(in); !errors.Is(err, ai.ErrProviderValidation) {
			t.Errorf("CreateProvider(%+v) err = %v", in, err)
		}
	}
	if _, err := rt.AI.GetProvider(9999); !errors.Is(err, ai.ErrProviderNotFound) {
		t.Fatalf("missing provider err = %v", err)
	}

	// Delete removes the provider, models and secret.
	if _, err := rt.AI.SetProviderKey(created.ID, "sk-third"); err != nil {
		t.Fatal(err)
	}
	if err := rt.AI.DeleteProvider(created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := rt.AI.GetProvider(created.ID); !errors.Is(err, ai.ErrProviderNotFound) {
		t.Fatalf("deleted provider err = %v", err)
	}
	if rt.Secrets.Has(keyRef) {
		t.Fatal("secret should be removed with provider")
	}
	// Preset seeding is idempotent.
	if err := rt.AI.EnsureKeyRoutePreset(); err != nil {
		t.Fatal(err)
	}
	if list, _ := rt.AI.ListProviders(); len(list) != 1 {
		t.Fatalf("preset duplicated: %+v", list)
	}
}

func TestAIProviderConnectionAndModels(t *testing.T) {
	rt := startTestRuntime(t)
	mock := &mockLLM{}
	srv := httptest.NewServer(http.HandlerFunc(mock.handler))
	defer srv.Close()
	prov, err := rt.AI.CreateProvider(ai.ProviderInput{Name: "Mock", BaseURL: srv.URL + "/v1", APIKey: "sk-test", DefaultModel: "test-model", Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	res, err := rt.AI.TestProvider(prov.ID)
	if err != nil || !res.OK || res.ModelCount != 2 || res.Message == "" || res.CheckedAt == "" {
		t.Fatalf("test result = %+v err=%v", res, err)
	}
	models, err := rt.AI.FetchModels(prov.ID)
	if err != nil || len(models) != 2 {
		t.Fatalf("models = %+v err=%v", models, err)
	}
	byID := map[string]ai.Model{}
	for _, m := range models {
		byID[m.ModelID] = m
	}
	if m := byID["test-model"]; m.DisplayName != "Test Model" || m.ContextLimit != 32000 || !m.Enabled || !m.SupportsTools {
		t.Fatalf("test-model = %+v", m)
	}
	if _, ok := byID["other-model"]; !ok {
		t.Fatalf("other-model missing: %+v", models)
	}

	// A 500 from the provider is reported as a structured failure, not an error.
	failing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
		_, _ = w.Write([]byte(`{"error":{"message":"boom"}}`))
	}))
	defer failing.Close()
	bad, _ := rt.AI.CreateProvider(ai.ProviderInput{Name: "Bad", BaseURL: failing.URL + "/v1", DefaultModel: "x"})
	badRes, err := rt.AI.TestProvider(bad.ID)
	if err != nil || badRes.OK || badRes.ErrorCode != "server" || badRes.Message == "" {
		t.Fatalf("bad test result = %+v err=%v", badRes, err)
	}
	if _, err := rt.AI.FetchModels(bad.ID); err == nil {
		t.Fatal("FetchModels on failing provider should error")
	}
	if _, err := rt.AI.ListModels(9999); !errors.Is(err, ai.ErrProviderNotFound) {
		t.Fatalf("ListModels missing provider err = %v", err)
	}
}

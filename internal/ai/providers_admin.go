package ai

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"islamic-guide/internal/ai/providers"
	"islamic-guide/internal/kernel/secrets"
)

// KeyRoute preset constants (docs/BACKEND.md §6.1).
const (
	KeyRouteName    = "KeyRoute"
	KeyRouteBaseURL = "http://127.0.0.1:11435/v1"
	KeyRouteModel   = "auto"
)

var (
	// ErrProviderNotFound marks a missing provider row.
	ErrProviderNotFound = errors.New("ai: provider not found")
	// ErrProviderValidation marks invalid provider input.
	ErrProviderValidation = errors.New("ai: validation error")
)

// Provider is the public view of an ai_providers row. Secret values are never included.
type Provider struct {
	ID               int64  `json:"id"`
	Name             string `json:"name"`
	BaseURL          string `json:"baseUrl"`
	KeyRef           string `json:"-"`
	DefaultModel     string `json:"defaultModel"`
	Enabled          bool   `json:"enabled"`
	IsKeyRoutePreset bool   `json:"isKeyRoutePreset"`
	HasKey           bool   `json:"hasKey"`
	CreatedAt        string `json:"createdAt"`
	UpdatedAt        string `json:"updatedAt"`
}

// ProviderInput is the create/update payload. Empty APIKey keeps the stored key.
type ProviderInput struct {
	Name         string `json:"name"`
	BaseURL      string `json:"baseUrl"`
	APIKey       string `json:"apiKey"`
	DefaultModel string `json:"defaultModel"`
	Enabled      bool   `json:"enabled"`
	ClearKey     bool   `json:"clearKey"`
}

// Model is the public view of an ai_models row.
type Model struct {
	ID            int64  `json:"id"`
	ProviderID    int64  `json:"providerId"`
	ModelID       string `json:"modelId"`
	DisplayName   string `json:"displayName"`
	Enabled       bool   `json:"enabled"`
	SupportsTools bool   `json:"supportsTools"`
	ContextLimit  int    `json:"contextLimit"`
	FetchedAt     string `json:"fetchedAt"`
}

// ConnectionTest is the result of a provider connection test.
type ConnectionTest struct {
	OK         bool   `json:"ok"`
	ModelCount int    `json:"modelCount"`
	ErrorCode  string `json:"errorCode,omitempty"`
	Message    string `json:"message"`
	CheckedAt  string `json:"checkedAt"`
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func normalizeBaseURL(raw string) (string, error) {
	raw = strings.TrimRight(strings.TrimSpace(raw), "/")
	if raw == "" || len(raw) > 300 {
		return "", fmt.Errorf("%w: base URL is required", ErrProviderValidation)
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("%w: base URL must start with http:// or https://", ErrProviderValidation)
	}
	return raw, nil
}

func (s *Service) scanProvider(sc interface{ Scan(...any) error }) (Provider, error) {
	var p Provider
	var enabled, preset int
	err := sc.Scan(&p.ID, &p.Name, &p.BaseURL, &p.KeyRef, &p.DefaultModel, &enabled, &preset, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Provider{}, ErrProviderNotFound
		}
		return Provider{}, err
	}
	p.Enabled = enabled != 0
	p.IsKeyRoutePreset = preset != 0
	p.HasKey = p.KeyRef != "" && s.sec != nil && s.sec.Has(p.KeyRef)
	return p, nil
}

func (s *Service) getProvider(id int64) (Provider, error) {
	row := s.st.DB().QueryRow(`SELECT id, name, base_url, key_ref, default_model, enabled, is_keyroute_preset, created_at, updated_at FROM ai_providers WHERE id=?`, id)
	p, err := s.scanProvider(row)
	if err != nil {
		return Provider{}, err
	}
	return p, nil
}

// ListProviders returns all providers ordered by id.
func (s *Service) ListProviders() ([]Provider, error) {
	rows, err := s.st.DB().Query(`SELECT id, name, base_url, key_ref, default_model, enabled, is_keyroute_preset, created_at, updated_at FROM ai_providers ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Provider{}
	for rows.Next() {
		p, err := s.scanProvider(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// GetProvider returns one provider.
func (s *Service) GetProvider(id int64) (Provider, error) { return s.getProvider(id) }

func (s *Service) validateProviderInput(in ProviderInput) (ProviderInput, error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || utf8.RuneCountInString(in.Name) > 80 {
		return in, fmt.Errorf("%w: name must be 1-80 characters", ErrProviderValidation)
	}
	base, err := normalizeBaseURL(in.BaseURL)
	if err != nil {
		return in, err
	}
	in.BaseURL = base
	in.DefaultModel = strings.TrimSpace(in.DefaultModel)
	if utf8.RuneCountInString(in.DefaultModel) > 120 {
		return in, fmt.Errorf("%w: model id is too long", ErrProviderValidation)
	}
	in.APIKey = strings.TrimSpace(in.APIKey)
	if len(in.APIKey) > 500 {
		return in, fmt.Errorf("%w: API key is too long", ErrProviderValidation)
	}
	return in, nil
}

func (s *Service) applyKey(id int64, keyRef, apiKey string, clear bool) (string, error) {
	ref := secrets.AIProviderKey(id)
	if clear {
		if s.sec != nil {
			_ = s.sec.Delete(ref)
		}
		if keyRef != "" && keyRef != ref && s.sec != nil {
			_ = s.sec.Delete(keyRef)
		}
		return "", nil
	}
	if apiKey == "" {
		return keyRef, nil
	}
	if s.sec == nil {
		return keyRef, errors.New("ai: secret store is not configured")
	}
	if err := s.sec.Set(ref, apiKey); err != nil {
		return keyRef, err
	}
	if keyRef != "" && keyRef != ref {
		_ = s.sec.Delete(keyRef)
	}
	return ref, nil
}

// CreateProvider inserts a provider and stores its API key in the secret store.
func (s *Service) CreateProvider(in ProviderInput) (Provider, error) {
	in, err := s.validateProviderInput(in)
	if err != nil {
		return Provider{}, err
	}
	now := s.stamp()
	res, err := s.st.DB().Exec(`INSERT INTO ai_providers(name, base_url, key_ref, default_model, enabled, is_keyroute_preset, created_at, updated_at) VALUES(?,?,?,?,?,0,?,?)`,
		in.Name, in.BaseURL, "", in.DefaultModel, boolInt(in.Enabled), now, now)
	if err != nil {
		return Provider{}, err
	}
	id, _ := res.LastInsertId()
	ref, err := s.applyKey(id, "", in.APIKey, in.ClearKey)
	if err != nil {
		_, _ = s.st.DB().Exec(`DELETE FROM ai_providers WHERE id=?`, id)
		return Provider{}, err
	}
	if ref != "" {
		if _, err := s.st.DB().Exec(`UPDATE ai_providers SET key_ref=?, updated_at=? WHERE id=?`, ref, now, id); err != nil {
			return Provider{}, err
		}
	}
	return s.getProvider(id)
}

// UpdateProvider updates a provider. Empty APIKey keeps the existing secret.
func (s *Service) UpdateProvider(id int64, in ProviderInput) (Provider, error) {
	cur, err := s.getProvider(id)
	if err != nil {
		return Provider{}, err
	}
	in, err = s.validateProviderInput(in)
	if err != nil {
		return Provider{}, err
	}
	ref, err := s.applyKey(id, cur.KeyRef, in.APIKey, in.ClearKey)
	if err != nil {
		return Provider{}, err
	}
	_, err = s.st.DB().Exec(`UPDATE ai_providers SET name=?, base_url=?, key_ref=?, default_model=?, enabled=?, updated_at=? WHERE id=?`,
		in.Name, in.BaseURL, ref, in.DefaultModel, boolInt(in.Enabled), s.stamp(), id)
	if err != nil {
		return Provider{}, err
	}
	return s.getProvider(id)
}

// DeleteProvider removes a provider, its models and its stored secret.
func (s *Service) DeleteProvider(id int64) error {
	p, err := s.getProvider(id)
	if err != nil {
		return err
	}
	if p.KeyRef != "" && s.sec != nil {
		_ = s.sec.Delete(p.KeyRef)
	}
	_, err = s.st.DB().Exec(`DELETE FROM ai_providers WHERE id=?`, id)
	return err
}

// SetProviderKey stores or clears the API key for a provider.
func (s *Service) SetProviderKey(id int64, key string) (Provider, error) {
	cur, err := s.getProvider(id)
	if err != nil {
		return Provider{}, err
	}
	key = strings.TrimSpace(key)
	if len(key) > 500 {
		return Provider{}, fmt.Errorf("%w: API key is too long", ErrProviderValidation)
	}
	clear := key == ""
	ref, err := s.applyKey(id, cur.KeyRef, key, clear)
	if err != nil {
		return Provider{}, err
	}
	if _, err := s.st.DB().Exec(`UPDATE ai_providers SET key_ref=?, updated_at=? WHERE id=?`, ref, s.stamp(), id); err != nil {
		return Provider{}, err
	}
	return s.getProvider(id)
}

// SetDefaultModel updates the default model of a provider.
func (s *Service) SetDefaultModel(providerID int64, model string) (Provider, error) {
	if _, err := s.getProvider(providerID); err != nil {
		return Provider{}, err
	}
	model = strings.TrimSpace(model)
	if utf8.RuneCountInString(model) > 120 {
		return Provider{}, fmt.Errorf("%w: model id is too long", ErrProviderValidation)
	}
	if _, err := s.st.DB().Exec(`UPDATE ai_providers SET default_model=?, updated_at=? WHERE id=?`, model, s.stamp(), providerID); err != nil {
		return Provider{}, err
	}
	return s.getProvider(providerID)
}

func (s *Service) clientFor(p Provider) (*providers.Client, error) {
	key := ""
	if p.KeyRef != "" && s.sec != nil {
		key, _ = s.sec.Get(p.KeyRef)
	}
	return providers.New(p.BaseURL, key, providers.Options{Timeout: 20 * time.Second})
}

// ListModels returns cached models for a provider.
func (s *Service) ListModels(providerID int64) ([]Model, error) {
	if _, err := s.getProvider(providerID); err != nil {
		return nil, err
	}
	rows, err := s.st.DB().Query(`SELECT id, provider_id, model_id, display_name, enabled, supports_tools, context_limit, fetched_at FROM ai_models WHERE provider_id=? ORDER BY model_id`, providerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Model{}
	for rows.Next() {
		var m Model
		var enabled, tools int
		if err := rows.Scan(&m.ID, &m.ProviderID, &m.ModelID, &m.DisplayName, &enabled, &tools, &m.ContextLimit, &m.FetchedAt); err != nil {
			return nil, err
		}
		m.Enabled, m.SupportsTools = enabled != 0, tools != 0
		out = append(out, m)
	}
	return out, rows.Err()
}

// FetchModels calls GET /models and syncs the results into ai_models.
func (s *Service) FetchModels(providerID int64) ([]Model, error) {
	p, err := s.getProvider(providerID)
	if err != nil {
		return nil, err
	}
	client, err := s.clientFor(p)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	fetched, err := client.ListModels(ctx)
	if err != nil {
		return nil, err
	}
	now := s.stamp()
	keep := make([]string, 0, len(fetched))
	for _, m := range fetched {
		keep = append(keep, m.ID)
		_, err := s.st.DB().Exec(`INSERT INTO ai_models(provider_id, model_id, display_name, enabled, supports_tools, context_limit, fetched_at)
			VALUES(?,?,?,1,?,?,?) ON CONFLICT(provider_id, model_id) DO UPDATE SET
			display_name=excluded.display_name, supports_tools=excluded.supports_tools, context_limit=excluded.context_limit, fetched_at=excluded.fetched_at`,
			providerID, m.ID, m.DisplayName, boolInt(m.SupportsTools), m.ContextLimit, now)
		if err != nil {
			return nil, err
		}
	}
	if len(keep) > 0 {
		placeholders := strings.TrimSuffix(strings.Repeat("?,", len(keep)), ",")
		args := make([]any, 0, len(keep)+1)
		args = append(args, providerID)
		for _, id := range keep {
			args = append(args, id)
		}
		_, _ = s.st.DB().Exec(`DELETE FROM ai_models WHERE provider_id=? AND model_id NOT IN (`+placeholders+`)`, args...)
	}
	return s.ListModels(providerID)
}

// TestProvider checks connectivity by listing models from the provider.
func (s *Service) TestProvider(providerID int64) (ConnectionTest, error) {
	p, err := s.getProvider(providerID)
	if err != nil {
		return ConnectionTest{}, err
	}
	client, err := s.clientFor(p)
	if err != nil {
		return ConnectionTest{OK: false, ErrorCode: string(providers.CodeBadRequest), Message: providers.MessageBn(providers.CodeBadRequest), CheckedAt: s.stamp()}, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	models, err := client.ListModels(ctx)
	if err != nil {
		code := providers.CodeOf(err)
		msg := providers.MessageBn(code)
		if code == providers.CodeNotFound {
			msg = "প্রদানকারীর মডেল তালিকা (GET /models) পাওয়া যায়নি"
		}
		return ConnectionTest{OK: false, ErrorCode: string(code), Message: msg, CheckedAt: s.stamp()}, nil
	}
	return ConnectionTest{OK: true, ModelCount: len(models), Message: "সংযোগ সফল হয়েছে", CheckedAt: s.stamp()}, nil
}

// EnsureKeyRoutePreset inserts the optional local KeyRoute preset row once.
func (s *Service) EnsureKeyRoutePreset() error {
	var n int
	if err := s.st.DB().QueryRow(`SELECT COUNT(*) FROM ai_providers WHERE is_keyroute_preset=1`).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	now := s.stamp()
	_, err := s.st.DB().Exec(`INSERT INTO ai_providers(name, base_url, key_ref, default_model, enabled, is_keyroute_preset, created_at, updated_at) VALUES(?,?,?,?,1,1,?,?)`,
		KeyRouteName, KeyRouteBaseURL, "", KeyRouteModel, now, now)
	return err
}

// providerInfo resolves runtime provider settings including the API key.
func (s *Service) providerInfo(providerID int64) (chatProviderInfo, error) {
	p, err := s.getProvider(providerID)
	if err != nil {
		return chatProviderInfo{}, err
	}
	key := ""
	if p.KeyRef != "" && s.sec != nil {
		key, _ = s.sec.Get(p.KeyRef)
	}
	return chatProviderInfo{ID: p.ID, Name: p.Name, BaseURL: p.BaseURL, APIKey: key, DefaultModel: p.DefaultModel, Enabled: p.Enabled}, nil
}

// sortedModels keeps deterministic ordering helpers close to the admin code.
func sortedModels(models []Model) []Model {
	out := append([]Model(nil), models...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].ModelID < out[j].ModelID })
	return out
}

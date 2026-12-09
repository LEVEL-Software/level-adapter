package repositories

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type SourceSystemClient struct {
	baseURL      string
	apiKey       string
	omgevingNaam string
	claims       *http.Client
	health       *http.Client
}

func NewSourceSystemClient(raw, omgevingsnaam, gemeentecode, apiKey string, claimsTimeout, healthTimeout time.Duration) (*SourceSystemClient, error) {
	u, err := url.Parse(raw)
	if err != nil || u == nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, errors.New("SOURCE_SYSTEM_URL must be an HTTP(S) URL without credentials, query, or fragment")
	}
	for _, value := range []string{omgevingsnaam, gemeentecode} {
		if value == "" || value == "." || value == ".." || strings.ContainsAny(value, "/\\") || strings.TrimSpace(value) != value {
			return nil, errors.New("OMGEVING_NAAM and GEMEENTE_CODE must be nonempty path segments")
		}
	}
	if strings.TrimSpace(apiKey) == "" {
		return nil, errors.New("SOURCE_API_KEY is required")
	}
	if claimsTimeout <= 0 || healthTimeout <= 0 {
		return nil, errors.New("timeouts must be positive")
	}
	noRedirect := func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }
	return &SourceSystemClient{
		baseURL:      strings.TrimRight(u.String(), "/") + "/" + url.PathEscape(gemeentecode),
		omgevingNaam: omgevingsnaam,
		apiKey:       apiKey, claims: &http.Client{Timeout: claimsTimeout, CheckRedirect: noRedirect}, health: &http.Client{Timeout: healthTimeout, CheckRedirect: noRedirect},
	}, nil
}

func (s *SourceSystemClient) request(ctx context.Context, method, path string, body []byte, client *http.Client) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, s.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("ApiKey", s.apiKey)
	req.Header.Set("Omgeving-Naam", s.omgevingNaam)
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
	}
	return client.Do(req)
}

func (s *SourceSystemClient) Claims(ctx context.Context, body []byte) (*http.Response, error) {
	return s.request(ctx, http.MethodPost, "/mijnbetaaloverzicht/v4/financial_claims_source_information", body, s.claims)
}

func (s *SourceSystemClient) Health(ctx context.Context) (*http.Response, error) {
	return s.request(ctx, http.MethodGet, "/mijnbetaaloverzicht/health", nil, s.health)
}

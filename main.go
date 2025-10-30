package traefik_custom_response

import (
	"context"
	"net/http"
	"strconv"
	"strings"
)

// Config defines middleware behaviour.
type Config struct {
	StatusCode     int               `json:"statusCode,omitempty" toml:"statusCode,omitempty" yaml:"statusCode,omitempty"`
	ContentType    string            `json:"contentType,omitempty" toml:"contentType,omitempty" yaml:"contentType,omitempty"`
	Body           string            `json:"body,omitempty" toml:"body,omitempty" yaml:"body,omitempty"`
	Headers        map[string]string `json:"headers,omitempty" toml:"headers,omitempty" yaml:"headers,omitempty"`
	AllowedMethods []string          `json:"allowedMethods,omitempty" toml:"allowedMethods,omitempty" yaml:"allowedMethods,omitempty"`
}

// CreateConfig returns default config.
func CreateConfig() *Config {
	return &Config{
		StatusCode:     200,
		ContentType:    "text/plain; charset=utf-8",
		Headers:        map[string]string{},
		AllowedMethods: []string{"GET", "HEAD"},
	}
}

// Middleware implements http.Handler.
type Middleware struct {
	next        http.Handler
	body        []byte
	status      int
	contentType string
	headers     map[string]string
	allow       map[string]struct{}
}

// New creates middleware instance.
func New(_ context.Context, next http.Handler, cfg *Config, _ string) (http.Handler, error) {
	if cfg == nil {
		cfg = CreateConfig()
	}

	if cfg.StatusCode == 0 {
		cfg.StatusCode = 200
	}
	if strings.TrimSpace(cfg.ContentType) == "" {
		cfg.ContentType = "text/plain; charset=utf-8"
	}

	methods := map[string]struct{}{}
	for _, m := range cfg.AllowedMethods {
		if m = strings.ToUpper(strings.TrimSpace(m)); m != "" {
			methods[m] = struct{}{}
		}
	}
	if len(methods) == 0 {
		methods["GET"] = struct{}{}
		methods["HEAD"] = struct{}{}
	}

	return &Middleware{
		next:        next,
		body:        []byte(cfg.Body),
		status:      cfg.StatusCode,
		contentType: cfg.ContentType,
		headers:     cfg.Headers,
		allow:       methods,
	}, nil
}

func (m *Middleware) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if _, ok := m.allow[strings.ToUpper(r.Method)]; !ok {
		http.NotFound(w, r)
		return
	}

	if m.contentType != "" {
		w.Header().Set("Content-Type", m.contentType)
	}
	for k, v := range m.headers {
		w.Header().Set(k, v)
	}
	if m.body != nil {
		w.Header().Set("Content-Length", strconv.Itoa(len(m.body)))
	}
	w.WriteHeader(m.status)
	if len(m.body) > 0 {
		_, _ = w.Write(m.body)
	}
}

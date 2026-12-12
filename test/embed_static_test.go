package embedstatic_test

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ihexxa/gocfg"

	quickshare "github.com/ihexxa/quickshare/src/server"
)

func TestEmbedStaticResponsesAreCompressedAndCached(t *testing.T) {
	t.Setenv("TOKENSECRET", "embed-static-test-secret")
	t.Setenv("DEFAULTADMIN", "admin")
	t.Setenv("DEFAULTADMINPWD", "12345678")

	root := t.TempDir()
	config := `{
		"users": {"enableAuth": true, "captchaEnabled": false},
		"secrets": {"tokenSecret": "embed-static-test-secret"},
		"fs": {"root": "` + root + `/fs"},
		"db": {"dbPath": "` + root + `/quickshare.sqlite"},
		"server": {"debug": false, "host": "127.0.0.1", "port": 0}
	}`

	defaultCfg, err := quickshare.DefaultConfig()
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := gocfg.New(quickshare.NewConfig()).Load(
		gocfg.JSONStr(defaultCfg),
		gocfg.JSONStr(config),
	)
	if err != nil {
		t.Fatal(err)
	}

	srv, err := quickshare.NewServer(cfg)
	if err != nil {
		t.Fatal(err)
	}

	httpServer := httptest.NewServer(srv.Handler())
	defer httpServer.Close()
	defer func() {
		if err := srv.Shutdown(); err != nil {
			t.Errorf("shutdown server: %v", err)
		}
	}()

	transport := &http.Transport{DisableCompression: true}
	client := &http.Client{Transport: transport}
	defer transport.CloseIdleConnections()

	tests := []struct {
		name         string
		path         string
		cacheControl string
		compressed   bool
	}{
		{
			name:         "stylesheet",
			path:         "/css/default.css",
			cacheControl: "public, max-age=86400",
			compressed:   true,
		},
		{
			name:         "second stylesheet",
			path:         "/css/colors.css",
			cacheControl: "public, max-age=86400",
			compressed:   true,
		},
		{
			name:         "javascript bundle",
			path:         "/js/embed-static-test.bundle.js",
			cacheControl: "public, max-age=3600",
			compressed:   true,
		},
		{
			name:         "hashed vite worker",
			path:         "/assets/upload.bg.worker-DOYG7wB7.js",
			cacheControl: "public, max-age=3600",
			compressed:   true,
		},
		{
			name:         "vite stylesheet",
			path:         "/assets/index.css",
			cacheControl: "public, max-age=86400",
			compressed:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodGet, httpServer.URL+tt.path, nil)
			if err != nil {
				t.Fatal(err)
			}
			if tt.compressed {
				req.Header.Set("Accept-Encoding", "gzip")
			}

			resp, err := client.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				t.Fatalf("unexpected status: got %d, want %d", resp.StatusCode, http.StatusOK)
			}
			if got := resp.Header.Get("Cache-Control"); got != tt.cacheControl {
				t.Fatalf("unexpected Cache-Control: got %q, want %q", got, tt.cacheControl)
			}
			if !strings.Contains(resp.Header.Get("Vary"), "Accept-Encoding") {
				t.Fatalf("missing Accept-Encoding in Vary: %q", resp.Header.Get("Vary"))
			}
			if got := resp.Header.Get("Content-Encoding"); got != "gzip" {
				t.Fatalf("unexpected Content-Encoding: got %q, want gzip", got)
			}

			gz, err := gzip.NewReader(resp.Body)
			if err != nil {
				t.Fatalf("open gzip response: %v", err)
			}
			body, err := io.ReadAll(gz)
			if err != nil {
				t.Fatalf("read gzip response: %v", err)
			}
			if err := gz.Close(); err != nil {
				t.Fatal(err)
			}
			if len(body) == 0 {
				t.Fatal("expected a non-empty embedded static response")
			}
		})
	}
}

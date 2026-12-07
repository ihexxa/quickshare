package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	jwtpkg "github.com/golang-jwt/jwt/v5"
	"github.com/ihexxa/gocfg"

	q "github.com/ihexxa/quickshare/src/handlers"
)

func TestIntegrationRejectsUnvalidatedJWTTokens(t *testing.T) {
	secret := "integration-jwt-secret"
	t.Setenv("TOKENSECRET", secret)
	t.Setenv("DEFAULTADMIN", "admin")
	t.Setenv("DEFAULTADMINPWD", "12345678")

	root := t.TempDir()
	config := `{
		"users": {
			"enableAuth": true,
			"captchaEnabled": false
		},
		"secrets": {"tokenSecret": "integration-jwt-secret"},
		"fs": {"root": "` + root + `/fs"},
		"db": {"dbPath": "` + root + `/quickshare.sqlite"},
		"server": {"debug": true, "host": "127.0.0.1", "port": 0}
	}`

	defaultCfg, err := DefaultConfig()
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := gocfg.New(NewConfig()).Load(
		gocfg.JSONStr(defaultCfg),
		gocfg.JSONStr(config),
	)
	if err != nil {
		t.Fatal(err)
	}

	srv, err := NewServer(cfg)
	if err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(srv.server.Handler)
	defer httpServer.Close()

	makeToken := func(method jwtpkg.SigningMethod, signingSecret string, expiresAt time.Time) (string, error) {
		claims := jwtpkg.MapClaims{
			"uid":  "0",
			"user": "admin",
			"role": "admin",
		}
		if !expiresAt.IsZero() {
			claims["exp"] = jwtpkg.NewNumericDate(expiresAt)
		}
		if method == jwtpkg.SigningMethodNone {
			return jwtpkg.NewWithClaims(method, claims).SignedString(jwtpkg.UnsafeAllowNoneSignatureType)
		}
		return jwtpkg.NewWithClaims(method, claims).SignedString([]byte(signingSecret))
	}

	validToken, err := makeToken(jwtpkg.SigningMethodHS256, secret, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	wrongSecretToken, err := makeToken(jwtpkg.SigningMethodHS256, "wrong-secret", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	hs384Token, err := makeToken(jwtpkg.SigningMethodHS384, secret, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	expiredToken, err := makeToken(jwtpkg.SigningMethodHS256, secret, time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	unsignedToken, err := makeToken(jwtpkg.SigningMethodNone, "", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	missingExpiryToken, err := makeToken(jwtpkg.SigningMethodHS256, secret, time.Time{})
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name       string
		token      string
		wantStatus int
	}{
		{name: "valid HS256", token: validToken, wantStatus: http.StatusOK},
		{name: "wrong secret", token: wrongSecretToken, wantStatus: http.StatusUnauthorized},
		{name: "HS384 algorithm", token: hs384Token, wantStatus: http.StatusUnauthorized},
		{name: "expired", token: expiredToken, wantStatus: http.StatusUnauthorized},
		{name: "none algorithm", token: unsignedToken, wantStatus: http.StatusUnauthorized},
		{name: "missing expiry", token: missingExpiryToken, wantStatus: http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodGet, httpServer.URL+"/v2/my/isauthed", nil)
			if err != nil {
				t.Fatal(err)
			}
			req.AddCookie(&http.Cookie{Name: q.TokenCookie, Value: tt.token})

			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != tt.wantStatus {
				t.Fatalf("status = %d, want %d", resp.StatusCode, tt.wantStatus)
			}
		})
	}
}

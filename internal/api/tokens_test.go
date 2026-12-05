package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/beedywool/vps-admin/internal/auth"
	"github.com/beedywool/vps-admin/internal/config"
	"github.com/beedywool/vps-admin/internal/store"
)

// A server with a paired app device (full scope), to make tokens the way the panel does.
func tokenServer(t *testing.T) (http.Handler, string, *store.Store) {
	t.Helper()
	cfg := config.Default()
	cfg.DataDir = t.TempDir()
	st, err := store.Open(cfg.DataDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	a, err := auth.New(&cfg, st)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	code, _ := a.NewPairingCode(ctx)
	res, err := a.Pair(ctx, httptest.NewRecorder(), "1.2.3.4", code, "Phone", "Sam", auth.KindApp)
	if err != nil {
		t.Fatal(err)
	}
	s := &Server{Cfg: &cfg, Store: st, Auth: a}
	return s.Handler(), res.Token, st
}

func call(h http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.RemoteAddr = "203.0.113.5:1000"
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	r.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func TestAPITokenReadsStatusOnly(t *testing.T) {
	h, device, st := tokenServer(t)
	rec := call(h, "POST", "/api/tokens", device, `{"name":"Beacon","scopes":["status:read"]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	var made struct {
		Token string         `json:"token"`
		Item  store.APIToken `json:"item"`
	}
	json.Unmarshal(rec.Body.Bytes(), &made)
	if !strings.HasPrefix(made.Token, "vpt_") || made.Item.Hint != made.Token[:8] {
		t.Fatalf("token %q hint %q", made.Token, made.Item.Hint)
	}
	// Only the hash is kept, and the list never shows the token
	list := call(h, "GET", "/api/tokens", device, "")
	if strings.Contains(list.Body.String(), made.Token) {
		t.Fatal("the list shows the token")
	}
	if _, err := st.APITokenByHash(context.Background(), tokenHash(made.Token)); err != nil {
		t.Fatal(err)
	}
	if rec := call(h, "GET", "/api/quick/status", made.Token, ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"text"`) {
		t.Fatalf("status: %d %s", rec.Code, rec.Body)
	}
	// What it may do, nothing about the server
	if rec := call(h, "GET", "/api/quick/token", made.Token, ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"scopes":["status:read"]`) || strings.Contains(rec.Body.String(), "target") {
		t.Fatalf("token: %d %s", rec.Code, rec.Body)
	}
	if rec := call(h, "GET", "/api/quick/token", device, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("device token on quick/token: %d", rec.Code)
	}
	// Every other route refuses it: apps, env, deletes, tokens, updates
	for _, p := range [][2]string{
		{"GET", "/api/apps"}, {"PUT", "/api/apps/x/env"}, {"DELETE", "/api/apps/x"}, {"GET", "/api/tokens"},
		{"POST", "/api/update/apply"}, {"GET", "/api/system"}, {"POST", "/api/quick/restart"},
	} {
		rec := call(h, p[0], p[1], made.Token, "{}")
		if rec.Code != http.StatusUnauthorized && rec.Code != http.StatusForbidden {
			t.Errorf("%s %s: %d", p[0], p[1], rec.Code)
		}
	}
	// A device token is not an API token
	if rec := call(h, "GET", "/api/quick/status", device, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("device token on a token route: %d", rec.Code)
	}
	// Revoked: it stops working
	if rec := call(h, "DELETE", "/api/tokens/"+made.Item.ID, device, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("revoke: %d", rec.Code)
	}
	if rec := call(h, "GET", "/api/quick/status", made.Token, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("revoked token: %d", rec.Code)
	}
}

func TestAPITokenRestartNeedsOneRealTarget(t *testing.T) {
	h, device, _ := tokenServer(t)
	for _, body := range []string{
		`{"name":"x","scopes":["restart"]}`,
		`{"name":"x","scopes":["restart"],"target":{"kind":"app","id":"nope"}}`,
		`{"name":"x","scopes":["restart"],"target":{"kind":"host","id":"x"}}`,
		`{"name":"x","scopes":["status:read"],"target":{"kind":"app","id":"x"}}`,
		`{"name":"x","scopes":["delete"]}`,
		`{"name":"","scopes":["status:read"]}`,
	} {
		if rec := call(h, "POST", "/api/tokens", device, body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: %d %s", body, rec.Code, rec.Body)
		}
	}
}

func TestAPITokenPreflight(t *testing.T) {
	h, _, _ := tokenServer(t)
	r := httptest.NewRequest("OPTIONS", "/api/quick/status", nil)
	r.Header.Set("Origin", "https://localhost")
	r.Header.Set("Access-Control-Request-Method", "GET")
	r.Header.Set("Access-Control-Request-Headers", "authorization")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	if rec.Code != http.StatusNoContent || rec.Header().Get("Access-Control-Allow-Credentials") != "" {
		t.Fatalf("preflight: %d %v", rec.Code, rec.Header())
	}
}

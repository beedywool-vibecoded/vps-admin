package api

// Personal API tokens for other apps (Beacon on the owner's phone), made in the panel's Settings.
// They are deliberately narrow: "status:read" reads how the server, its apps and containers are
// doing (names and states only), and "restart" restarts the ONE app or container chosen when the
// token was made. A token never deletes, deploys, updates or reads variables, secrets or logs: it
// is not a device token (prefix vpt_, not vpa_), so every other route refuses it. Only the token's
// SHA-256 is stored; each token is rate-limited, and every restart is in the activity log.

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/beedywool/vps-admin/internal/auth"
	"github.com/beedywool/vps-admin/internal/store"
)

const (
	apiTokenPrefix    = "vpt_"
	ScopeStatusRead   = "status:read"
	ScopeRestart      = "restart"
	maxAPITokens      = 20
	tokenReadsPerMin  = 30
	restartsPerWindow = 6
	restartWindow     = time.Hour
)

type tokenScope struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Hint  string `json:"hint"`
}

var tokenScopes = []tokenScope{
	{ScopeStatusRead, "See the status", "Servers, apps and containers: names and states"},
	{ScopeRestart, "Restart one app", "Only the one you choose; nothing else"},
}

type apiTokenCtxKey struct{}

func apiTokenFrom(ctx context.Context) *store.APIToken {
	t, _ := ctx.Value(apiTokenCtxKey{}).(*store.APIToken)
	return t
}

// tokenLimiter counts a token's uses in a sliding window.
type tokenLimiter struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	hits   map[string][]time.Time
}

func newTokenLimiter(max int, window time.Duration) *tokenLimiter {
	return &tokenLimiter{max: max, window: window, hits: map[string][]time.Time{}}
}

func (l *tokenLimiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	kept := l.hits[key][:0]
	for _, t := range l.hits[key] {
		if now.Sub(t) < l.window {
			kept = append(kept, t)
		}
	}
	if len(kept) >= l.max {
		l.hits[key] = kept
		return false
	}
	l.hits[key] = append(kept, now)
	if len(l.hits) > 1000 {
		for k, v := range l.hits {
			if len(v) == 0 || now.Sub(v[len(v)-1]) >= l.window {
				delete(l.hits, k)
			}
		}
	}
	return true
}

var (
	tokenReads    = newTokenLimiter(tokenReadsPerMin, time.Minute)
	tokenRestarts = newTokenLimiter(restartsPerWindow, restartWindow)
	tokenMisses   = newTokenLimiter(20, 10*time.Minute)
)

func tokenHash(t string) []byte {
	h := sha256.Sum256([]byte(t))
	return h[:]
}

// withToken runs h only for a personal API token holding scope (never a session or a device);
// scope "" accepts any valid token (quickToken: what the token itself may do).
func (s *Server) withToken(scope string, h http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || !strings.HasPrefix(raw, apiTokenPrefix) {
			writeErrorMsg(w, http.StatusUnauthorized, "unauthorized", "This needs an API token.")
			return
		}
		ip := s.clientIP(r)
		t, err := s.Store.APITokenByHash(r.Context(), tokenHash(raw))
		if err != nil {
			if !tokenMisses.allow(ip) {
				writeErrorMsg(w, http.StatusTooManyRequests, "rate_limited", "Too many tries: wait a few minutes.")
				return
			}
			writeErrorMsg(w, http.StatusUnauthorized, "token_invalid", "This token doesn't work anymore. Make a new one in Settings.")
			return
		}
		if scope != "" && !slices.Contains(t.Scopes, scope) {
			writeErrorMsg(w, http.StatusForbidden, "token_scope", "This token isn't allowed to do that.")
			return
		}
		if !tokenReads.allow(t.ID) {
			writeErrorMsg(w, http.StatusTooManyRequests, "rate_limited", "Too many requests: wait a minute.")
			return
		}
		s.Store.TouchAPIToken(r.Context(), t.ID)
		h.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), apiTokenCtxKey{}, t)))
	})
}

// --- Managed from the panel (full scope)

type tokenInput struct {
	Name   string   `json:"name"`
	Scopes []string `json:"scopes"`
	Target *struct {
		Kind string `json:"kind"`
		ID   string `json:"id"`
	} `json:"target"`
}

func (s *Server) tokensList(w http.ResponseWriter, r *http.Request) {
	list, err := s.Store.APITokens(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tokens": list, "scopes": tokenScopes})
}

func (s *Server) tokenCreate(w http.ResponseWriter, r *http.Request) {
	var in tokenInput
	if err := readJSON(r, &in); err != nil {
		writeErrorMsg(w, http.StatusBadRequest, "invalid_json", "This request can't be read.")
		return
	}
	name := auth.CleanName(in.Name, "")
	if name == "" {
		writeErrorMsg(w, http.StatusBadRequest, "token_name", "Give the token a name.")
		return
	}
	var scopes []string
	for _, sc := range in.Scopes {
		if (sc == ScopeStatusRead || sc == ScopeRestart) && !slices.Contains(scopes, sc) {
			scopes = append(scopes, sc)
		}
	}
	if len(scopes) == 0 || len(scopes) != len(in.Scopes) {
		writeErrorMsg(w, http.StatusBadRequest, "token_scopes", "Choose what the token may do.")
		return
	}
	t := store.APIToken{Name: name, Scopes: scopes, CreatedAt: time.Now()}
	if slices.Contains(scopes, ScopeRestart) {
		if in.Target == nil {
			writeErrorMsg(w, http.StatusBadRequest, "token_target", "Choose the app it may restart.")
			return
		}
		kind, id := in.Target.Kind, strings.TrimSpace(in.Target.ID)
		if !s.targetExists(r.Context(), kind, id) {
			writeErrorMsg(w, http.StatusBadRequest, "token_target", "This app or container isn't on the server.")
			return
		}
		t.TargetKind, t.Target = kind, id
	} else if in.Target != nil {
		writeErrorMsg(w, http.StatusBadRequest, "token_target", "Only a restart token has an app to restart.")
		return
	}
	if n, err := s.Store.CountAPITokens(r.Context()); err != nil || n >= maxAPITokens {
		writeErrorMsg(w, http.StatusBadRequest, "token_max", "Too many tokens: revoke one first.")
		return
	}
	b := make([]byte, 32)
	rand.Read(b)
	secret := base64.RawURLEncoding.EncodeToString(b)
	raw := apiTokenPrefix + secret
	idb := make([]byte, 9)
	rand.Read(idb)
	t.ID = base64.RawURLEncoding.EncodeToString(idb)
	t.Hint = apiTokenPrefix + secret[:4]
	by := ""
	if id := auth.FromContext(r.Context()); id != nil {
		by = id.DeviceID
	}
	err := s.Store.AddAPIToken(r.Context(), t, tokenHash(raw), by)
	s.audit(r, "token.create", t.Name, err)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal")
		return
	}
	// The only time the token itself leaves the server
	writeJSON(w, http.StatusOK, map[string]any{"token": raw, "item": t})
}

func (s *Server) tokenDelete(w http.ResponseWriter, r *http.Request) {
	err := s.Store.DeleteAPIToken(r.Context(), r.PathValue("id"))
	s.audit(r, "token.revoke", r.PathValue("id"), err)
	if err != nil {
		writeError(w, statusFor(err), "not_found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) targetExists(ctx context.Context, kind, id string) bool {
	switch kind {
	case "app":
		_, err := s.Store.App(ctx, id)
		return err == nil
	case "container":
		_, err := s.containerByName(ctx, id)
		return err == nil
	}
	return false
}

func (s *Server) containerByName(ctx context.Context, name string) (string, error) {
	if s.Docker == nil || name == "" {
		return "", store.ErrNotFound
	}
	list, err := s.Docker.Containers(ctx)
	if err != nil {
		return "", err
	}
	for _, c := range list {
		if c.Name == name {
			return c.ID, nil
		}
	}
	return "", store.ErrNotFound
}

// --- Used with a token

type quickApp struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

type quickContainer struct {
	Name   string `json:"name"`
	State  string `json:"state"`
	Health string `json:"health,omitempty"`
}

func pct(used, total uint64) int {
	if total == 0 {
		return 0
	}
	return int(used * 100 / total)
}

// quickToken: GET /api/quick/token (any token): its name, what it may do and the app it may
// restart, so the app using it offers only what works. Nothing about the server.
func (s *Server) quickToken(w http.ResponseWriter, r *http.Request) {
	t := apiTokenFrom(r.Context())
	out := map[string]any{"name": t.Name, "scopes": t.Scopes}
	if t.Target != "" {
		out["target"] = map[string]string{"kind": t.TargetKind, "id": t.Target}
	}
	writeJSON(w, http.StatusOK, out)
}

// quickStatus: GET /api/quick/status (status:read).
func (s *Server) quickStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	out := map[string]any{}
	var lines []string
	if s.Collector != nil {
		snap := s.Collector.Latest()
		disk := 0
		for _, d := range snap.Disks {
			if d.Mount == "/" {
				disk = pct(d.Used, d.Total)
			}
		}
		out["server"] = map[string]any{"cpu": int(snap.CPU), "memory": pct(snap.MemUsed, snap.MemTotal), "disk": disk, "uptime": int64(snap.Uptime)}
		lines = append(lines, fmt.Sprintf("Server: CPU %d %%, memory %d %%, disk %d %%.", int(snap.CPU), pct(snap.MemUsed, snap.MemTotal), disk))
	}
	apps := []quickApp{}
	if list, err := s.Store.Apps(ctx); err == nil {
		var down []string
		for _, a := range list {
			st := "unknown"
			if s.Deploy != nil {
				st = s.Deploy.ContainerStatus(ctx, a)
			}
			apps = append(apps, quickApp{ID: a.ID, Status: st})
			if st != "running" {
				down = append(down, a.ID+" "+st)
			}
		}
		if len(list) > 0 {
			line := fmt.Sprintf("Apps: %d of %d running.", len(list)-len(down), len(list))
			if len(down) > 0 {
				line += " " + strings.Join(down, ", ") + "."
			}
			lines = append(lines, line)
		}
	}
	out["apps"] = apps
	containers := []quickContainer{}
	if s.Docker != nil {
		if list, err := s.Docker.Containers(ctx); err == nil {
			running := 0
			for _, c := range list {
				containers = append(containers, quickContainer{Name: c.Name, State: c.State, Health: c.Health})
				if c.State == "running" {
					running++
				}
			}
			if len(list) > 0 {
				lines = append(lines, fmt.Sprintf("Containers: %d of %d running.", running, len(list)))
			}
		}
	}
	out["containers"] = containers
	if len(lines) == 0 {
		lines = append(lines, "Nothing to report.")
	}
	out["text"] = strings.Join(lines, "\n")
	writeJSON(w, http.StatusOK, out)
}

// quickRestart: POST /api/quick/restart (restart): the token's own target, nothing else.
func (s *Server) quickRestart(w http.ResponseWriter, r *http.Request) {
	t := apiTokenFrom(r.Context())
	if t == nil || t.Target == "" {
		writeErrorMsg(w, http.StatusForbidden, "token_scope", "This token isn't allowed to do that.")
		return
	}
	if !tokenRestarts.allow(t.ID) {
		writeErrorMsg(w, http.StatusTooManyRequests, "rate_limited", "Restarted a lot already: wait a while.")
		return
	}
	ctx := r.Context()
	var err error
	switch t.TargetKind {
	case "app":
		var a *store.App
		if a, err = s.Store.App(ctx, t.Target); err == nil {
			if s.Deploy == nil {
				err = fmt.Errorf("deploys are not available")
			} else {
				err = s.Deploy.Restart(ctx, *a)
			}
		}
	case "container":
		var id string
		if id, err = s.containerByName(ctx, t.Target); err == nil {
			err = s.Docker.Action(ctx, id, "restart")
		}
	default:
		err = store.ErrNotFound
	}
	e := auditEntry(s.clientIP(r), "token.restart", t.Target, err)
	e.DeviceID = "token:" + t.ID
	s.Store.Audit(ctx, e)
	if err != nil {
		writeErrorMsg(w, statusFor(err), "restart_failed", fmt.Sprintf("%s didn't restart: %v", t.Target, err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"text": t.Target + " restarted."})
}

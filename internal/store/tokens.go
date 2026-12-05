package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

// APIToken is a personal token another app uses: what it may do (scopes) and, for a restart, the
// one app or container it may restart. Only the token's SHA-256 is stored.
type APIToken struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Scopes     []string   `json:"scopes"`
	TargetKind string     `json:"targetKind,omitempty"` // app | container, with the restart scope
	Target     string     `json:"target,omitempty"`     // the app's id or the container's name
	Hint       string     `json:"hint"`                 // the token's first characters
	CreatedAt  time.Time  `json:"createdAt"`
	LastUsedAt *time.Time `json:"lastUsedAt,omitempty"`
}

func (s *Store) AddAPIToken(ctx context.Context, t APIToken, hash []byte, createdBy string) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO api_tokens(id, name, scopes, target_kind, target, token_hash, hint, created_by, created_at) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		t.ID, t.Name, strings.Join(t.Scopes, " "), t.TargetKind, t.Target, hash, t.Hint, createdBy, t.CreatedAt.Unix())
	return err
}

const apiTokenCols = `id, name, scopes, target_kind, target, hint, created_at, last_used_at`

func scanAPIToken(row interface{ Scan(...any) error }) (*APIToken, error) {
	var t APIToken
	var scopes string
	var created int64
	var used sql.NullInt64
	if err := row.Scan(&t.ID, &t.Name, &scopes, &t.TargetKind, &t.Target, &t.Hint, &created, &used); err != nil {
		return nil, err
	}
	t.Scopes = strings.Fields(scopes)
	t.CreatedAt = time.Unix(created, 0)
	t.LastUsedAt = unixPtr(used)
	return &t, nil
}

func (s *Store) APITokens(ctx context.Context) ([]APIToken, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+apiTokenCols+` FROM api_tokens ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []APIToken{}
	for rows.Next() {
		t, err := scanAPIToken(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *t)
	}
	return out, rows.Err()
}

func (s *Store) CountAPITokens(ctx context.Context) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM api_tokens`).Scan(&n)
	return n, err
}

// APITokenByHash returns the token with this hash, or ErrNotFound.
func (s *Store) APITokenByHash(ctx context.Context, hash []byte) (*APIToken, error) {
	t, err := scanAPIToken(s.db.QueryRowContext(ctx, `SELECT `+apiTokenCols+` FROM api_tokens WHERE token_hash = ?`, hash))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return t, err
}

// TouchAPIToken records a use, at most once a minute.
func (s *Store) TouchAPIToken(ctx context.Context, id string) {
	n := now()
	s.db.ExecContext(ctx, `UPDATE api_tokens SET last_used_at = ? WHERE id = ? AND (last_used_at IS NULL OR last_used_at < ?)`, n, id, n-60)
}

func (s *Store) DeleteAPIToken(ctx context.Context, id string) error {
	r, err := s.db.ExecContext(ctx, `DELETE FROM api_tokens WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := r.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

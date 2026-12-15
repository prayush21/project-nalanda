package ledger

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// LockTTL is how long a claim holds a subject (handoff contract: 20 minutes).
const LockTTL = 20 * time.Minute

// LockedError says another agent holds the subject.
type LockedError struct{ Lock Lock }

func (e *LockedError) Error() string {
	return fmt.Sprintf("%s is locked by %s until %s", e.Lock.Subject, e.Lock.Agent, e.Lock.ExpiresAt.Format(time.RFC3339))
}

// AcquireLock takes or renews the lock on subject for agent. An expired lock
// held by someone else is taken over.
func (s *Store) AcquireLock(ctx context.Context, subject, agent string, ttl time.Duration) (Lock, error) {
	if subject == "" || agent == "" {
		return Lock{}, rule(0, "bad_input", "subject and agent are required")
	}
	if ttl <= 0 {
		ttl = LockTTL
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Lock{}, err
	}
	defer tx.Rollback()
	now := s.now().UTC()
	var cur Lock
	var exp string
	err = tx.QueryRowContext(ctx, `SELECT subject, agent, expires_at FROM locks WHERE subject = ?`, subject).Scan(&cur.Subject, &cur.Agent, &exp)
	switch {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		return Lock{}, err
	default:
		cur.ExpiresAt, _ = time.Parse(time.RFC3339Nano, exp)
		if cur.Agent != agent && cur.ExpiresAt.After(now) {
			return cur, &LockedError{Lock: cur}
		}
	}
	l := Lock{Subject: subject, Agent: agent, ExpiresAt: now.Add(ttl)}
	if _, err := tx.ExecContext(ctx, `INSERT INTO locks (subject, agent, expires_at) VALUES (?, ?, ?)
		ON CONFLICT(subject) DO UPDATE SET agent = excluded.agent, expires_at = excluded.expires_at`,
		l.Subject, l.Agent, l.ExpiresAt.Format(time.RFC3339Nano)); err != nil {
		return Lock{}, err
	}
	return l, tx.Commit()
}

// ReleaseLock drops agent's lock on subject. Releasing a lock someone else
// holds is an error; releasing a missing lock is not.
func (s *Store) ReleaseLock(ctx context.Context, subject, agent string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM locks WHERE subject = ? AND agent = ?`, subject, agent)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		var holder string
		if err := s.db.QueryRowContext(ctx, `SELECT agent FROM locks WHERE subject = ?`, subject).Scan(&holder); err == nil {
			return rule(0, "not_holder", "%s is held by %s, not %s", subject, holder, agent)
		}
	}
	return nil
}

// SweepLocks deletes expired locks and returns them, so the Dispatcher can
// return their queue files to todo.
func (s *Store) SweepLocks(ctx context.Context) ([]Lock, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	// RFC 3339 strings in UTC with fixed precision would sort lexically, but
	// RFC3339Nano trims zeros, so compare parsed times instead.
	rows, err := tx.QueryContext(ctx, `SELECT subject, agent, expires_at FROM locks`)
	if err != nil {
		return nil, err
	}
	now := s.now().UTC()
	var out []Lock
	for rows.Next() {
		var l Lock
		var exp string
		if err := rows.Scan(&l.Subject, &l.Agent, &exp); err != nil {
			rows.Close()
			return nil, err
		}
		l.ExpiresAt, _ = time.Parse(time.RFC3339Nano, exp)
		if !l.ExpiresAt.After(now) {
			out = append(out, l)
		}
	}
	rows.Close()
	for _, l := range out {
		if _, err := tx.ExecContext(ctx, `DELETE FROM locks WHERE subject = ? AND agent = ?`, l.Subject, l.Agent); err != nil {
			return nil, err
		}
	}
	return out, tx.Commit()
}

// Locks lists current locks.
func (s *Store) Locks(ctx context.Context) ([]Lock, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT subject, agent, expires_at FROM locks ORDER BY subject`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Lock
	for rows.Next() {
		var l Lock
		var exp string
		if err := rows.Scan(&l.Subject, &l.Agent, &exp); err != nil {
			return nil, err
		}
		l.ExpiresAt, _ = time.Parse(time.RFC3339Nano, exp)
		out = append(out, l)
	}
	return out, rows.Err()
}

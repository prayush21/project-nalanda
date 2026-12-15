package ledger

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var validReason = map[string]bool{
	"contradiction": true, "snap_back": true, "overreaction": true,
	"no_carrier": true, "guardrail": true, "cross_lane": true,
}

// RaiseDispute records a checker's objection. An open dispute blocks the
// facts it names from becoming canon.
func (s *Store) RaiseDispute(ctx context.Context, d Dispute) (Dispute, error) {
	if !validReason[d.Reason] {
		return d, rule(0, "bad_input", "unknown dispute reason %q", d.Reason)
	}
	if d.RaisedBy == "" {
		return d, rule(0, "bad_input", "raised_by is required")
	}
	if d.FactA == nil {
		return d, rule(0, "bad_input", "fact_a is required")
	}
	for _, id := range []*int64{d.FactA, d.FactB} {
		if id != nil {
			if _, err := s.GetFact(ctx, *id); err != nil {
				return d, err
			}
		}
	}
	res, err := s.db.ExecContext(ctx, `INSERT INTO disputes (fact_a, fact_b, reason, detail, raised_by) VALUES (?, ?, ?, ?, ?)`,
		d.FactA, d.FactB, d.Reason, nullIfEmpty(d.Detail), d.RaisedBy)
	if err != nil {
		return d, err
	}
	id, _ := res.LastInsertId()
	return s.GetDispute(ctx, id)
}

// ResolveDispute closes a dispute with the Showrunner's ruling.
func (s *Store) ResolveDispute(ctx context.Context, id int64, resolution string) (Dispute, error) {
	if resolution == "" {
		return Dispute{}, rule(0, "bad_input", "resolution is required")
	}
	res, err := s.db.ExecContext(ctx, `UPDATE disputes SET resolution = ?, status = 'resolved' WHERE id = ?`, resolution, id)
	if err != nil {
		return Dispute{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return Dispute{}, fmt.Errorf("dispute %d: %w", id, ErrNotFound)
	}
	return s.GetDispute(ctx, id)
}

// GetDispute returns one dispute.
func (s *Store) GetDispute(ctx context.Context, id int64) (Dispute, error) {
	d, err := scanDispute(s.db.QueryRowContext(ctx, `SELECT `+disputeCols+` FROM disputes WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return d, fmt.Errorf("dispute %d: %w", id, ErrNotFound)
	}
	return d, err
}

// Disputes lists disputes, optionally only those with the given status.
func (s *Store) Disputes(ctx context.Context, status string) ([]Dispute, error) {
	q := `SELECT ` + disputeCols + ` FROM disputes`
	var args []any
	if status != "" {
		q += ` WHERE status = ?`
		args = append(args, status)
	}
	rows, err := s.db.QueryContext(ctx, q+` ORDER BY id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Dispute
	for rows.Next() {
		d, err := scanDispute(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

const disputeCols = `id, fact_a, fact_b, reason, COALESCE(detail,''), raised_by, COALESCE(resolution,''), status, COALESCE(created_at,'')`

func scanDispute(r scanner) (Dispute, error) {
	var d Dispute
	var a, b sql.NullInt64
	err := r.Scan(&d.ID, &a, &b, &d.Reason, &d.Detail, &d.RaisedBy, &d.Resolution, &d.Status, &d.CreatedAt)
	if a.Valid {
		d.FactA = &a.Int64
	}
	if b.Valid {
		d.FactB = &b.Int64
	}
	return d, err
}

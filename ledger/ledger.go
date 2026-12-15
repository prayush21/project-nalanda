// Package ledger is the canon ledger for Unending: the single source of truth
// for the fork. Every changed sentence in an article points at a fact here,
// and the world-bible laws are enforced on insert so no prompt has to
// remember them.
package ledger

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaSQL string

// CanonZeroID is the divergence itself. Every "Why?" chain ends here.
const CanonZeroID int64 = 1

// DivergenceYear is the year of canon zero.
const DivergenceYear = 1199

// Fact kinds.
const (
	KindInherited = "inherited" // identical to our world
	KindChanged   = "changed"
	KindNew       = "new"
	KindErased    = "erased"
)

// Fact statuses.
const (
	StatusProposed  = "proposed"
	StatusCanon     = "canon"
	StatusRetracted = "retracted"
)

// Fact is one row of the ledger.
type Fact struct {
	ID        int64  `json:"id"`
	Subject   string `json:"subject"`
	Predicate string `json:"predicate"`
	Object    string `json:"object"`
	DateFrom  *int   `json:"date_from,omitempty"`
	DateTo    *int   `json:"date_to,omitempty"`
	Kind      string `json:"kind"`
	Status    string `json:"status"`
	Carrier   string `json:"carrier,omitempty"`
	Arc       string `json:"arc,omitempty"`
	Author    string `json:"author"`
	Wave      int    `json:"wave"`
	CreatedAt string `json:"created_at,omitempty"`
}

// CauseRef links a proposed fact to one of its causes.
type CauseRef struct {
	ID   int64  `json:"id"`
	Note string `json:"note,omitempty"`
}

// NewFact is the input to AddFact.
type NewFact struct {
	Subject   string     `json:"subject"`
	Predicate string     `json:"predicate"`
	Object    string     `json:"object"`
	DateFrom  *int       `json:"date_from,omitempty"`
	DateTo    *int       `json:"date_to,omitempty"`
	Kind      string     `json:"kind"`
	Carrier   string     `json:"carrier,omitempty"`
	Arc       string     `json:"arc,omitempty"`
	Author    string     `json:"author"`
	Wave      int        `json:"wave"`
	Causes    []CauseRef `json:"causes,omitempty"`
}

// Subject is an entity known to the graph.
type Subject struct {
	Slug   string `json:"slug"`
	Title  string `json:"title,omitempty"`
	Region string `json:"region,omitempty"`
	Living bool   `json:"living"`
	Lane   string `json:"lane,omitempty"`
}

// Dispute is raised by a checker and settled by the Showrunner.
type Dispute struct {
	ID         int64  `json:"id"`
	FactA      *int64 `json:"fact_a,omitempty"`
	FactB      *int64 `json:"fact_b,omitempty"`
	Reason     string `json:"reason"`
	Detail     string `json:"detail,omitempty"`
	RaisedBy   string `json:"raised_by"`
	Resolution string `json:"resolution,omitempty"`
	Status     string `json:"status"`
	CreatedAt  string `json:"created_at,omitempty"`
}

// Lock is one writer's hold on a subject.
type Lock struct {
	Subject   string    `json:"subject"`
	Agent     string    `json:"agent"`
	ExpiresAt time.Time `json:"expires_at"`
}

// RuleError reports a broken world-bible law or ledger invariant. Law is 0
// for invariants that are not one of the seven laws.
type RuleError struct {
	Law  int    `json:"law"`
	Code string `json:"code"`
	Msg  string `json:"error"`
}

func (e *RuleError) Error() string {
	if e.Law > 0 {
		return fmt.Sprintf("law %d (%s): %s", e.Law, e.Code, e.Msg)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Msg)
}

func rule(law int, code, format string, args ...any) *RuleError {
	return &RuleError{Law: law, Code: code, Msg: fmt.Sprintf(format, args...)}
}

// ErrNotFound is returned when a fact, dispute or lock does not exist.
var ErrNotFound = errors.New("not found")

// Store is a ledger backed by one SQLite file in WAL mode.
type Store struct {
	db  *sql.DB
	now func() time.Time
}

// Open opens (and if needed creates and seeds) the ledger at path.
func Open(path string) (*Store, error) {
	dsn := "file:" + path + "?_pragma=busy_timeout(10000)&_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_txlock=immediate"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // one writer; WAL lets other processes read meanwhile
	if _, err := db.Exec(schemaSQL); err != nil {
		db.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}
	s := &Store{db: db, now: time.Now}
	if err := s.seedCanonZero(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

// SetClock overrides the clock (tests).
func (s *Store) SetClock(now func() time.Time) { s.now = now }

func (s *Store) seedCanonZero() error {
	_, err := s.db.Exec(`INSERT OR IGNORE INTO facts
		(id, subject, predicate, object, date_from, kind, status, carrier, author, wave)
		VALUES (?, 'nalanda-compact', 'sealed', 'Endowment of Nalanda, Vikramashila and Odantapuri by Tibetan lineages, Bay of Bengal guilds and Magadhan landholders', ?, 'new', 'canon', 'Tibetan monastic lineages, Bay of Bengal merchant guilds, Magadhan landholders', 'showrunner', 0)`,
		CanonZeroID, DivergenceYear)
	return err
}

const factCols = `id, subject, predicate, object, date_from, date_to, kind, status, COALESCE(carrier,''), COALESCE(arc,''), author, wave, COALESCE(created_at,'')`

type scanner interface{ Scan(...any) error }

func scanFact(r scanner) (Fact, error) {
	var f Fact
	var from, to sql.NullInt64
	err := r.Scan(&f.ID, &f.Subject, &f.Predicate, &f.Object, &from, &to, &f.Kind, &f.Status, &f.Carrier, &f.Arc, &f.Author, &f.Wave, &f.CreatedAt)
	if err != nil {
		return f, err
	}
	if from.Valid {
		v := int(from.Int64)
		f.DateFrom = &v
	}
	if to.Valid {
		v := int(to.Int64)
		f.DateTo = &v
	}
	return f, nil
}

type queryer interface {
	QueryRowContext(ctx context.Context, q string, args ...any) *sql.Row
	QueryContext(ctx context.Context, q string, args ...any) (*sql.Rows, error)
}

func getFact(ctx context.Context, q queryer, id int64) (Fact, error) {
	f, err := scanFact(q.QueryRowContext(ctx, `SELECT `+factCols+` FROM facts WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return f, fmt.Errorf("fact %d: %w", id, ErrNotFound)
	}
	return f, err
}

func getSubject(ctx context.Context, q queryer, slug string) (Subject, bool, error) {
	var sub Subject
	var living int
	err := q.QueryRowContext(ctx, `SELECT slug, COALESCE(title,''), COALESCE(region,''), living, COALESCE(lane,'') FROM subjects WHERE slug = ?`, slug).
		Scan(&sub.Slug, &sub.Title, &sub.Region, &living, &sub.Lane)
	if errors.Is(err, sql.ErrNoRows) {
		return sub, false, nil
	}
	sub.Living = living == 1
	return sub, err == nil, err
}

// GetFact returns one fact.
func (s *Store) GetFact(ctx context.Context, id int64) (Fact, error) {
	return getFact(ctx, s.db, id)
}

// Causes returns the direct causes of a fact with their notes.
func (s *Store) Causes(ctx context.Context, id int64) ([]CauseRef, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT cause_id, COALESCE(note,'') FROM causes WHERE effect_id = ? ORDER BY cause_id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CauseRef
	for rows.Next() {
		var c CauseRef
		if err := rows.Scan(&c.ID, &c.Note); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// Query filters facts. Empty fields match everything.
type Query struct {
	Subject string `json:"subject,omitempty"`
	Status  string `json:"status,omitempty"`
	Wave    *int   `json:"wave,omitempty"`
	Author  string `json:"author,omitempty"`
	Limit   int    `json:"limit,omitempty"`
}

// QueryFacts returns facts matching q, oldest first.
func (s *Store) QueryFacts(ctx context.Context, q Query) ([]Fact, error) {
	var where []string
	var args []any
	if q.Subject != "" {
		where = append(where, "subject = ?")
		args = append(args, q.Subject)
	}
	if q.Status != "" {
		where = append(where, "status = ?")
		args = append(args, q.Status)
	}
	if q.Wave != nil {
		where = append(where, "wave = ?")
		args = append(args, *q.Wave)
	}
	if q.Author != "" {
		where = append(where, "author = ?")
		args = append(args, q.Author)
	}
	sqlq := `SELECT ` + factCols + ` FROM facts`
	if len(where) > 0 {
		sqlq += " WHERE " + strings.Join(where, " AND ")
	}
	sqlq += " ORDER BY id"
	if q.Limit > 0 {
		sqlq += fmt.Sprintf(" LIMIT %d", q.Limit)
	}
	rows, err := s.db.QueryContext(ctx, sqlq, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Fact
	for rows.Next() {
		f, err := scanFact(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// UpsertSubject records or updates a subject from the graph.
func (s *Store) UpsertSubject(ctx context.Context, sub Subject) error {
	if strings.TrimSpace(sub.Slug) == "" {
		return rule(0, "bad_input", "subject slug is required")
	}
	if sub.Region != "" && !validRegion[sub.Region] {
		return rule(0, "bad_input", "unknown region %q", sub.Region)
	}
	living := 0
	if sub.Living {
		living = 1
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO subjects (slug, title, region, living, lane) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(slug) DO UPDATE SET title=excluded.title, region=excluded.region, living=excluded.living, lane=excluded.lane`,
		sub.Slug, nullIfEmpty(sub.Title), nullIfEmpty(sub.Region), living, nullIfEmpty(sub.Lane))
	return err
}

// GetSubject returns a subject, or ErrNotFound.
func (s *Store) GetSubject(ctx context.Context, slug string) (Subject, error) {
	sub, ok, err := getSubject(ctx, s.db, slug)
	if err != nil {
		return sub, err
	}
	if !ok {
		return sub, fmt.Errorf("subject %q: %w", slug, ErrNotFound)
	}
	return sub, nil
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func intOrNil(p *int) any {
	if p == nil {
		return nil
	}
	return *p
}

// AddFact validates a new fact against the laws and inserts it as proposed.
func (s *Store) AddFact(ctx context.Context, in NewFact) (Fact, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Fact{}, err
	}
	defer tx.Rollback()

	if err := validate(ctx, tx, in); err != nil {
		return Fact{}, err
	}

	res, err := tx.ExecContext(ctx, `INSERT INTO facts
		(subject, predicate, object, date_from, date_to, kind, status, carrier, arc, author, wave)
		VALUES (?, ?, ?, ?, ?, ?, 'proposed', ?, ?, ?, ?)`,
		in.Subject, in.Predicate, in.Object, intOrNil(in.DateFrom), intOrNil(in.DateTo), in.Kind,
		nullIfEmpty(in.Carrier), nullIfEmpty(in.Arc), in.Author, in.Wave)
	if err != nil {
		return Fact{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Fact{}, err
	}
	for _, c := range in.Causes {
		if _, err := tx.ExecContext(ctx, `INSERT INTO causes (effect_id, cause_id, note) VALUES (?, ?, ?)`, id, c.ID, nullIfEmpty(c.Note)); err != nil {
			return Fact{}, err
		}
	}
	f, err := getFact(ctx, tx, id)
	if err != nil {
		return Fact{}, err
	}
	return f, tx.Commit()
}

// Canonize promotes a proposed fact to canon. Every cause must already be
// canon and no open dispute may name the fact.
func (s *Store) Canonize(ctx context.Context, id int64) (Fact, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Fact{}, err
	}
	defer tx.Rollback()
	f, err := getFact(ctx, tx, id)
	if err != nil {
		return f, err
	}
	switch f.Status {
	case StatusCanon:
		return f, nil
	case StatusRetracted:
		return f, rule(0, "retracted", "fact %d is retracted and cannot become canon", id)
	}
	var pending []string
	rows, err := tx.QueryContext(ctx, `SELECT f.id, f.status FROM causes c JOIN facts f ON f.id = c.cause_id WHERE c.effect_id = ? AND f.status != 'canon'`, id)
	if err != nil {
		return f, err
	}
	for rows.Next() {
		var cid int64
		var st string
		if err := rows.Scan(&cid, &st); err != nil {
			rows.Close()
			return f, err
		}
		pending = append(pending, fmt.Sprintf("%d (%s)", cid, st))
	}
	rows.Close()
	if len(pending) > 0 {
		return f, rule(0, "causes_not_canon", "fact %d cannot become canon before its causes: %s", id, strings.Join(pending, ", "))
	}
	var open int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM disputes WHERE status = 'open' AND (fact_a = ? OR fact_b = ?)`, id, id).Scan(&open); err != nil {
		return f, err
	}
	if open > 0 {
		return f, rule(0, "open_dispute", "fact %d has %d open dispute(s)", id, open)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE facts SET status = 'canon' WHERE id = ?`, id); err != nil {
		return f, err
	}
	f.Status = StatusCanon
	return f, tx.Commit()
}

// Retract withdraws a fact. It refuses while any live fact still cites it,
// so no "Why?" chain is ever left dangling.
func (s *Store) Retract(ctx context.Context, id int64) (Fact, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Fact{}, err
	}
	defer tx.Rollback()
	f, err := getFact(ctx, tx, id)
	if err != nil {
		return f, err
	}
	if id == CanonZeroID {
		return f, rule(0, "canon_zero", "canon zero cannot be retracted")
	}
	var deps []string
	rows, err := tx.QueryContext(ctx, `SELECT f.id FROM causes c JOIN facts f ON f.id = c.effect_id WHERE c.cause_id = ? AND f.status != 'retracted' ORDER BY f.id`, id)
	if err != nil {
		return f, err
	}
	for rows.Next() {
		var d int64
		if err := rows.Scan(&d); err != nil {
			rows.Close()
			return f, err
		}
		deps = append(deps, fmt.Sprint(d))
	}
	rows.Close()
	if len(deps) > 0 {
		return f, rule(0, "has_dependents", "fact %d is still a cause of %s; retract those first", id, strings.Join(deps, ", "))
	}
	if _, err := tx.ExecContext(ctx, `UPDATE facts SET status = 'retracted' WHERE id = ?`, id); err != nil {
		return f, err
	}
	f.Status = StatusRetracted
	return f, tx.Commit()
}

package ledger

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"
)

// The HTTP client must surface the same typed errors as the Store, so agents
// can branch on law numbers and lock holders either way.
func TestClientRoundTrip(t *testing.T) {
	s := open(t)
	srv := httptest.NewServer(Handler(s))
	defer srv.Close()
	c := NewClient(srv.URL)
	ctx := context.Background()

	in := evac()
	in.Causes = nil
	_, err := c.AddFact(ctx, in)
	wantLaw(t, err, 1, "no_cause")

	f, err := c.AddFact(ctx, evac())
	if err != nil {
		t.Fatal(err)
	}
	w, err := c.Why(ctx, f.ID)
	if err != nil || w.Hops != 1 {
		t.Fatalf("why = %+v, %v", w, err)
	}
	if _, err := c.GetFact(ctx, 9999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	if _, err := c.AcquireLock(ctx, "atisha", "a", 0); err != nil {
		t.Fatal(err)
	}
	_, err = c.AcquireLock(ctx, "atisha", "b", 0)
	var le *LockedError
	if !errors.As(err, &le) || le.Lock.Agent != "a" {
		t.Fatalf("want LockedError, got %v", err)
	}
	fs, err := c.QueryFacts(ctx, Query{Subject: "vikramashila"})
	if err != nil || len(fs) != 1 {
		t.Fatalf("query = %v, %v", fs, err)
	}
	if err := c.UpsertSubject(ctx, Subject{Slug: "venice", Region: "europe"}); err != nil {
		t.Fatal(err)
	}
	if sub, err := c.GetSubject(ctx, "venice"); err != nil || sub.Region != "europe" {
		t.Fatalf("subject = %+v, %v", sub, err)
	}
	if _, err := c.Canonize(ctx, f.ID); err != nil {
		t.Fatal(err)
	}
}

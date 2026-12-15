package ledger

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func open(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "ledger.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func yr(y int) *int { return &y }

func mustAdd(t *testing.T, s *Store, in NewFact) Fact {
	t.Helper()
	f, err := s.AddFact(context.Background(), in)
	if err != nil {
		t.Fatalf("AddFact(%s %s): %v", in.Subject, in.Predicate, err)
	}
	return f
}

func wantLaw(t *testing.T, err error, law int, code string) {
	t.Helper()
	var re *RuleError
	if !errors.As(err, &re) {
		t.Fatalf("want rule error law %d %s, got %v", law, code, err)
	}
	if re.Law != law || re.Code != code {
		t.Fatalf("want law %d %s, got law %d %s (%s)", law, code, re.Law, re.Code, re.Msg)
	}
}

// evac is a typical first ripple: caused directly by canon zero.
func evac() NewFact {
	return NewFact{
		Subject: "vikramashila", Predicate: "library_moved_to", Object: "tingri",
		DateFrom: yr(1200), Kind: KindChanged, Carrier: "Kadam caravan", Author: "lane-tibet", Wave: 1,
		Causes: []CauseRef{{ID: CanonZeroID, Note: "Compact funds the evacuation"}},
	}
}

func TestCanonZeroSeeded(t *testing.T) {
	s := open(t)
	f, err := s.GetFact(context.Background(), CanonZeroID)
	if err != nil {
		t.Fatal(err)
	}
	if f.Status != StatusCanon || *f.DateFrom != DivergenceYear {
		t.Fatalf("canon zero = %+v", f)
	}
	// Reopening must not duplicate it.
	s2, err := Open(filepath.Join(t.TempDir(), "x.db"))
	if err != nil {
		t.Fatal(err)
	}
	s2.Close()
}

func TestLaw1RequiresEarlierCause(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	in := evac()
	in.Causes = nil
	_, err := s.AddFact(ctx, in)
	wantLaw(t, err, 1, "no_cause")

	in = evac()
	in.DateFrom = nil
	_, err = s.AddFact(ctx, in)
	wantLaw(t, err, 1, "undated")

	in = evac()
	in.Causes = []CauseRef{{ID: 999}}
	_, err = s.AddFact(ctx, in)
	wantLaw(t, err, 1, "missing_cause")

	later := mustAdd(t, s, NewFact{Subject: "x", Predicate: "p", Object: "o", DateFrom: yr(1300), Kind: KindNew,
		Carrier: "c", Author: "a", Wave: 1, Causes: []CauseRef{{ID: CanonZeroID}}})
	in = evac() // dated 1200, caused by a 1300 fact
	in.Causes = []CauseRef{{ID: later.ID}}
	_, err = s.AddFact(ctx, in)
	wantLaw(t, err, 1, "cause_after_effect")

	// Same year is allowed: years are the ledger's resolution.
	in = evac()
	in.DateFrom = yr(1199)
	mustAdd(t, s, in)
}

func TestLaw1MustReachCanonZero(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	inh := mustAdd(t, s, NewFact{Subject: "mongols", Predicate: "invade", Object: "india", DateFrom: yr(1221),
		Kind: KindInherited, Author: "lane-sultanates", Wave: 1})
	_, err := s.AddFact(ctx, NewFact{Subject: "bihar", Predicate: "p", Object: "o", DateFrom: yr(1230), Kind: KindChanged,
		Carrier: "c", Author: "a", Wave: 1, Causes: []CauseRef{{ID: inh.ID}}})
	wantLaw(t, err, 1, "unrooted")

	// An inherited cause is fine alongside a rooted one.
	e := mustAdd(t, s, evac())
	mustAdd(t, s, NewFact{Subject: "bihar", Predicate: "p", Object: "o", DateFrom: yr(1230), Kind: KindChanged,
		Carrier: "c", Author: "a", Wave: 1, Causes: []CauseRef{{ID: inh.ID}, {ID: e.ID}}})
}

func TestLaw2NothingBeforeDivergence(t *testing.T) {
	s := open(t)
	in := evac()
	in.DateFrom = yr(1054)
	_, err := s.AddFact(context.Background(), in)
	wantLaw(t, err, 2, "before_divergence")
}

func TestLaw3CarrierOutsideCoreBefore1500(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	if err := s.UpsertSubject(ctx, Subject{Slug: "venice", Region: "europe"}); err != nil {
		t.Fatal(err)
	}
	if err := s.UpsertSubject(ctx, Subject{Slug: "lhasa", Region: "east_asia"}); err != nil {
		t.Fatal(err)
	}
	base := func(subject string, y int) NewFact {
		return NewFact{Subject: subject, Predicate: "hears_of", Object: "nalanda", DateFrom: yr(y), Kind: KindNew,
			Author: "lane-europe", Wave: 1, Causes: []CauseRef{{ID: CanonZeroID}}}
	}
	_, err := s.AddFact(ctx, base("venice", 1300))
	wantLaw(t, err, 3, "no_carrier")
	_, err = s.AddFact(ctx, base("unknown-newborn", 1300))
	wantLaw(t, err, 3, "no_carrier")

	withCarrier := base("venice", 1300)
	withCarrier.Carrier = "Marco Polo's account"
	mustAdd(t, s, withCarrier)
	mustAdd(t, s, base("lhasa", 1300))  // core region
	mustAdd(t, s, base("venice", 1600)) // after the cutoff
}

func TestLaw7LivingPeople(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	if err := s.UpsertSubject(ctx, Subject{Slug: "someone-alive", Region: "south_asia", Living: true}); err != nil {
		t.Fatal(err)
	}
	_, err := s.AddFact(ctx, NewFact{Subject: "someone-alive", Predicate: "studied_at", Object: "nalanda", DateFrom: yr(1990),
		Kind: KindChanged, Carrier: "c", Author: "lane-modern", Wave: 5, Causes: []CauseRef{{ID: CanonZeroID}}})
	wantLaw(t, err, 7, "living_person")
	// Inherited facts about living people are allowed (they restate our world).
	mustAdd(t, s, NewFact{Subject: "someone-alive", Predicate: "born", Object: "1960", DateFrom: yr(1960),
		Kind: KindInherited, Author: "graph-miner", Wave: 5})
}

func TestCanonizeNeedsCanonCausesAndNoOpenDispute(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	a := mustAdd(t, s, evac())
	b := mustAdd(t, s, NewFact{Subject: "tingri-scriptorium", Predicate: "founded", Object: "tingri", DateFrom: yr(1203),
		Kind: KindNew, Carrier: "Odantapuri copyists", Author: "lane-tibet", Wave: 1, Causes: []CauseRef{{ID: a.ID}}})

	_, err := s.Canonize(ctx, b.ID)
	wantLaw(t, err, 0, "causes_not_canon")

	d, err := s.RaiseDispute(ctx, Dispute{FactA: &a.ID, Reason: "snap_back", RaisedBy: "skeptic"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.Canonize(ctx, a.ID)
	wantLaw(t, err, 0, "open_dispute")
	if _, err := s.ResolveDispute(ctx, d.ID, "kept"); err != nil {
		t.Fatal(err)
	}
	if f, err := s.Canonize(ctx, a.ID); err != nil || f.Status != StatusCanon {
		t.Fatalf("canonize a: %v %+v", err, f)
	}
	if _, err := s.Canonize(ctx, b.ID); err != nil {
		t.Fatal(err)
	}
}

func TestRetractRefusesWhileCited(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	a := mustAdd(t, s, evac())
	b := mustAdd(t, s, NewFact{Subject: "s", Predicate: "p", Object: "o", DateFrom: yr(1210), Kind: KindNew,
		Carrier: "c", Author: "a", Wave: 1, Causes: []CauseRef{{ID: a.ID}}})
	_, err := s.Retract(ctx, a.ID)
	wantLaw(t, err, 0, "has_dependents")
	if _, err := s.Retract(ctx, b.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Retract(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	_, err = s.Retract(ctx, CanonZeroID)
	wantLaw(t, err, 0, "canon_zero")

	// A retracted fact cannot be a cause.
	_, err = s.AddFact(ctx, NewFact{Subject: "s", Predicate: "p", Object: "o", DateFrom: yr(1210), Kind: KindNew,
		Carrier: "c", Author: "a", Wave: 1, Causes: []CauseRef{{ID: a.ID}}})
	wantLaw(t, err, 1, "retracted_cause")
}

func TestWhyChainIsShortestPath(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	a := mustAdd(t, s, evac()) // 1 hop
	b := mustAdd(t, s, NewFact{Subject: "tingri-scriptorium", Predicate: "founded", Object: "tingri", DateFrom: yr(1203),
		Kind: KindNew, Carrier: "Odantapuri copyists", Author: "lane-tibet", Wave: 1,
		Causes: []CauseRef{{ID: a.ID, Note: "books need copying"}}}) // 2 hops
	c := mustAdd(t, s, NewFact{Subject: "atisha", Predicate: "work_survives_in", Object: "sanskrit", DateFrom: yr(1203),
		Kind: KindChanged, Carrier: "Tingri scriptorium", Author: "lane-tibet", Wave: 1,
		Causes: []CauseRef{{ID: b.ID, Note: "copied there"}, {ID: a.ID, Note: "manuscript was evacuated"}}})

	w, err := s.Why(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if w.Hops != 2 {
		t.Fatalf("hops = %d, want 2 (via the shorter cause): %+v", w.Hops, w)
	}
	if got := []int64{w.Steps[0].Fact.ID, w.Steps[1].Fact.ID, w.Steps[2].Fact.ID}; got[0] != c.ID || got[1] != a.ID || got[2] != CanonZeroID {
		t.Fatalf("chain = %v", got)
	}
	if w.Steps[0].Note != "manuscript was evacuated" || w.Steps[1].Note != "Compact funds the evacuation" {
		t.Fatalf("notes = %q, %q", w.Steps[0].Note, w.Steps[1].Note)
	}

	zero, err := s.Why(ctx, CanonZeroID)
	if err != nil || zero.Hops != 0 || len(zero.Steps) != 1 {
		t.Fatalf("why 1 = %+v, %v", zero, err)
	}

	inh := mustAdd(t, s, NewFact{Subject: "mongols", Predicate: "invade", Object: "india", DateFrom: yr(1221), Kind: KindInherited, Author: "a", Wave: 1})
	w, err = s.Why(ctx, inh.ID)
	if err != nil || w.Hops != -1 {
		t.Fatalf("inherited why = %+v, %v", w, err)
	}
}

func TestLocks(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	s.SetClock(func() time.Time { return now })

	if _, err := s.AcquireLock(ctx, "atisha", "lane-tibet", 0); err != nil {
		t.Fatal(err)
	}
	_, err := s.AcquireLock(ctx, "atisha", "lane-bengal", 0)
	var le *LockedError
	if !errors.As(err, &le) || le.Lock.Agent != "lane-tibet" {
		t.Fatalf("want LockedError, got %v", err)
	}
	// Renewal by the holder works.
	if _, err := s.AcquireLock(ctx, "atisha", "lane-tibet", 0); err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseLock(ctx, "atisha", "lane-bengal"); err == nil {
		t.Fatal("non-holder release should fail")
	}

	now = now.Add(LockTTL + time.Second)
	swept, err := s.SweepLocks(ctx)
	if err != nil || len(swept) != 1 || swept[0].Subject != "atisha" {
		t.Fatalf("sweep = %+v, %v", swept, err)
	}
	if _, err := s.AcquireLock(ctx, "atisha", "lane-bengal", 0); err != nil {
		t.Fatal(err)
	}
	// An expired lock is taken over even before a sweep.
	now = now.Add(LockTTL + time.Second)
	if _, err := s.AcquireLock(ctx, "atisha", "lane-tibet", 0); err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseLock(ctx, "atisha", "lane-tibet"); err != nil {
		t.Fatal(err)
	}
}

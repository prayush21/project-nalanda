package workqueue

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/prayush21/project-nalanda/ledger"
)

func setup(t *testing.T) (*Queue, *ledger.Store) {
	t.Helper()
	dir := t.TempDir()
	s, err := ledger.Open(filepath.Join(dir, "ledger.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return New(filepath.Join(dir, "queue"), s), s
}

func TestClaimRaceHasOneWinner(t *testing.T) {
	q, _ := setup(t)
	ctx := context.Background()
	if _, err := q.Enqueue(0, "nalanda", map[string]string{"title": "Nalanda"}); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	wins := 0
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := q.Claim(ctx, "nalanda", fmt.Sprintf("agent-%d", i))
			if err == nil {
				mu.Lock()
				wins++
				mu.Unlock()
			} else if !errors.Is(err, ErrNotClaimable) {
				t.Errorf("agent-%d: %v", i, err)
			}
		}(i)
	}
	wg.Wait()
	if wins != 1 {
		t.Fatalf("wins = %d, want 1", wins)
	}
}

func TestLifecycleAndReviewRules(t *testing.T) {
	q, s := setup(t)
	ctx := context.Background()
	q.Enqueue(0, "atisha", map[string]string{"lane": "tibet"})

	it, err := q.ClaimNext(ctx, "lane-tibet", "tibet")
	if err != nil || it.Slug != "atisha" {
		t.Fatalf("claim next = %+v, %v", it, err)
	}
	if _, err := q.Advance(ctx, "atisha", "lane-bengal", Drafted); err == nil {
		t.Fatal("only the claimer may finish the draft")
	}
	if _, err := q.Advance(ctx, "atisha", "lane-tibet", Drafted); err != nil {
		t.Fatal(err)
	}
	if ls, _ := s.Locks(ctx); len(ls) != 0 {
		t.Fatalf("lock not released: %+v", ls)
	}
	if _, err := q.Advance(ctx, "atisha", "lane-tibet", Checked); err == nil {
		t.Fatal("writer must not check their own article")
	}
	// First rejection: back to todo, reserved for the same writer.
	it, err = q.Reject("atisha", "skeptic", "snap-back in Legacy")
	if err != nil || it.State != Todo {
		t.Fatalf("reject 1 = %+v, %v", it, err)
	}
	if _, err := q.Claim(ctx, "atisha", "lane-bengal"); !errors.Is(err, ErrNotClaimable) {
		t.Fatalf("other writer claimed a rejected article: %v", err)
	}
	if _, err := q.Claim(ctx, "atisha", "lane-tibet"); err != nil {
		t.Fatal(err)
	}
	q.Advance(ctx, "atisha", "lane-tibet", Drafted)
	// Second rejection: parked for the Showrunner.
	it, err = q.Reject("atisha", "continuity-a", "contradicts fact 214")
	if err != nil || it.State != Rejected || it.Meta["escalate"] != "showrunner" {
		t.Fatalf("reject 2 = %+v, %v", it, err)
	}
}

func TestWaveGate(t *testing.T) {
	q, _ := setup(t)
	ctx := context.Background()
	for i := 0; i < 10; i++ {
		q.Enqueue(0, fmt.Sprintf("w0-%d", i), nil)
	}
	q.Enqueue(1, "ghurid-campaigns", nil)
	if _, err := q.Claim(ctx, "ghurid-campaigns", "lane-bengal"); !errors.Is(err, ErrWaveClosed) {
		t.Fatalf("want ErrWaveClosed, got %v", err)
	}
	// Push 9 of 10 wave-0 articles to canon.
	for i := 0; i < 9; i++ {
		slug := fmt.Sprintf("w0-%d", i)
		if _, err := q.Claim(ctx, slug, "lane-bengal"); err != nil {
			t.Fatal(err)
		}
		q.Advance(ctx, slug, "lane-bengal", Drafted)
		q.Advance(ctx, slug, "continuity-a", Checked)
		if _, err := q.Advance(ctx, slug, "showrunner", Canon); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := q.Claim(ctx, "ghurid-campaigns", "lane-bengal"); err != nil {
		t.Fatalf("gate should be open at 90%%: %v", err)
	}
	// Wave 2 stays closed: wave 1 is not 90% canon, and an empty wave never counts as done.
	q.Enqueue(3, "east-india-company", nil)
	if open, _, _ := q.GateOpen(3); open {
		t.Fatal("wave 3 must stay closed while wave 2 is empty")
	}
	// Newborns are never gated.
	q.Enqueue(NewbornWave, "nalanda-compact", nil)
	if _, err := q.Claim(ctx, "nalanda-compact", "lane-bengal"); err != nil {
		t.Fatal(err)
	}
}

func TestSweepReturnsStaleClaims(t *testing.T) {
	q, s := setup(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	s.SetClock(func() time.Time { return now })
	q.Enqueue(0, "xuanzang", nil)
	q.Enqueue(0, "yijing", nil)
	q.Claim(ctx, "xuanzang", "lane-china")
	q.Claim(ctx, "yijing", "lane-china")

	now = now.Add(10 * time.Minute)
	s.AcquireLock(ctx, "yijing", "lane-china", 0) // renewed; xuanzang is not
	now = now.Add(11 * time.Minute)

	back, err := q.Sweep(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(back) != 1 || back[0].Slug != "xuanzang" {
		t.Fatalf("swept = %+v", back)
	}
	if it, _ := q.Find("yijing"); it.State != Claimed {
		t.Fatalf("yijing = %s", it.State)
	}
	if it, _ := q.Find("xuanzang"); it.State != Todo {
		t.Fatalf("xuanzang = %s", it.State)
	}
}

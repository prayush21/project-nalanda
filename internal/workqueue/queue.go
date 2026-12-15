// Package workqueue is the file-based work queue the 20 agents share.
//
// Each article is one file under queue/w<N>/, and its state is in the file
// name: <slug>.todo, <slug>.claimed.<agent>, <slug>.drafted, <slug>.checked,
// <slug>.canon or <slug>.rejected. A state change is a rename, and a rename
// is atomic, so two agents can never claim the same article: the loser's
// rename fails because the .todo file is already gone.
package workqueue

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/prayush21/project-nalanda/ledger"
)

// States.
const (
	Todo     = "todo"
	Claimed  = "claimed"
	Drafted  = "drafted"
	Checked  = "checked"
	Canon    = "canon"
	Rejected = "rejected"
)

// GateShare is the share of wave N-1 that must be canon before wave N opens.
const GateShare = 0.9

// NewbornWave is never gated: newborn articles appear whenever a canon fact
// links to an unknown subject.
const NewbornWave = 6

var (
	slugRe  = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	agentRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

	// ErrNotClaimable means the article is not in todo (someone else won).
	ErrNotClaimable = errors.New("not claimable")
	// ErrWaveClosed means the wave gate has not opened yet.
	ErrWaveClosed = errors.New("wave closed")
	// ErrNoWork means nothing is claimable for this agent right now.
	ErrNoWork = errors.New("no claimable article")
)

// Item is one article in the queue.
type Item struct {
	Wave  int
	Slug  string
	State string
	Agent string // set when State is Claimed
	Path  string
	Meta  map[string]string // "key: value" lines in the file
}

// Queue is rooted at the repo's queue/ directory and coordinates with the
// ledger for subject locks.
type Queue struct {
	Root   string
	Ledger ledger.API
}

// New returns a queue rooted at root.
func New(root string, l ledger.API) *Queue { return &Queue{Root: root, Ledger: l} }

func (q *Queue) waveDir(w int) string { return filepath.Join(q.Root, fmt.Sprintf("w%d", w)) }

func fileName(slug, state, agent string) string {
	if state == Claimed {
		return slug + "." + Claimed + "." + agent
	}
	return slug + "." + state
}

func parseName(name string) (slug, state, agent string, ok bool) {
	parts := strings.SplitN(name, ".", 3)
	if len(parts) < 2 || !slugRe.MatchString(parts[0]) {
		return "", "", "", false
	}
	switch parts[1] {
	case Todo, Drafted, Checked, Canon, Rejected:
		return parts[0], parts[1], "", len(parts) == 2
	case Claimed:
		if len(parts) == 3 && agentRe.MatchString(parts[2]) {
			return parts[0], Claimed, parts[2], true
		}
	}
	return "", "", "", false
}

// Enqueue adds a new todo article to a wave. Meta is written as "key: value"
// lines (for example title, real_title, lane).
func (q *Queue) Enqueue(wave int, slug string, meta map[string]string) (Item, error) {
	if !slugRe.MatchString(slug) {
		return Item{}, fmt.Errorf("bad slug %q: use lower case letters, digits and hyphens", slug)
	}
	if it, err := q.Find(slug); err == nil {
		return it, fmt.Errorf("%s already queued in w%d as %s", slug, it.Wave, it.State)
	}
	if err := os.MkdirAll(q.waveDir(wave), 0o755); err != nil {
		return Item{}, err
	}
	var b strings.Builder
	keys := make([]string, 0, len(meta))
	for k := range meta {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(&b, "%s: %s\n", k, meta[k])
	}
	path := filepath.Join(q.waveDir(wave), fileName(slug, Todo, ""))
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return Item{}, err
	}
	defer f.Close()
	if _, err := f.WriteString(b.String()); err != nil {
		return Item{}, err
	}
	return Item{Wave: wave, Slug: slug, State: Todo, Path: path, Meta: meta}, nil
}

// List returns every item in a wave, sorted by slug.
func (q *Queue) List(wave int) ([]Item, error) {
	entries, err := os.ReadDir(q.waveDir(wave))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Item
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		slug, state, agent, ok := parseName(e.Name())
		if !ok {
			continue
		}
		out = append(out, Item{Wave: wave, Slug: slug, State: state, Agent: agent, Path: filepath.Join(q.waveDir(wave), e.Name())})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Slug < out[j].Slug })
	return out, nil
}

// Find locates an article in any wave.
func (q *Queue) Find(slug string) (Item, error) {
	for w := 0; w <= NewbornWave; w++ {
		matches, _ := filepath.Glob(filepath.Join(q.waveDir(w), slug+".*"))
		for _, m := range matches {
			s, state, agent, ok := parseName(filepath.Base(m))
			if ok && s == slug {
				it := Item{Wave: w, Slug: slug, State: state, Agent: agent, Path: m}
				it.Meta, _ = readMeta(m)
				return it, nil
			}
		}
	}
	return Item{}, fmt.Errorf("%s: %w", slug, os.ErrNotExist)
}

func readMeta(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	meta := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if k, v, ok := strings.Cut(sc.Text(), ":"); ok {
			meta[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return meta, sc.Err()
}

func appendLine(path, line string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = fmt.Fprintln(f, line)
	return err
}

// GateOpen reports whether a wave may be claimed: wave 0 and the newborn
// wave always may; wave N needs wave N-1 to be open, populated, and at least
// GateShare canon. An empty earlier wave keeps later waves closed, so a wave
// the Graph Miner has not filled yet cannot be skipped.
func (q *Queue) GateOpen(wave int) (bool, float64, error) {
	if wave <= 0 || wave == NewbornWave {
		return true, 1, nil
	}
	if open, _, err := q.GateOpen(wave - 1); err != nil || !open {
		return false, 0, err
	}
	prev, err := q.List(wave - 1)
	if err != nil {
		return false, 0, err
	}
	if len(prev) == 0 {
		return false, 0, nil
	}
	canon := 0
	for _, it := range prev {
		if it.State == Canon {
			canon++
		}
	}
	share := float64(canon) / float64(len(prev))
	return share >= GateShare, share, nil
}

// Claim takes one todo article for agent: the rename arbitrates, then the
// ledger lock on the subject is taken. If the lock fails the claim is undone.
func (q *Queue) Claim(ctx context.Context, slug, agent string) (Item, error) {
	if !agentRe.MatchString(agent) {
		return Item{}, fmt.Errorf("bad agent id %q", agent)
	}
	it, err := q.Find(slug)
	if err != nil {
		return Item{}, err
	}
	if it.State != Todo {
		return it, fmt.Errorf("%s is %s: %w", slug, it.State, ErrNotClaimable)
	}
	if w := it.Meta["writer"]; w != "" && it.Meta["rejections"] != "" && w != agent {
		return it, fmt.Errorf("%s was rejected once and goes back to its writer %s: %w", slug, w, ErrNotClaimable)
	}
	open, share, err := q.GateOpen(it.Wave)
	if err != nil {
		return it, err
	}
	if !open {
		return it, fmt.Errorf("w%d opens at %.0f%% of w%d canon, now %.0f%%: %w", it.Wave, GateShare*100, it.Wave-1, share*100, ErrWaveClosed)
	}
	dst := filepath.Join(filepath.Dir(it.Path), fileName(slug, Claimed, agent))
	if err := os.Rename(it.Path, dst); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return it, fmt.Errorf("%s was claimed first by someone else: %w", slug, ErrNotClaimable)
		}
		return it, err
	}
	if _, err := q.Ledger.AcquireLock(ctx, slug, agent, ledger.LockTTL); err != nil {
		if rerr := os.Rename(dst, it.Path); rerr != nil {
			return it, fmt.Errorf("lock failed (%v) and undo failed: %w", err, rerr)
		}
		return it, err
	}
	it.State, it.Agent, it.Path = Claimed, agent, dst
	return it, nil
}

// ClaimNext claims the first todo article in the lowest open wave. If lane is
// set, only articles whose "lane" meta matches are considered.
func (q *Queue) ClaimNext(ctx context.Context, agent, lane string) (Item, error) {
	for w := 0; w <= NewbornWave; w++ {
		open, _, err := q.GateOpen(w)
		if err != nil {
			return Item{}, err
		}
		if !open {
			continue
		}
		items, err := q.List(w)
		if err != nil {
			return Item{}, err
		}
		for _, it := range items {
			if it.State != Todo {
				continue
			}
			if lane != "" {
				meta, _ := readMeta(it.Path)
				if meta["lane"] != lane {
					continue
				}
			}
			got, err := q.Claim(ctx, it.Slug, agent)
			if errors.Is(err, ErrNotClaimable) {
				continue // lost a race; try the next one
			}
			var le *ledger.LockedError
			if errors.As(err, &le) {
				continue
			}
			return got, err
		}
	}
	return Item{}, ErrNoWork
}

// transitions lists who may move an article from one state to the next.
var transitions = map[string]string{
	Claimed: Drafted, // the claiming writer
	Drafted: Checked, // a checker
	Checked: Canon,   // the Showrunner or auto-canonize
}

// Advance moves an article one step forward. Only the claimer may finish a
// draft, and doing so releases the subject lock.
func (q *Queue) Advance(ctx context.Context, slug, agent, to string) (Item, error) {
	it, err := q.Find(slug)
	if err != nil {
		return it, err
	}
	if transitions[it.State] != to {
		return it, fmt.Errorf("%s is %s; it can only move to %q", slug, it.State, transitions[it.State])
	}
	if it.State == Claimed && it.Agent != agent {
		return it, fmt.Errorf("%s is claimed by %s, not %s", slug, it.Agent, agent)
	}
	if to == Checked && it.Meta["writer"] == agent {
		return it, fmt.Errorf("checkers never review their own writing (%s wrote %s)", agent, slug)
	}
	dst := filepath.Join(filepath.Dir(it.Path), fileName(slug, to, ""))
	if err := os.Rename(it.Path, dst); err != nil {
		return it, err
	}
	stamp := fmt.Sprintf("%s: %s %s", to, agent, time.Now().UTC().Format(time.RFC3339))
	if it.State == Claimed {
		stamp = "writer: " + agent + "\n" + stamp
	}
	if err := appendLine(dst, stamp); err != nil {
		return it, err
	}
	if it.State == Claimed {
		if err := q.Ledger.ReleaseLock(ctx, slug, agent); err != nil {
			return it, err
		}
	}
	it.State, it.Agent, it.Path = to, "", dst
	return it, nil
}

// Reject sends a drafted or checked article back. The first rejection
// returns it to its writer as todo (with writer meta kept so ClaimNext
// tooling can route it); a second rejection parks it as rejected for the
// Showrunner.
func (q *Queue) Reject(slug, by, reason string) (Item, error) {
	it, err := q.Find(slug)
	if err != nil {
		return it, err
	}
	if it.State != Drafted && it.State != Checked {
		return it, fmt.Errorf("%s is %s; only drafted or checked articles can be rejected", slug, it.State)
	}
	n, _ := strconv.Atoi(it.Meta["rejections"])
	n++
	to := Todo
	if n >= 2 {
		to = Rejected
	}
	dst := filepath.Join(filepath.Dir(it.Path), fileName(slug, to, ""))
	if err := os.Rename(it.Path, dst); err != nil {
		return it, err
	}
	line := fmt.Sprintf("rejections: %d\nrejected_by: %s %s\nreason: %s", n, by, time.Now().UTC().Format(time.RFC3339), strings.ReplaceAll(reason, "\n", " "))
	if to == Rejected {
		line += "\nescalate: showrunner"
	}
	if err := appendLine(dst, line); err != nil {
		return it, err
	}
	it.State, it.Path = to, dst
	it.Meta, _ = readMeta(dst)
	return it, nil
}

// Sweep returns stale claims to todo: any claimed file whose ledger lock is
// gone or expired. It sweeps the ledger's expired locks first.
func (q *Queue) Sweep(ctx context.Context) ([]Item, error) {
	if _, err := q.Ledger.SweepLocks(ctx); err != nil {
		return nil, err
	}
	locks, err := q.Ledger.Locks(ctx)
	if err != nil {
		return nil, err
	}
	held := map[string]string{}
	for _, l := range locks {
		held[l.Subject] = l.Agent
	}
	var returned []Item
	for w := 0; w <= NewbornWave; w++ {
		items, err := q.List(w)
		if err != nil {
			return nil, err
		}
		for _, it := range items {
			if it.State != Claimed || held[it.Slug] == it.Agent {
				continue
			}
			dst := filepath.Join(filepath.Dir(it.Path), fileName(it.Slug, Todo, ""))
			if err := os.Rename(it.Path, dst); err != nil {
				if errors.Is(err, os.ErrNotExist) {
					continue // the writer finished meanwhile
				}
				return returned, err
			}
			_ = appendLine(dst, fmt.Sprintf("stale_claim: %s %s", it.Agent, time.Now().UTC().Format(time.RFC3339)))
			it.State, it.Path = Todo, dst
			returned = append(returned, it)
		}
	}
	return returned, nil
}

// WaveStatus summarises one wave for board.md.
type WaveStatus struct {
	Wave   int
	Counts map[string]int
	Total  int
	Open   bool
	Share  float64 // share of this wave in canon
}

// Status returns per-wave counts and gate state.
func (q *Queue) Status() ([]WaveStatus, error) {
	var out []WaveStatus
	for w := 0; w <= NewbornWave; w++ {
		items, err := q.List(w)
		if err != nil {
			return nil, err
		}
		ws := WaveStatus{Wave: w, Counts: map[string]int{}, Total: len(items)}
		for _, it := range items {
			ws.Counts[it.State]++
		}
		if ws.Total > 0 {
			ws.Share = float64(ws.Counts[Canon]) / float64(ws.Total)
		}
		ws.Open, _, err = q.GateOpen(w)
		if err != nil {
			return nil, err
		}
		out = append(out, ws)
	}
	return out, nil
}

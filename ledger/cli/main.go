// Command ledger is the agents' interface to the canon ledger.
//
//	ledger add      [--file f.json | flags]   propose a fact (JSON on stdin if no flags)
//	ledger get      <id>
//	ledger query    [--subject s] [--status s] [--wave n] [--author a]
//	ledger why      <id> [--json]             print the chain back to canon zero
//	ledger canonize <id>
//	ledger retract  <id>
//	ledger subject  <slug> [--region r] [--living] [--lane l] [--title t]
//	ledger lock     <subject> --agent a [--ttl 20m]
//	ledger unlock   <subject> --agent a
//	ledger locks
//	ledger sweep                              drop expired locks, print them
//	ledger dispute  --a id [--b id] --reason r --by agent [--detail text]
//	ledger disputes [--status open|resolved]
//	ledger resolve  <dispute-id> --resolution text
//
// It talks to a running ledgerd when LEDGER_URL is set, otherwise it opens
// the SQLite file at LEDGER_DB (default ledger/ledger.db) directly.
//
// Exit codes: 0 ok, 1 other error, 2 a law or ledger rule refused it,
// 3 the subject is locked, 4 not found.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/prayush21/project-nalanda/ledger"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}
	api, closeFn, err := connect()
	if err != nil {
		fail(err)
	}
	defer closeFn()
	if err := run(context.Background(), api, os.Args[1], os.Args[2:], os.Stdin, os.Stdout); err != nil {
		fail(err)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: ledger add|get|query|why|canonize|retract|subject|lock|unlock|locks|sweep|dispute|disputes|resolve ...")
}

func connect() (ledger.API, func(), error) {
	if u := os.Getenv("LEDGER_URL"); u != "" {
		return ledger.NewClient(u), func() {}, nil
	}
	path := os.Getenv("LEDGER_DB")
	if path == "" {
		path = "ledger/ledger.db"
	}
	s, err := ledger.Open(path)
	if err != nil {
		return nil, nil, err
	}
	return s, func() { s.Close() }, nil
}

func fail(err error) {
	var re *ledger.RuleError
	var le *ledger.LockedError
	code := 1
	switch {
	case errors.As(err, &re):
		code = 2
	case errors.As(err, &le):
		code = 3
	case errors.Is(err, ledger.ErrNotFound):
		code = 4
	}
	fmt.Fprintln(os.Stderr, "ledger:", err)
	os.Exit(code)
}

func printJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func parseID(args []string) (int64, []string, error) {
	if len(args) == 0 {
		return 0, nil, errors.New("missing id")
	}
	id, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		return 0, nil, fmt.Errorf("bad id %q", args[0])
	}
	return id, args[1:], nil
}

// intFlag is an optional int flag.
type intFlag struct{ v *int }

func (f *intFlag) String() string {
	if f.v == nil {
		return ""
	}
	return strconv.Itoa(*f.v)
}
func (f *intFlag) Set(s string) error {
	n, err := strconv.Atoi(s)
	if err != nil {
		return err
	}
	f.v = &n
	return nil
}

// causeList collects --cause id[:note].
type causeList []ledger.CauseRef

func (c *causeList) String() string { return fmt.Sprint(*c) }
func (c *causeList) Set(s string) error {
	idPart, note, _ := strings.Cut(s, ":")
	id, err := strconv.ParseInt(strings.TrimSpace(idPart), 10, 64)
	if err != nil {
		return fmt.Errorf("cause must be id or id:note, got %q", s)
	}
	*c = append(*c, ledger.CauseRef{ID: id, Note: strings.TrimSpace(note)})
	return nil
}

func run(ctx context.Context, api ledger.API, cmd string, args []string, stdin io.Reader, out io.Writer) error {
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	switch cmd {
	case "add":
		file := fs.String("file", "", "read the NewFact JSON from this file ('-' for stdin)")
		var in ledger.NewFact
		var from, to intFlag
		var causes causeList
		fs.StringVar(&in.Subject, "subject", "", "")
		fs.StringVar(&in.Predicate, "predicate", "", "")
		fs.StringVar(&in.Object, "object", "", "")
		fs.Var(&from, "from", "date_from (year, negative for BCE)")
		fs.Var(&to, "to", "date_to")
		fs.StringVar(&in.Kind, "kind", "", "inherited|changed|new|erased")
		fs.StringVar(&in.Carrier, "carrier", "", "")
		fs.StringVar(&in.Arc, "arc", "", "")
		fs.StringVar(&in.Author, "author", os.Getenv("AGENT_ID"), "agent id (default $AGENT_ID)")
		fs.IntVar(&in.Wave, "wave", 0, "")
		fs.Var(&causes, "cause", "cause id[:note], repeatable")
		if err := fs.Parse(args); err != nil {
			return err
		}
		if *file != "" || in.Subject == "" {
			var r io.Reader = stdin
			if *file != "" && *file != "-" {
				f, err := os.Open(*file)
				if err != nil {
					return err
				}
				defer f.Close()
				r = f
			}
			in = ledger.NewFact{}
			if err := json.NewDecoder(r).Decode(&in); err != nil {
				return fmt.Errorf("read fact JSON: %w", err)
			}
		} else {
			in.DateFrom, in.DateTo, in.Causes = from.v, to.v, causes
		}
		f, err := api.AddFact(ctx, in)
		if err != nil {
			return err
		}
		return printJSON(out, f)

	case "get":
		id, _, err := parseID(args)
		if err != nil {
			return err
		}
		f, err := api.GetFact(ctx, id)
		if err != nil {
			return err
		}
		cs, err := api.Causes(ctx, id)
		if err != nil {
			return err
		}
		return printJSON(out, map[string]any{"fact": f, "causes": cs})

	case "query":
		var q ledger.Query
		var wave intFlag
		fs.StringVar(&q.Subject, "subject", "", "")
		fs.StringVar(&q.Status, "status", "", "")
		fs.StringVar(&q.Author, "author", "", "")
		fs.Var(&wave, "wave", "")
		fs.IntVar(&q.Limit, "limit", 0, "")
		if err := fs.Parse(args); err != nil {
			return err
		}
		q.Wave = wave.v
		facts, err := api.QueryFacts(ctx, q)
		if err != nil {
			return err
		}
		if facts == nil {
			facts = []ledger.Fact{}
		}
		return printJSON(out, facts)

	case "why":
		id, rest, err := parseID(args)
		if err != nil {
			return err
		}
		asJSON := fs.Bool("json", false, "")
		if err := fs.Parse(rest); err != nil {
			return err
		}
		w, err := api.Why(ctx, id)
		if err != nil {
			return err
		}
		if *asJSON {
			return printJSON(out, w)
		}
		return printWhy(out, w)

	case "canonize", "retract":
		id, _, err := parseID(args)
		if err != nil {
			return err
		}
		var f ledger.Fact
		if cmd == "canonize" {
			f, err = api.Canonize(ctx, id)
		} else {
			f, err = api.Retract(ctx, id)
		}
		if err != nil {
			return err
		}
		return printJSON(out, f)

	case "subject":
		if len(args) == 0 {
			return errors.New("missing slug")
		}
		sub := ledger.Subject{Slug: args[0]}
		fs.StringVar(&sub.Region, "region", "", "")
		fs.StringVar(&sub.Title, "title", "", "")
		fs.StringVar(&sub.Lane, "lane", "", "")
		fs.BoolVar(&sub.Living, "living", false, "")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if fs.NFlag() == 0 {
			got, err := api.GetSubject(ctx, sub.Slug)
			if err != nil {
				return err
			}
			return printJSON(out, got)
		}
		if err := api.UpsertSubject(ctx, sub); err != nil {
			return err
		}
		return printJSON(out, sub)

	case "lock", "unlock":
		if len(args) == 0 {
			return errors.New("missing subject")
		}
		agent := fs.String("agent", os.Getenv("AGENT_ID"), "agent id (default $AGENT_ID)")
		ttl := fs.Duration("ttl", ledger.LockTTL, "")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if cmd == "unlock" {
			if err := api.ReleaseLock(ctx, args[0], *agent); err != nil {
				return err
			}
			return printJSON(out, map[string]bool{"released": true})
		}
		l, err := api.AcquireLock(ctx, args[0], *agent, *ttl)
		if err != nil {
			return err
		}
		return printJSON(out, l)

	case "locks", "sweep":
		var ls []ledger.Lock
		var err error
		if cmd == "locks" {
			ls, err = api.Locks(ctx)
		} else {
			ls, err = api.SweepLocks(ctx)
		}
		if err != nil {
			return err
		}
		if ls == nil {
			ls = []ledger.Lock{}
		}
		return printJSON(out, ls)

	case "dispute":
		var a, b intFlag
		var d ledger.Dispute
		fs.Var(&a, "a", "fact_a")
		fs.Var(&b, "b", "fact_b")
		fs.StringVar(&d.Reason, "reason", "", "contradiction|snap_back|overreaction|no_carrier|guardrail|cross_lane")
		fs.StringVar(&d.RaisedBy, "by", os.Getenv("AGENT_ID"), "")
		fs.StringVar(&d.Detail, "detail", "", "")
		if err := fs.Parse(args); err != nil {
			return err
		}
		if a.v != nil {
			v := int64(*a.v)
			d.FactA = &v
		}
		if b.v != nil {
			v := int64(*b.v)
			d.FactB = &v
		}
		out2, err := api.RaiseDispute(ctx, d)
		if err != nil {
			return err
		}
		return printJSON(out, out2)

	case "disputes":
		status := fs.String("status", "", "")
		if err := fs.Parse(args); err != nil {
			return err
		}
		ds, err := api.Disputes(ctx, *status)
		if err != nil {
			return err
		}
		if ds == nil {
			ds = []ledger.Dispute{}
		}
		return printJSON(out, ds)

	case "resolve":
		id, rest, err := parseID(args)
		if err != nil {
			return err
		}
		res := fs.String("resolution", "", "")
		if err := fs.Parse(rest); err != nil {
			return err
		}
		d, err := api.ResolveDispute(ctx, id, *res)
		if err != nil {
			return err
		}
		return printJSON(out, d)
	}
	usage()
	return fmt.Errorf("unknown command %q", cmd)
}

func year(p *int) string {
	if p == nil {
		return "undated"
	}
	if *p < 0 {
		return fmt.Sprintf("%d BCE", -*p)
	}
	return strconv.Itoa(*p)
}

func printWhy(w io.Writer, c ledger.WhyChain) error {
	if c.Hops < 0 {
		_, err := fmt.Fprintf(w, "fact %d has no chain to canon zero (inherited from our world)\n", c.FactID)
		return err
	}
	fmt.Fprintf(w, "fact %d is %d hop(s) from 1199\n", c.FactID, c.Hops)
	for i, s := range c.Steps {
		f := s.Fact
		fmt.Fprintf(w, "%s[%d] %s · %s %s %s", strings.Repeat("  ", i), f.ID, year(f.DateFrom), f.Subject, f.Predicate, f.Object)
		if f.Carrier != "" {
			fmt.Fprintf(w, " (carrier: %s)", f.Carrier)
		}
		fmt.Fprintln(w)
		if s.Note != "" {
			fmt.Fprintf(w, "%s  because: %s\n", strings.Repeat("  ", i), s.Note)
		}
	}
	return nil
}

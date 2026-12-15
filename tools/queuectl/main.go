// Command queuectl moves articles through the file queue.
//
//	queuectl enqueue <wave> <slug> [key=value ...]
//	queuectl claim   <slug> | --next [--lane l]     (agent from --agent or $AGENT_ID)
//	queuectl advance <slug> --to drafted|checked|canon
//	queuectl reject  <slug> --reason text
//	queuectl sweep                                  return stale claims to todo
//	queuectl board                                  print the progress table for board.md
//
// QUEUE_ROOT defaults to queue/. The ledger is reached like the ledger CLI:
// LEDGER_URL if set, otherwise LEDGER_DB (default ledger/ledger.db).
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/prayush21/project-nalanda/internal/workqueue"
	"github.com/prayush21/project-nalanda/ledger"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: queuectl enqueue|claim|advance|reject|sweep|board ...")
		os.Exit(1)
	}
	var api ledger.API
	if u := os.Getenv("LEDGER_URL"); u != "" {
		api = ledger.NewClient(u)
	} else {
		path := os.Getenv("LEDGER_DB")
		if path == "" {
			path = "ledger/ledger.db"
		}
		s, err := ledger.Open(path)
		if err != nil {
			die(err)
		}
		defer s.Close()
		api = s
	}
	root := os.Getenv("QUEUE_ROOT")
	if root == "" {
		root = "queue"
	}
	if err := run(context.Background(), workqueue.New(root, api), os.Args[1], os.Args[2:]); err != nil {
		die(err)
	}
}

func die(err error) {
	fmt.Fprintln(os.Stderr, "queuectl:", err)
	os.Exit(1)
}

func run(ctx context.Context, q *workqueue.Queue, cmd string, args []string) error {
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	agent := fs.String("agent", os.Getenv("AGENT_ID"), "agent id (default $AGENT_ID)")
	switch cmd {
	case "enqueue":
		if len(args) < 2 {
			return fmt.Errorf("usage: enqueue <wave> <slug> [key=value ...]")
		}
		w, err := strconv.Atoi(args[0])
		if err != nil {
			return err
		}
		meta := map[string]string{}
		for _, kv := range args[2:] {
			k, v, ok := strings.Cut(kv, "=")
			if !ok {
				return fmt.Errorf("meta must be key=value, got %q", kv)
			}
			meta[k] = v
		}
		it, err := q.Enqueue(w, args[1], meta)
		if err != nil {
			return err
		}
		fmt.Println(it.Path)
	case "claim":
		next := fs.Bool("next", false, "claim the next article in the lowest open wave")
		lane := fs.String("lane", "", "with --next, only this lane's articles")
		var slug string
		if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
			slug, args = args[0], args[1:]
		}
		if err := fs.Parse(args); err != nil {
			return err
		}
		var it workqueue.Item
		var err error
		if *next {
			it, err = q.ClaimNext(ctx, *agent, *lane)
		} else if slug != "" {
			it, err = q.Claim(ctx, slug, *agent)
		} else {
			return fmt.Errorf("claim needs a slug or --next")
		}
		if err != nil {
			return err
		}
		fmt.Printf("claimed %s (w%d) as %s\n", it.Slug, it.Wave, *agent)
	case "advance":
		if len(args) == 0 {
			return fmt.Errorf("missing slug")
		}
		to := fs.String("to", "", "drafted|checked|canon")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		it, err := q.Advance(ctx, args[0], *agent, *to)
		if err != nil {
			return err
		}
		fmt.Printf("%s is %s\n", it.Slug, it.State)
	case "reject":
		if len(args) == 0 {
			return fmt.Errorf("missing slug")
		}
		reason := fs.String("reason", "", "why it was rejected")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if *reason == "" {
			return fmt.Errorf("--reason is required")
		}
		it, err := q.Reject(args[0], *agent, *reason)
		if err != nil {
			return err
		}
		fmt.Printf("%s is %s\n", it.Slug, it.State)
	case "sweep":
		back, err := q.Sweep(ctx)
		if err != nil {
			return err
		}
		for _, it := range back {
			fmt.Printf("returned %s (w%d) from %s\n", it.Slug, it.Wave, it.Agent)
		}
	case "board":
		st, err := q.Status()
		if err != nil {
			return err
		}
		fmt.Println("| Wave | Gate | Todo | Claimed | Drafted | Checked | Canon | Rejected | Canon share |")
		fmt.Println("|---|---|---|---|---|---|---|---|---|")
		for _, w := range st {
			gate := "closed"
			if w.Open {
				gate = "open"
			}
			c := w.Counts
			fmt.Printf("| %d | %s | %d | %d | %d | %d | %d | %d | %.0f%% |\n", w.Wave, gate,
				c[workqueue.Todo], c[workqueue.Claimed], c[workqueue.Drafted], c[workqueue.Checked], c[workqueue.Canon], c[workqueue.Rejected], w.Share*100)
		}
	default:
		return fmt.Errorf("unknown command %q", cmd)
	}
	return nil
}

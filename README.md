# Unending

A browsable encyclopedia of a world where Nalanda never stopped teaching:
about 400 real Wikipedia topics rewritten under one change (the Nalanda
Compact of 1199), with every changed fact traceable back to it.

This repo holds the shared machinery the 20 agents coordinate through: one
ledger service and a file-based work queue. No agent ever waits on another
agent's chat.

## What is here

| Path | What it is |
|---|---|
| `canon/zero.yaml` | The divergence, the seven laws (and which are enforced where), the five arcs, the waves |
| `ledger/` | The canon ledger: SQLite schema, Go library, law checks, `Why?` chains, locks, disputes, HTTP handler and client |
| `ledger/cli/` | The `ledger` command agents use |
| `cmd/ledgerd/` | The ledger HTTP server |
| `internal/workqueue/`, `tools/queuectl/` | The file-rename queue: claims, wave gates, review rules, stale-claim sweep, progress board |
| `graph/seeds.yaml` | Seed articles per wave, for the Graph Miner |
| `queue/w0` … `queue/w6` | One file per article, state in the file name |
| `articles/`, `talk/`, `evals/`, `web/` | Filled by writers, checkers, the Evaluator and the Reader Engineer |

## Quick start

```sh
make test          # go test -race ./...
make build         # bin/ledger, bin/ledgerd, bin/queuectl

export AGENT_ID=lane-tibet
bin/ledger add --subject vikramashila --predicate library_moved_to --object tingri \
  --from 1200 --kind changed --carrier "Kadam caravan" --wave 1 \
  --cause "1:Compact funds the evacuation"
bin/ledger why 2
```

The CLIs open `ledger/ledger.db` directly (SQLite in WAL mode, safe for many
processes). Set `LEDGER_URL=http://127.0.0.1:7199` to go through `ledgerd`
instead. Either way the same checks run.

`ledger` exits 2 when a law refuses a fact, 3 when a subject is locked and 4
when something is not found, so agents can branch without parsing text.

## The ledger enforces, so prompts don't have to

On every changed, new or erased fact:

| Check | Law |
|---|---|
| Must be dated, with at least one cause that exists, is not retracted, is dated and is not later than the fact | 1 |
| At least one cause must be divergent (or fact 1), so every chain ends at canon zero | 1 |
| Must not be dated before 1199 | 2 |
| Before 1500, a subject outside South, Central and East Asia (or not yet registered) needs a carrier | 3 |
| A subject flagged living is refused | 7 |

Lifecycle rules: a fact becomes canon only after all its causes are canon and
no open dispute names it. A fact cannot be retracted while a live fact cites
it, and canon zero can never be retracted. `ledger why <id>` returns the
shortest chain back to fact 1; its length is the article's ripple badge.

Laws 4, 5 and 6 need judgment and stay with the Skeptic and Continuity Cops.

## The queue

`queue/w<N>/<slug>.todo` → `.claimed.<agent>` → `.drafted` → `.checked` →
`.canon`, or `.rejected`. Every move is a rename.

- **Claim** renames first (the atomic arbiter) and then takes the 20-minute
  ledger lock on the subject; if the lock fails the rename is undone.
- **Wave gates**: wave N opens when 90% of wave N−1 is canon. Wave 0 and the
  newborn wave 6 are always open.
- **Review rules**: only the claimer can mark a draft done (which releases the
  lock), and the writer can never mark their own article checked.
- **Rejections**: the first goes back to todo, reserved for the same writer;
  the second parks it as `.rejected` with `escalate: showrunner`.
- **Sweep** (`queuectl sweep`, run by the Dispatcher) drops expired locks and
  returns their claims to todo.

## Decisions that differ from, or add to, the spec

- **Same-year causes are allowed.** The ledger counts in years, so the
  Compact (1199) has to be able to cause 1199 effects. Cycles are still
  impossible because a cause must already exist when its effect is inserted.
- **A `subjects` table** carries each subject's region, living flag and
  owning lane. Laws 3 and 7 need it, and the Graph Miner fills it.
- **Law 3 treats unregistered subjects as outside the core**, so newborn
  subjects name a carrier until they are registered.
- **Law 2 is enforced** in the ledger too (no divergent facts before 1199).
- **Disputes** gain a `cross_lane` reason (from the handoff contracts) and a
  free-text `detail` column.
- The server's `main` is in `cmd/ledgerd/`; `ledger/server.go` holds the
  HTTP handler.
- `modernc.org/sqlite` (pure Go, no cgo) needs Go 1.26; `go` fetches the
  toolchain automatically.

## The reader

```sh
make site        # fresh ledger from canon/seed.yaml, then render articles/ and talk/ into web/dist
open web/dist/index.html
```

`cmd/site` renders each article from its markdown and the ledger: sentences
ending in `{{f:id}}` become highlighted diffs, clicking one shows its `Why?`
chain back to canon zero and our world's version, the ripple badge is the
shortest chain, erased topics get a "no such article" page, and `ledger.html`
lists every fact and dispute. The starter canon (16 facts, 8 articles, a Main
Page and a Talk page) went through the same law checks the agents will face.

![Article with Why? chain](docs/screens/wiki-atisha.png)
![Main Page](docs/screens/index.png)
![Storyboard](docs/screens/story.png)

## Not built yet

The Graph Miner (Wikidata and page links into `graph/subgraph.jsonl`) and the
agent runner that drives the 20 prompts through the queue. The reader is a
static Go-rendered site rather than Next.js, so it builds with no Node toolchain.

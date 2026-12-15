-- Canon ledger: the single source of truth for the fork.
-- Articles are renderings of these facts. The Go service enforces the
-- world-bible laws on insert (see checks.go), so no prompt has to.

PRAGMA journal_mode = WAL;
PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS subjects (     -- populated by the Graph Miner
  slug        TEXT PRIMARY KEY,           -- article slug or entity, e.g. 'atisha'
  title       TEXT,
  region      TEXT,                       -- south_asia | central_asia | east_asia | southeast_asia | west_asia | europe | africa | americas | oceania
  living      INTEGER NOT NULL DEFAULT 0, -- 1 = alive in 2026 (law 7)
  lane        TEXT                        -- owning writer lane, for cross_lane disputes
);

CREATE TABLE IF NOT EXISTS facts (
  id          INTEGER PRIMARY KEY,
  subject     TEXT NOT NULL,     -- article slug or entity, e.g. 'atisha'
  predicate   TEXT NOT NULL,     -- 'taught_at', 'founded', 'died', 'renamed_to'
  object      TEXT NOT NULL,
  date_from   INTEGER,           -- year, negative for BCE
  date_to     INTEGER,
  kind        TEXT NOT NULL CHECK (kind IN ('inherited','changed','new','erased')),
  status      TEXT NOT NULL DEFAULT 'proposed' CHECK (status IN ('proposed','canon','retracted')),
  carrier     TEXT,              -- law 3: who or what carried the effect
  arc         TEXT,              -- one of the five arcs, if any
  author      TEXT NOT NULL,     -- agent id
  wave        INTEGER NOT NULL,
  created_at  TEXT DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS facts_subject ON facts(subject);
CREATE INDEX IF NOT EXISTS facts_status  ON facts(status);

CREATE TABLE IF NOT EXISTS causes (       -- the edges behind every "Why?" chain
  effect_id   INTEGER NOT NULL REFERENCES facts(id),
  cause_id    INTEGER NOT NULL REFERENCES facts(id),
  note        TEXT,              -- one line: how the cause produced the effect
  PRIMARY KEY (effect_id, cause_id)
);
CREATE INDEX IF NOT EXISTS causes_cause ON causes(cause_id);

CREATE TABLE IF NOT EXISTS locks (        -- one writer per subject at a time
  subject     TEXT PRIMARY KEY,
  agent       TEXT NOT NULL,
  expires_at  TEXT NOT NULL      -- RFC 3339, UTC
);

CREATE TABLE IF NOT EXISTS disputes (     -- raised by Continuity Cops and the Skeptic
  id          INTEGER PRIMARY KEY,
  fact_a      INTEGER REFERENCES facts(id),
  fact_b      INTEGER,
  reason      TEXT NOT NULL CHECK (reason IN ('contradiction','snap_back','overreaction','no_carrier','guardrail','cross_lane')),
  detail      TEXT,
  raised_by   TEXT NOT NULL,
  resolution  TEXT,              -- set by the Showrunner
  status      TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open','resolved')),
  created_at  TEXT DEFAULT CURRENT_TIMESTAMP
);

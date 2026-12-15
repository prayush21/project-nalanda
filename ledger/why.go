package ledger

import (
	"context"
	"fmt"
)

// WhyStep is one link of a "Why?" chain.
type WhyStep struct {
	Fact Fact   `json:"fact"`
	Note string `json:"note,omitempty"` // how the next step (this fact's cause) produced it
}

// WhyChain is the shortest causal path from a fact back to canon zero.
type WhyChain struct {
	FactID int64     `json:"fact_id"`
	Hops   int       `json:"hops"`  // causal distance from 1199; the ripple badge
	Steps  []WhyStep `json:"steps"` // steps[0] is the fact, the last is canon zero
}

// Why returns the shortest chain of live causes from id to canon zero.
// Inherited facts with no divergent cause have no chain and return Hops -1.
func (s *Store) Why(ctx context.Context, id int64) (WhyChain, error) {
	start, err := s.GetFact(ctx, id)
	if err != nil {
		return WhyChain{}, err
	}
	type edge struct {
		from int64
		note string
	}
	prev := map[int64]edge{id: {from: -1}}
	queue := []int64{id}
	found := id == CanonZeroID
	for len(queue) > 0 && !found {
		cur := queue[0]
		queue = queue[1:]
		rows, err := s.db.QueryContext(ctx, `SELECT c.cause_id, COALESCE(c.note,'') FROM causes c JOIN facts f ON f.id = c.cause_id
			WHERE c.effect_id = ? AND f.status != 'retracted' ORDER BY c.cause_id`, cur)
		if err != nil {
			return WhyChain{}, err
		}
		for rows.Next() {
			var cid int64
			var note string
			if err := rows.Scan(&cid, &note); err != nil {
				rows.Close()
				return WhyChain{}, err
			}
			if _, ok := prev[cid]; ok {
				continue
			}
			prev[cid] = edge{from: cur, note: note}
			if cid == CanonZeroID {
				found = true
				break
			}
			queue = append(queue, cid)
		}
		rows.Close()
	}
	if !found {
		return WhyChain{FactID: id, Hops: -1, Steps: []WhyStep{{Fact: start}}}, nil
	}
	// Walk back from canon zero to the start, then reverse.
	var ids []int64
	notes := map[int64]string{}
	for at := CanonZeroID; at != -1; at = prev[at].from {
		ids = append(ids, at)
		if p := prev[at]; p.from != -1 {
			notes[p.from] = p.note
		}
	}
	chain := WhyChain{FactID: id, Hops: len(ids) - 1}
	for i := len(ids) - 1; i >= 0; i-- {
		f, err := s.GetFact(ctx, ids[i])
		if err != nil {
			return WhyChain{}, fmt.Errorf("why %d: %w", id, err)
		}
		chain.Steps = append(chain.Steps, WhyStep{Fact: f, Note: notes[ids[i]]})
	}
	return chain, nil
}

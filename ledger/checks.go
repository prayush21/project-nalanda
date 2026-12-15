package ledger

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

var validRegion = map[string]bool{
	"south_asia": true, "central_asia": true, "east_asia": true, "southeast_asia": true,
	"west_asia": true, "europe": true, "africa": true, "americas": true, "oceania": true,
}

// coreRegions are where, before 1500, an effect may land without a named
// carrier (law 3: South, Central and East Asia).
var coreRegions = map[string]bool{"south_asia": true, "central_asia": true, "east_asia": true}

// CarrierCutoff is the year from which law 3 no longer demands a carrier.
const CarrierCutoff = 1500

// MaxWave is the last wave (6 = newborn articles).
const MaxWave = 6

// validate runs every insert-time check. The order matters only for which
// error an agent sees first: shape, then laws in numeric order.
func validate(ctx context.Context, q queryer, in NewFact) error {
	// Shape.
	if strings.TrimSpace(in.Subject) == "" || strings.TrimSpace(in.Predicate) == "" ||
		strings.TrimSpace(in.Object) == "" || strings.TrimSpace(in.Author) == "" {
		return rule(0, "bad_input", "subject, predicate, object and author are required")
	}
	switch in.Kind {
	case KindInherited, KindChanged, KindNew, KindErased:
	default:
		return rule(0, "bad_input", "kind must be inherited, changed, new or erased, got %q", in.Kind)
	}
	if in.Wave < 0 || in.Wave > MaxWave {
		return rule(0, "bad_input", "wave must be 0 to %d", MaxWave)
	}
	if in.DateFrom != nil && in.DateTo != nil && *in.DateTo < *in.DateFrom {
		return rule(0, "bad_input", "date_to is before date_from")
	}
	seen := map[int64]bool{}
	for _, c := range in.Causes {
		if seen[c.ID] {
			return rule(0, "bad_input", "cause %d listed twice", c.ID)
		}
		seen[c.ID] = true
	}

	divergent := in.Kind != KindInherited

	// Law 7, checked early because no other detail can rescue it.
	sub, known, err := getSubject(ctx, q, in.Subject)
	if err != nil {
		return err
	}
	if divergent && known && sub.Living {
		return rule(7, "living_person", "%q is alive in 2026; living people get no changed, new or erased facts", in.Subject)
	}

	if !divergent {
		// Inherited facts restate our world. Causes are optional context, but
		// if given they must exist.
		for _, c := range in.Causes {
			if _, err := getFact(ctx, q, c.ID); err != nil {
				return causeErr(c.ID, err)
			}
		}
		return nil
	}

	// Law 1: a dated effect with at least one earlier cause.
	if in.DateFrom == nil {
		return rule(1, "undated", "a %s fact must have date_from so its causes can be checked", in.Kind)
	}
	y := *in.DateFrom

	// Law 2 (inertia): nothing before the divergence changes.
	if y < DivergenceYear {
		return rule(2, "before_divergence", "a %s fact dated %d is before %d; history before the divergence is identical to ours", in.Kind, y, DivergenceYear)
	}

	if len(in.Causes) == 0 {
		return rule(1, "no_cause", "a %s fact needs at least one cause", in.Kind)
	}
	reachesZero := false
	for _, c := range in.Causes {
		cf, err := getFact(ctx, q, c.ID)
		if err != nil {
			return causeErr(c.ID, err)
		}
		if cf.Status == StatusRetracted {
			return rule(1, "retracted_cause", "cause %d is retracted", c.ID)
		}
		if cf.DateFrom == nil {
			return rule(1, "undated_cause", "cause %d has no date, so it cannot be shown to come first", c.ID)
		}
		// Years are the ledger's resolution, so a same-year cause is allowed;
		// ids are assigned in insert order, which rules out cycles.
		if *cf.DateFrom > y {
			return rule(1, "cause_after_effect", "cause %d is dated %d, after this fact's %d", c.ID, *cf.DateFrom, y)
		}
		// A divergent cause reaches canon zero by induction (it passed this
		// same check), and canon zero is itself divergent.
		if cf.Kind != KindInherited {
			reachesZero = true
		}
	}
	if !reachesZero {
		return rule(1, "unrooted", "no cause traces back to canon zero; at least one cause must be a changed, new or erased fact (or fact 1)")
	}

	// Law 3: before 1500, effects outside South, Central and East Asia need a
	// named carrier. A subject the graph does not know yet is treated as
	// outside the core, so newborn subjects name their carrier too.
	if y < CarrierCutoff && strings.TrimSpace(in.Carrier) == "" {
		if !known || !coreRegions[sub.Region] {
			where := "an unregistered subject"
			if known && sub.Region != "" {
				where = "region " + sub.Region
			} else if known {
				where = "a subject with no region"
			}
			return rule(3, "no_carrier", "a fact dated %d about %s needs a named carrier (a person, text, trade route or embassy)", y, where)
		}
	}
	return nil
}

func causeErr(id int64, err error) error {
	if errors.Is(err, ErrNotFound) || errors.Is(err, sql.ErrNoRows) {
		return rule(1, "missing_cause", "cause %d does not exist", id)
	}
	return err
}

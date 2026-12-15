package ledger

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"
)

// API is what agents can do with the ledger. *Store implements it directly
// and *Client implements it over HTTP, so the CLI works either way.
type API interface {
	AddFact(ctx context.Context, in NewFact) (Fact, error)
	GetFact(ctx context.Context, id int64) (Fact, error)
	QueryFacts(ctx context.Context, q Query) ([]Fact, error)
	Causes(ctx context.Context, id int64) ([]CauseRef, error)
	Canonize(ctx context.Context, id int64) (Fact, error)
	Retract(ctx context.Context, id int64) (Fact, error)
	Why(ctx context.Context, id int64) (WhyChain, error)
	UpsertSubject(ctx context.Context, sub Subject) error
	GetSubject(ctx context.Context, slug string) (Subject, error)
	AcquireLock(ctx context.Context, subject, agent string, ttl time.Duration) (Lock, error)
	ReleaseLock(ctx context.Context, subject, agent string) error
	SweepLocks(ctx context.Context) ([]Lock, error)
	Locks(ctx context.Context) ([]Lock, error)
	RaiseDispute(ctx context.Context, d Dispute) (Dispute, error)
	ResolveDispute(ctx context.Context, id int64, resolution string) (Dispute, error)
	Disputes(ctx context.Context, status string) ([]Dispute, error)
}

var _ API = (*Store)(nil)

// Handler serves the ledger as a small JSON API.
//
//	POST   /facts                 NewFact -> Fact (422 with law on a broken rule)
//	GET    /facts?subject=&status=&wave=&author=&limit=
//	GET    /facts/{id}
//	GET    /facts/{id}/causes
//	POST   /facts/{id}/canonize
//	POST   /facts/{id}/retract
//	GET    /why/{id}
//	PUT    /subjects/{slug}       Subject
//	GET    /subjects/{slug}
//	GET    /locks
//	POST   /locks                 {"subject","agent","ttl_seconds"} (409 if held)
//	DELETE /locks/{subject}?agent=
//	POST   /locks/sweep
//	GET    /disputes?status=
//	POST   /disputes              Dispute
//	POST   /disputes/{id}/resolve {"resolution"}
func Handler(s API) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /facts", func(w http.ResponseWriter, r *http.Request) {
		var in NewFact
		if !decode(w, r, &in) {
			return
		}
		f, err := s.AddFact(r.Context(), in)
		reply(w, http.StatusCreated, f, err)
	})
	mux.HandleFunc("GET /facts", func(w http.ResponseWriter, r *http.Request) {
		q := Query{Subject: r.URL.Query().Get("subject"), Status: r.URL.Query().Get("status"), Author: r.URL.Query().Get("author")}
		if v := r.URL.Query().Get("wave"); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil {
				reply(w, 0, nil, rule(0, "bad_input", "wave must be a number"))
				return
			}
			q.Wave = &n
		}
		if v := r.URL.Query().Get("limit"); v != "" {
			q.Limit, _ = strconv.Atoi(v)
		}
		fs, err := s.QueryFacts(r.Context(), q)
		if fs == nil {
			fs = []Fact{}
		}
		reply(w, http.StatusOK, fs, err)
	})
	withID := func(fn func(w http.ResponseWriter, r *http.Request, id int64)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
			if err != nil {
				reply(w, 0, nil, rule(0, "bad_input", "id must be a number"))
				return
			}
			fn(w, r, id)
		}
	}
	mux.HandleFunc("GET /facts/{id}", withID(func(w http.ResponseWriter, r *http.Request, id int64) {
		f, err := s.GetFact(r.Context(), id)
		reply(w, http.StatusOK, f, err)
	}))
	mux.HandleFunc("GET /facts/{id}/causes", withID(func(w http.ResponseWriter, r *http.Request, id int64) {
		cs, err := s.Causes(r.Context(), id)
		if cs == nil {
			cs = []CauseRef{}
		}
		reply(w, http.StatusOK, cs, err)
	}))
	mux.HandleFunc("POST /facts/{id}/canonize", withID(func(w http.ResponseWriter, r *http.Request, id int64) {
		f, err := s.Canonize(r.Context(), id)
		reply(w, http.StatusOK, f, err)
	}))
	mux.HandleFunc("POST /facts/{id}/retract", withID(func(w http.ResponseWriter, r *http.Request, id int64) {
		f, err := s.Retract(r.Context(), id)
		reply(w, http.StatusOK, f, err)
	}))
	mux.HandleFunc("GET /why/{id}", withID(func(w http.ResponseWriter, r *http.Request, id int64) {
		c, err := s.Why(r.Context(), id)
		reply(w, http.StatusOK, c, err)
	}))
	mux.HandleFunc("PUT /subjects/{slug}", func(w http.ResponseWriter, r *http.Request) {
		var sub Subject
		if !decode(w, r, &sub) {
			return
		}
		sub.Slug = r.PathValue("slug")
		reply(w, http.StatusOK, sub, s.UpsertSubject(r.Context(), sub))
	})
	mux.HandleFunc("GET /subjects/{slug}", func(w http.ResponseWriter, r *http.Request) {
		sub, err := s.GetSubject(r.Context(), r.PathValue("slug"))
		reply(w, http.StatusOK, sub, err)
	})
	mux.HandleFunc("GET /locks", func(w http.ResponseWriter, r *http.Request) {
		ls, err := s.Locks(r.Context())
		if ls == nil {
			ls = []Lock{}
		}
		reply(w, http.StatusOK, ls, err)
	})
	mux.HandleFunc("POST /locks", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Subject    string `json:"subject"`
			Agent      string `json:"agent"`
			TTLSeconds int    `json:"ttl_seconds"`
		}
		if !decode(w, r, &in) {
			return
		}
		l, err := s.AcquireLock(r.Context(), in.Subject, in.Agent, time.Duration(in.TTLSeconds)*time.Second)
		reply(w, http.StatusOK, l, err)
	})
	mux.HandleFunc("DELETE /locks/{subject}", func(w http.ResponseWriter, r *http.Request) {
		err := s.ReleaseLock(r.Context(), r.PathValue("subject"), r.URL.Query().Get("agent"))
		reply(w, http.StatusOK, map[string]bool{"released": err == nil}, err)
	})
	mux.HandleFunc("POST /locks/sweep", func(w http.ResponseWriter, r *http.Request) {
		ls, err := s.SweepLocks(r.Context())
		if ls == nil {
			ls = []Lock{}
		}
		reply(w, http.StatusOK, ls, err)
	})
	mux.HandleFunc("GET /disputes", func(w http.ResponseWriter, r *http.Request) {
		ds, err := s.Disputes(r.Context(), r.URL.Query().Get("status"))
		if ds == nil {
			ds = []Dispute{}
		}
		reply(w, http.StatusOK, ds, err)
	})
	mux.HandleFunc("POST /disputes", func(w http.ResponseWriter, r *http.Request) {
		var d Dispute
		if !decode(w, r, &d) {
			return
		}
		out, err := s.RaiseDispute(r.Context(), d)
		reply(w, http.StatusCreated, out, err)
	})
	mux.HandleFunc("POST /disputes/{id}/resolve", withID(func(w http.ResponseWriter, r *http.Request, id int64) {
		var in struct {
			Resolution string `json:"resolution"`
		}
		if !decode(w, r, &in) {
			return
		}
		d, err := s.ResolveDispute(r.Context(), id, in.Resolution)
		reply(w, http.StatusOK, d, err)
	}))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		reply(w, http.StatusOK, map[string]string{"status": "ok"}, nil)
	})
	return mux
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		reply(w, 0, nil, rule(0, "bad_input", "invalid JSON: %v", err))
		return false
	}
	return true
}

// errorBody is the JSON shape of every error response.
type errorBody struct {
	Error string `json:"error"`
	Law   int    `json:"law,omitempty"`
	Code  string `json:"code"`
	Lock  *Lock  `json:"lock,omitempty"`
}

func reply(w http.ResponseWriter, ok int, v any, err error) {
	w.Header().Set("Content-Type", "application/json")
	if err == nil {
		w.WriteHeader(ok)
		json.NewEncoder(w).Encode(v)
		return
	}
	status, body := http.StatusInternalServerError, errorBody{Error: err.Error(), Code: "internal"}
	var re *RuleError
	var le *LockedError
	switch {
	case errors.As(err, &re):
		status, body = http.StatusUnprocessableEntity, errorBody{Error: re.Msg, Law: re.Law, Code: re.Code}
		if re.Code == "bad_input" {
			status = http.StatusBadRequest
		}
	case errors.As(err, &le):
		l := le.Lock
		status, body = http.StatusConflict, errorBody{Error: err.Error(), Code: "locked", Lock: &l}
	case errors.Is(err, ErrNotFound):
		status, body = http.StatusNotFound, errorBody{Error: err.Error(), Code: "not_found"}
	}
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

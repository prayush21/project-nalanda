package ledger

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Client talks to a running ledger server.
type Client struct {
	Base string // e.g. http://127.0.0.1:7199
	HTTP *http.Client
}

var _ API = (*Client)(nil)

// NewClient returns a client for base.
func NewClient(base string) *Client {
	return &Client{Base: strings.TrimRight(base, "/"), HTTP: &http.Client{Timeout: 30 * time.Second}}
}

func (c *Client) do(ctx context.Context, method, path string, body, out any) error {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.Base+path, rd)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		var eb errorBody
		if json.Unmarshal(data, &eb) != nil {
			return fmt.Errorf("%s %s: %s", method, path, resp.Status)
		}
		switch {
		case resp.StatusCode == http.StatusConflict && eb.Lock != nil:
			return &LockedError{Lock: *eb.Lock}
		case resp.StatusCode == http.StatusNotFound:
			return fmt.Errorf("%s: %w", strings.TrimSuffix(eb.Error, ": not found"), ErrNotFound)
		case resp.StatusCode == http.StatusUnprocessableEntity || resp.StatusCode == http.StatusBadRequest:
			return &RuleError{Law: eb.Law, Code: eb.Code, Msg: eb.Error}
		}
		return fmt.Errorf("%s %s: %s", method, path, eb.Error)
	}
	if out != nil {
		return json.Unmarshal(data, out)
	}
	return nil
}

func (c *Client) AddFact(ctx context.Context, in NewFact) (f Fact, err error) {
	return f, c.do(ctx, "POST", "/facts", in, &f)
}

func (c *Client) GetFact(ctx context.Context, id int64) (f Fact, err error) {
	return f, c.do(ctx, "GET", fmt.Sprintf("/facts/%d", id), nil, &f)
}

func (c *Client) QueryFacts(ctx context.Context, q Query) (fs []Fact, err error) {
	v := url.Values{}
	if q.Subject != "" {
		v.Set("subject", q.Subject)
	}
	if q.Status != "" {
		v.Set("status", q.Status)
	}
	if q.Author != "" {
		v.Set("author", q.Author)
	}
	if q.Wave != nil {
		v.Set("wave", strconv.Itoa(*q.Wave))
	}
	if q.Limit > 0 {
		v.Set("limit", strconv.Itoa(q.Limit))
	}
	return fs, c.do(ctx, "GET", "/facts?"+v.Encode(), nil, &fs)
}

func (c *Client) Causes(ctx context.Context, id int64) (cs []CauseRef, err error) {
	return cs, c.do(ctx, "GET", fmt.Sprintf("/facts/%d/causes", id), nil, &cs)
}

func (c *Client) Canonize(ctx context.Context, id int64) (f Fact, err error) {
	return f, c.do(ctx, "POST", fmt.Sprintf("/facts/%d/canonize", id), nil, &f)
}

func (c *Client) Retract(ctx context.Context, id int64) (f Fact, err error) {
	return f, c.do(ctx, "POST", fmt.Sprintf("/facts/%d/retract", id), nil, &f)
}

func (c *Client) Why(ctx context.Context, id int64) (w WhyChain, err error) {
	return w, c.do(ctx, "GET", fmt.Sprintf("/why/%d", id), nil, &w)
}

func (c *Client) UpsertSubject(ctx context.Context, sub Subject) error {
	return c.do(ctx, "PUT", "/subjects/"+url.PathEscape(sub.Slug), sub, nil)
}

func (c *Client) GetSubject(ctx context.Context, slug string) (sub Subject, err error) {
	return sub, c.do(ctx, "GET", "/subjects/"+url.PathEscape(slug), nil, &sub)
}

func (c *Client) AcquireLock(ctx context.Context, subject, agent string, ttl time.Duration) (l Lock, err error) {
	body := map[string]any{"subject": subject, "agent": agent, "ttl_seconds": int(ttl / time.Second)}
	return l, c.do(ctx, "POST", "/locks", body, &l)
}

func (c *Client) ReleaseLock(ctx context.Context, subject, agent string) error {
	return c.do(ctx, "DELETE", "/locks/"+url.PathEscape(subject)+"?agent="+url.QueryEscape(agent), nil, nil)
}

func (c *Client) SweepLocks(ctx context.Context) (ls []Lock, err error) {
	return ls, c.do(ctx, "POST", "/locks/sweep", nil, &ls)
}

func (c *Client) Locks(ctx context.Context) (ls []Lock, err error) {
	return ls, c.do(ctx, "GET", "/locks", nil, &ls)
}

func (c *Client) RaiseDispute(ctx context.Context, d Dispute) (out Dispute, err error) {
	return out, c.do(ctx, "POST", "/disputes", d, &out)
}

func (c *Client) ResolveDispute(ctx context.Context, id int64, resolution string) (d Dispute, err error) {
	return d, c.do(ctx, "POST", fmt.Sprintf("/disputes/%d/resolve", id), map[string]string{"resolution": resolution}, &d)
}

func (c *Client) Disputes(ctx context.Context, status string) (ds []Dispute, err error) {
	return ds, c.do(ctx, "GET", "/disputes?status="+url.QueryEscape(status), nil, &ds)
}

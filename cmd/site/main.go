// Command site seeds the starter canon and builds the Unending reader.
//
//	site seed  [-db ledger/ledger.db] [-seed canon/seed.yaml]   fresh ledger from the seed file
//	site build [-db ledger/ledger.db] [-out web/dist]           render articles/, talk/ and the ledger to HTML
//
// The reader is a static site: every article is rendered from its markdown
// and the ledger, with the diff highlight, the Why? chain (shortest path to
// canon zero) and our world's version of each changed sentence embedded.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"html"
	"html/template"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/prayush21/project-nalanda/ledger"
	"gopkg.in/yaml.v3"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: site seed|build [flags]")
	}
	fs := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
	db := fs.String("db", "ledger/ledger.db", "ledger file")
	seed := fs.String("seed", "canon/seed.yaml", "seed file")
	out := fs.String("out", "web/dist", "output directory")
	fs.Parse(os.Args[2:])
	var err error
	switch os.Args[1] {
	case "seed":
		err = seedLedger(*db, *seed)
	case "build":
		err = build(*db, *out)
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}
	if err != nil {
		log.Fatal(err)
	}
}

// ---------- seed ----------

type seedFile struct {
	Subjects []ledger.Subject `yaml:"subjects"`
	Facts    []struct {
		ID        int64   `yaml:"id"`
		Subject   string  `yaml:"subject"`
		Predicate string  `yaml:"predicate"`
		Object    string  `yaml:"object"`
		Year      int     `yaml:"year"`
		Kind      string  `yaml:"kind"`
		Carrier   string  `yaml:"carrier"`
		Arc       string  `yaml:"arc"`
		Author    string  `yaml:"author"`
		Wave      int     `yaml:"wave"`
		Causes    [][]any `yaml:"causes"`
	} `yaml:"facts"`
	Disputes []struct {
		FactA      int64  `yaml:"fact_a"`
		Reason     string `yaml:"reason"`
		RaisedBy   string `yaml:"raised_by"`
		Detail     string `yaml:"detail"`
		Resolution string `yaml:"resolution"`
	} `yaml:"disputes"`
}

func seedLedger(dbPath, seedPath string) error {
	raw, err := os.ReadFile(seedPath)
	if err != nil {
		return err
	}
	var sf seedFile
	if err := yaml.Unmarshal(raw, &sf); err != nil {
		return err
	}
	for _, suffix := range []string{"", "-wal", "-shm"} {
		os.Remove(dbPath + suffix)
	}
	s, err := ledger.Open(dbPath)
	if err != nil {
		return err
	}
	defer s.Close()
	ctx := context.Background()
	for _, sub := range sf.Subjects {
		if err := s.UpsertSubject(ctx, sub); err != nil {
			return err
		}
	}
	for _, f := range sf.Facts {
		y := f.Year
		in := ledger.NewFact{Subject: f.Subject, Predicate: f.Predicate, Object: f.Object, DateFrom: &y,
			Kind: f.Kind, Carrier: f.Carrier, Arc: f.Arc, Author: f.Author, Wave: f.Wave}
		for _, c := range f.Causes {
			ref := ledger.CauseRef{ID: int64(c[0].(int))}
			if len(c) > 1 {
				ref.Note, _ = c[1].(string)
			}
			in.Causes = append(in.Causes, ref)
		}
		got, err := s.AddFact(ctx, in)
		if err != nil {
			return fmt.Errorf("fact %d: %w", f.ID, err)
		}
		if got.ID != f.ID {
			return fmt.Errorf("fact declared as %d was assigned %d; seed on a fresh ledger", f.ID, got.ID)
		}
		if _, err := s.Canonize(ctx, got.ID); err != nil {
			return fmt.Errorf("canonize %d: %w", f.ID, err)
		}
	}
	for _, d := range sf.Disputes {
		a := d.FactA
		got, err := s.RaiseDispute(ctx, ledger.Dispute{FactA: &a, Reason: d.Reason, RaisedBy: d.RaisedBy, Detail: d.Detail})
		if err != nil {
			return err
		}
		if d.Resolution != "" {
			if _, err := s.ResolveDispute(ctx, got.ID, d.Resolution); err != nil {
				return err
			}
		}
	}
	fmt.Printf("seeded %d subjects, %d facts, %d disputes into %s\n", len(sf.Subjects), len(sf.Facts), len(sf.Disputes), dbPath)
	return nil
}

// ---------- articles ----------

type article struct {
	Slug        string
	Title       string           `yaml:"title"`
	Class       string           `yaml:"class"`
	RealTitle   string           `yaml:"real_title"`
	Wave        int              `yaml:"wave"`
	Ours        map[int64]string `yaml:"ours"`
	ErasedFact  int64            `yaml:"erased_fact"`
	Date        string           `yaml:"date"`
	Featured    string           `yaml:"featured"`
	Body        string
	Markers     []int64
	Ripple      int
	HasTalk     bool
	ChangedSent int
	TotalSent   int
}

func readDoc(path string, meta any) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	s := string(raw)
	if !strings.HasPrefix(s, "---\n") {
		return s, nil
	}
	end := strings.Index(s[4:], "\n---\n")
	if end < 0 {
		return "", fmt.Errorf("%s: unterminated frontmatter", path)
	}
	if err := yaml.Unmarshal([]byte(s[4:4+end]), meta); err != nil {
		return "", fmt.Errorf("%s: %w", path, err)
	}
	return s[4+end+5:], nil
}

var (
	markerRe = regexp.MustCompile(`\{\{f:(\d+)\}\}`)
	linkRe   = regexp.MustCompile(`\[\[([a-z0-9-]+)(?:\|([^\]]+))?\]\]`)
	boldRe   = regexp.MustCompile(`\*\*(.+?)\*\*`)
	italRe   = regexp.MustCompile(`\*(.+?)\*`)
	sentRe   = regexp.MustCompile(`[^.!?]+[.!?]+["”)]?(?:\{\{f:\d+\}\})?\s*`)
)

type renderer struct {
	exists map[string]bool
}

func (r *renderer) inline(s string) string {
	s = html.EscapeString(s)
	s = linkRe.ReplaceAllStringFunc(s, func(m string) string {
		p := linkRe.FindStringSubmatch(m)
		text := p[2]
		if text == "" {
			text = p[1]
		}
		cls := ""
		if !r.exists[p[1]] {
			cls = ` class="missing" title="Not yet written"`
		}
		return fmt.Sprintf(`<a href="%s.html"%s>%s</a>`, p[1], cls, text)
	})
	s = boldRe.ReplaceAllString(s, "<b>$1</b>")
	s = italRe.ReplaceAllString(s, "<i>$1</i>")
	return s
}

// paragraph renders one paragraph, wrapping each sentence that ends in a
// fact marker as a changed sentence.
func (r *renderer) paragraph(p string, a *article) string {
	var b strings.Builder
	rest := p
	for _, sent := range sentRe.FindAllString(p, -1) {
		rest = strings.TrimPrefix(rest, sent)
		a.TotalSent++
		if m := markerRe.FindStringSubmatch(sent); m != nil {
			id, _ := strconv.ParseInt(m[1], 10, 64)
			a.Markers = append(a.Markers, id)
			a.ChangedSent++
			clean := strings.TrimSpace(markerRe.ReplaceAllString(sent, ""))
			fmt.Fprintf(&b, `<span class="chg" data-f="%d" tabindex="0" role="button">%s</span> `, id, r.inline(clean))
			continue
		}
		b.WriteString(r.inline(sent))
	}
	b.WriteString(r.inline(rest))
	return b.String()
}

func (r *renderer) body(src string, a *article) template.HTML {
	var b strings.Builder
	for _, block := range strings.Split(strings.TrimSpace(src), "\n\n") {
		block = strings.TrimSpace(block)
		switch {
		case block == "":
		case strings.HasPrefix(block, "## "):
			fmt.Fprintf(&b, "<h2>%s</h2>\n", r.inline(strings.TrimPrefix(block, "## ")))
		case strings.HasPrefix(block, "> In our world:"):
			fmt.Fprintf(&b, "<aside class=\"ours\"><b>IN OUR WORLD</b><br>%s</aside>\n", r.inline(strings.TrimSpace(strings.TrimPrefix(block, "> In our world:"))))
		case strings.HasPrefix(block, "- "):
			b.WriteString("<ul>")
			for _, li := range strings.Split(block, "\n") {
				fmt.Fprintf(&b, "<li>%s</li>", r.inline(strings.TrimPrefix(strings.TrimSpace(li), "- ")))
			}
			b.WriteString("</ul>\n")
		default:
			fmt.Fprintf(&b, "<p>%s</p>\n", r.paragraph(strings.ReplaceAll(block, "\n", " "), a))
		}
	}
	return template.HTML(b.String())
}

// ---------- why data ----------

type whyStep struct {
	ID      int64  `json:"id"`
	Year    string `json:"year"`
	Text    string `json:"text"`
	Carrier string `json:"carrier,omitempty"`
	Note    string `json:"note,omitempty"`
}

type whyEntry struct {
	ID    int64     `json:"id"`
	Text  string    `json:"text"`
	Ours  string    `json:"ours,omitempty"`
	Hops  int       `json:"hops"`
	Steps []whyStep `json:"steps"`
}

func describe(f ledger.Fact) string {
	return fmt.Sprintf("%s · %s · %s", strings.ReplaceAll(f.Subject, "-", " "), strings.ReplaceAll(f.Predicate, "_", " "), f.Object)
}

func yearOf(f ledger.Fact) string {
	if f.DateFrom == nil {
		return "undated"
	}
	return strconv.Itoa(*f.DateFrom)
}

func whyFor(ctx context.Context, s *ledger.Store, id int64, ours string) (whyEntry, error) {
	c, err := s.Why(ctx, id)
	if err != nil {
		return whyEntry{}, err
	}
	e := whyEntry{ID: id, Ours: ours, Hops: c.Hops}
	if len(c.Steps) > 0 {
		e.Text = describe(c.Steps[0].Fact)
	}
	for i, st := range c.Steps {
		if i == 0 {
			continue
		}
		e.Steps = append(e.Steps, whyStep{ID: st.Fact.ID, Year: yearOf(st.Fact), Text: describe(st.Fact), Carrier: st.Fact.Carrier, Note: c.Steps[i-1].Note})
	}
	return e, nil
}

// ---------- build ----------

type page struct {
	Title     string
	Article   *article
	Body      template.HTML
	WhyJSON   template.JS
	Erased    *whyEntry
	Talk      template.HTML
	Main      *mainPage
	Ledger    *ledgerPage
	Story     *storyPage
	Hero      template.HTML
	Slugs     template.JS
	Kind      string
	Root      string
}

type mainPage struct {
	Date      string
	Featured  *article
	FeatHTML  template.HTML
	Sections  template.HTML
	Articles  int
	Facts     int
	Disputes  int
}

type factRow struct {
	ledger.Fact
	Causes string
	Hops   int
}

type ledgerPage struct {
	Facts    []factRow
	Disputes []ledger.Dispute
}

func build(dbPath, out string) error {
	ctx := context.Background()
	s, err := ledger.Open(dbPath)
	if err != nil {
		return err
	}
	defer s.Close()
	tmpl, err := template.New("page").Funcs(template.FuncMap{
		"seq": func(n int) []int { return make([]int, n) },
		"slug": func(s string) string {
			return strings.Trim(regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(strings.ToLower(s), "-"), "-")
		},
		"ghost": func() template.HTML { return template.HTML(scenes["ghost"]) },
	}).Parse(pageTmpl)
	if err != nil {
		return err
	}
	for _, d := range []string{out, filepath.Join(out, "wiki"), filepath.Join(out, "talk")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}

	paths, _ := filepath.Glob("articles/*.md")
	r := &renderer{exists: map[string]bool{}}
	for _, p := range paths {
		r.exists[strings.TrimSuffix(filepath.Base(p), ".md")] = true
	}
	var arts []*article
	var mp *article
	for _, p := range paths {
		a := &article{Slug: strings.TrimSuffix(filepath.Base(p), ".md")}
		body, err := readDoc(p, a)
		if err != nil {
			return err
		}
		a.Body = body
		if _, err := os.Stat(filepath.Join("talk", a.Slug+".md")); err == nil {
			a.HasTalk = true
		}
		if a.Class == "main" {
			mp = a
			continue
		}
		arts = append(arts, a)
	}
	var slugs []string
	for _, a := range arts {
		slugs = append(slugs, a.Slug)
	}
	sort.Strings(slugs)
	slugJSON, _ := json.Marshal(slugs)

	write := func(path string, pg page) error {
		pg.Slugs = template.JS(slugJSON)
		var buf bytes.Buffer
		if err := tmpl.Execute(&buf, pg); err != nil {
			return err
		}
		return os.WriteFile(path, buf.Bytes(), 0o644)
	}

	// Articles.
	for _, a := range arts {
		pg := page{Title: a.Title, Article: a, Kind: "article", Root: "../"}
		pg.Body = r.body(a.Body, a)
		why := map[int64]whyEntry{}
		a.Ripple = -1
		ids := append([]int64{}, a.Markers...)
		if a.ErasedFact != 0 {
			ids = append(ids, a.ErasedFact)
		}
		for _, id := range ids {
			e, err := whyFor(ctx, s, id, a.Ours[id])
			if err != nil {
				return fmt.Errorf("%s: fact %d: %w", a.Slug, id, err)
			}
			why[id] = e
			if e.Hops >= 0 && (a.Ripple < 0 || e.Hops < a.Ripple) {
				a.Ripple = e.Hops
			}
		}
		if a.ErasedFact != 0 {
			e := why[a.ErasedFact]
			pg.Erased = &e
			pg.Kind = "erased"
		}
		wj, _ := json.Marshal(why)
		pg.WhyJSON = template.JS(wj)
		if err := write(filepath.Join(out, "wiki", a.Slug+".html"), pg); err != nil {
			return err
		}
		if a.HasTalk {
			var meta struct{}
			tb, err := readDoc(filepath.Join("talk", a.Slug+".md"), &meta)
			if err != nil {
				return err
			}
			tp := page{Title: "Talk: " + a.Title, Article: a, Kind: "talk", Root: "../", Talk: r.body(tb, &article{})}
			if err := write(filepath.Join(out, "talk", a.Slug+".html"), tp); err != nil {
				return err
			}
		}
	}

	// Ledger page.
	all, err := s.QueryFacts(ctx, ledger.Query{})
	if err != nil {
		return err
	}
	lp := &ledgerPage{}
	for _, f := range all {
		cs, _ := s.Causes(ctx, f.ID)
		var ids []string
		for _, c := range cs {
			ids = append(ids, strconv.FormatInt(c.ID, 10))
		}
		w, _ := s.Why(ctx, f.ID)
		lp.Facts = append(lp.Facts, factRow{Fact: f, Causes: strings.Join(ids, ", "), Hops: w.Hops})
	}
	lp.Disputes, _ = s.Disputes(ctx, "")
	if err := write(filepath.Join(out, "ledger.html"), page{Title: "The ledger", Ledger: lp, Kind: "ledger", Root: ""}); err != nil {
		return err
	}

	// Storyboard.
	sp, err := buildStory(ctx, s, r.exists)
	if err != nil {
		return err
	}
	if err := write(filepath.Join(out, "story.html"), page{Title: "The storyboard", Story: sp, Kind: "story", Root: ""}); err != nil {
		return err
	}

	// Main page.
	if mp != nil {
		m := &mainPage{Date: mp.Date, Articles: len(arts), Facts: len(all), Disputes: len(lp.Disputes)}
		for _, a := range arts {
			if a.Slug == mp.Featured {
				m.Featured = a
				first := strings.SplitN(strings.TrimSpace(a.Body), "\n\n", 2)[0]
				first = markerRe.ReplaceAllString(first, "")
				lr := &renderer{exists: r.exists}
				m.FeatHTML = template.HTML(strings.ReplaceAll(lr.inline(first), `href="`, `href="wiki/`))
			}
		}
		m.Sections = template.HTML(strings.ReplaceAll(string(r.body(mp.Body, &article{})), `href="`, `href="wiki/`))
		if err := write(filepath.Join(out, "index.html"), page{Title: "Unending", Main: m, Kind: "main", Root: "", Hero: template.HTML(heroArt), Story: sp}); err != nil {
			return err
		}
	}
	fmt.Printf("built %d articles, ledger page and main page into %s\n", len(arts), out)
	return nil
}

// ---------- storyboard ----------

type storyLink struct {
	ID       int64
	Headline string
	Year     string
	Note     string
}

type scene struct {
	ID        int64
	Year      string
	Era       string
	Headline  string
	Body      string
	Ours      string
	Art       template.HTML
	Carrier   string
	Hops      int
	Inherited bool
	Article   string
	Causes    []storyLink
	Effects   []storyLink
	Side      string
	NewEra    bool
}

type storyPage struct {
	Title  string
	Scenes []scene
	Eras   []string
}

func buildStory(ctx context.Context, s *ledger.Store, exists map[string]bool) (*storyPage, error) {
	var sf struct {
		Title  string `yaml:"title"`
		Scenes map[int64]struct {
			Scene     string `yaml:"scene"`
			Era       string `yaml:"era"`
			Headline  string `yaml:"headline"`
			Body      string `yaml:"body"`
			Ours      string `yaml:"ours"`
			Inherited bool   `yaml:"inherited"`
		} `yaml:"scenes"`
	}
	raw, err := os.ReadFile("canon/story.yaml")
	if err != nil {
		return nil, err
	}
	if err := yaml.Unmarshal(raw, &sf); err != nil {
		return nil, err
	}
	sp := &storyPage{Title: sf.Title}
	byID := map[int64]*scene{}
	var facts []ledger.Fact
	for id := range sf.Scenes {
		f, err := s.GetFact(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("story scene %d: %w", id, err)
		}
		facts = append(facts, f)
	}
	sort.Slice(facts, func(i, j int) bool {
		yi, yj := *facts[i].DateFrom, *facts[j].DateFrom
		if yi != yj {
			return yi < yj
		}
		return facts[i].ID < facts[j].ID
	})
	for _, f := range facts {
		d := sf.Scenes[f.ID]
		w, _ := s.Why(ctx, f.ID)
		sc := scene{ID: f.ID, Year: yearOf(f), Era: d.Era, Headline: d.Headline, Body: d.Body, Ours: d.Ours,
			Art: template.HTML(`<svg viewBox="0 0 320 200" preserveAspectRatio="xMidYMid slice" aria-hidden="true">` + scenes[d.Scene] + `</svg>`),
			Carrier: f.Carrier, Hops: w.Hops, Inherited: d.Inherited}
		if exists[f.Subject] {
			sc.Article = f.Subject
		}
		sp.Scenes = append(sp.Scenes, sc)
	}
	for i := range sp.Scenes {
		byID[sp.Scenes[i].ID] = &sp.Scenes[i]
		if i%2 == 0 {
			sp.Scenes[i].Side = "l"
		} else {
			sp.Scenes[i].Side = "r"
		}
		if i == 0 || sp.Scenes[i].Era != sp.Scenes[i-1].Era {
			sp.Scenes[i].NewEra = true
			sp.Eras = append(sp.Eras, sp.Scenes[i].Era)
		}
	}
	for i := range sp.Scenes {
		sc := &sp.Scenes[i]
		cs, err := s.Causes(ctx, sc.ID)
		if err != nil {
			return nil, err
		}
		for _, c := range cs {
			if cause, ok := byID[c.ID]; ok {
				sc.Causes = append(sc.Causes, storyLink{ID: c.ID, Headline: cause.Headline, Year: cause.Year, Note: c.Note})
				cause.Effects = append(cause.Effects, storyLink{ID: sc.ID, Headline: sc.Headline, Year: sc.Year})
			}
		}
	}
	return sp, nil
}

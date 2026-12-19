package search

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/ports"
	"islamic-guide/internal/kernel/tools"
)

type fakeSearcher struct {
	group ports.SearchGroup
	err   error
	delay time.Duration
	query string
	limit int
}

func (f *fakeSearcher) GlobalSearch(query string, limit int) (ports.SearchGroup, error) {
	if f.delay > 0 {
		time.Sleep(f.delay)
	}
	f.query, f.limit = query, limit
	if f.err != nil {
		return ports.SearchGroup{}, f.err
	}
	return f.group, nil
}

func hitGroup(kind, label string, n int) ports.SearchGroup {
	g := ports.SearchGroup{Kind: kind, Label: label, Total: n}
	for i := 0; i < n; i++ {
		g.Hits = append(g.Hits, ports.SearchHit{Kind: kind, Title: label, Snippet: strings.Repeat("x", 3), Ref: "1"})
	}
	return g
}

func TestGlobalSearchGroupsOrderingAndLimits(t *testing.T) {
	journal := &fakeSearcher{group: hitGroup("journal", "জার্নাল", 3)}
	quran := &fakeSearcher{group: hitGroup("quran", "কুরআন", 4), delay: 20 * time.Millisecond}
	duas := &fakeSearcher{group: hitGroup("duas", "দুআ", 2)}
	hadith := &fakeSearcher{group: hitGroup("hadith", "হাদিস", 1)}
	empty := &fakeSearcher{group: ports.SearchGroup{Kind: "bookmarks", Label: "বুকমার্ক"}}
	svc := NewService(events.NewBus(), journal, quran, nil, duas, hadith, empty)
	res, err := svc.Global("  রহমান  ", 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.Query != "রহমান" || res.Limit != 5 {
		t.Fatalf("header = %+v", res)
	}
	// Parallel fan-out clamps limit for every searcher.
	if quran.limit != 5 || journal.limit != 5 {
		t.Fatalf("limit not forwarded: quran=%d journal=%d", quran.limit, journal.limit)
	}
	wantOrder := []string{"quran", "hadith", "duas", "journal"}
	if len(res.Groups) != len(wantOrder) {
		t.Fatalf("groups = %+v", res.Groups)
	}
	for i, kind := range wantOrder {
		if res.Groups[i].Kind != kind {
			t.Fatalf("group %d kind=%q want %q", i, res.Groups[i].Kind, kind)
		}
	}
	// quran group had 4 hits with requested limit 5; others unchanged.
	if len(res.Groups[0].Hits) != 4 || res.Groups[0].Total != 4 {
		t.Fatalf("quran group = %+v", res.Groups[0])
	}
	if res.Total != 4+1+2+3 {
		t.Fatalf("total = %d", res.Total)
	}
	if res.Partial {
		t.Fatal("unexpected partial")
	}
	// Limit 2 truncates hits while keeping the feature total.
	res2, _ := svc.Global("test", 2)
	if res2.Limit != 2 || len(res2.Groups[0].Hits) != 2 || res2.Groups[0].Total != 4 {
		t.Fatalf("limited quran group = %+v", res2.Groups[0])
	}
	if res2.Groups[0].Kind != "quran" {
		t.Fatalf("order broke: %+v", res2.Groups)
	}
	// Limit > 20 clamps to 20.
	res3, _ := svc.Global("test", 999)
	if res3.Limit != 20 {
		t.Fatalf("limit clamp = %d", res3.Limit)
	}
	// Empty query returns no groups and does not call searchers.
	quran.query = ""
	res4, _ := svc.Global("   ", 5)
	if len(res4.Groups) != 0 || res4.Total != 0 || quran.query != "" {
		t.Fatalf("empty query = %+v quran.query=%q", res4, quran.query)
	}
}

func TestGlobalSearchPartialFailure(t *testing.T) {
	ok := &fakeSearcher{group: hitGroup("quran", "কুরআন", 1)}
	bad := &fakeSearcher{err: errors.New("boom")}
	svc := NewService(events.NewBus(), bad, ok)
	res, err := svc.Global("x", 3)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Partial || len(res.Groups) != 1 || res.Groups[0].Kind != "quran" {
		t.Fatalf("partial = %+v", res)
	}
	// All failures: no error, partial only.
	allBad := NewService(events.NewBus(), bad)
	res2, err := allBad.Global("x", 3)
	if err != nil || !res2.Partial || len(res2.Groups) != 0 || res2.Total != 0 {
		t.Fatalf("all bad = %+v err=%v", res2, err)
	}
}

func TestSearchModuleAndTool(t *testing.T) {
	m := NewModule(events.NewBus(), &fakeSearcher{group: hitGroup("quran", "কুরআন", 1)})
	if m.Name() != "search" || len(m.Migrations()) != 0 || m.Service() == nil {
		t.Fatalf("unexpected module: %+v", m)
	}
	if err := m.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := m.Stop(context.Background()); err != nil {
		t.Fatal(err)
	}
	reg := tools.NewRegistry()
	m.RegisterTools(reg)
	env := reg.Call(context.Background(), "search_global", map[string]any{"query": "করুণাময়", "limit": 3})
	if !env.OK {
		t.Fatalf("search_global failed: %+v", env)
	}
	if env := reg.Call(context.Background(), "search_global", map[string]any{}); env.OK {
		t.Fatal("missing query must fail validation")
	}
	if env := reg.Call(context.Background(), "search_global", map[string]any{"query": "x", "limit": 50}); env.OK {
		t.Fatal("limit over 20 must fail validation")
	}
}

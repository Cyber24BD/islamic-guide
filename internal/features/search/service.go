// Package search is the aggregate global search feature. It fans a query out
// to every registered kernel/ports.Searcher in parallel and returns grouped
// results in registration order.
package search

import (
	"sort"
	"strings"
	"sync"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/ports"
)

// Service fans out global searches to feature searchers.
type Service struct {
	searchers []ports.Searcher
	bus       *events.Bus
}

// NewService creates the global search service.
func NewService(bus *events.Bus, searchers ...ports.Searcher) *Service {
	clean := make([]ports.Searcher, 0, len(searchers))
	for _, s := range searchers {
		if s != nil {
			clean = append(clean, s)
		}
	}
	return &Service{searchers: clean, bus: bus}
}

// Global searches every feature in parallel. A failing feature marks the result
// Partial instead of failing the entire search.
func (s *Service) Global(query string, limit int) (Result, error) {
	q := strings.TrimSpace(query)
	if limit <= 0 {
		limit = 5
	}
	if limit > 20 {
		limit = 20
	}
	res := Result{Query: q, Limit: limit, Groups: []ports.SearchGroup{}}
	if q == "" {
		return res, nil
	}
	type slot struct {
		group ports.SearchGroup
		err   error
	}
	slots := make([]slot, len(s.searchers))
	var wg sync.WaitGroup
	for i, searcher := range s.searchers {
		wg.Add(1)
		go func(i int, searcher ports.Searcher) {
			defer wg.Done()
			group, err := searcher.GlobalSearch(q, limit)
			if err != nil {
				slots[i] = slot{err: err}
				return
			}
			slots[i] = slot{group: group}
		}(i, searcher)
	}
	wg.Wait()
	for _, sl := range slots {
		if sl.err != nil {
			res.Partial = true
			continue
		}
		g := sl.group
		if g.Kind == "" || len(g.Hits) == 0 {
			continue
		}
		if len(g.Hits) > limit {
			g.Hits = g.Hits[:limit]
		}
		if g.Total < len(g.Hits) {
			g.Total = len(g.Hits)
		}
		res.Groups = append(res.Groups, g)
		res.Total += g.Total
	}
	sort.SliceStable(res.Groups, func(i, j int) bool {
		return groupRank(res.Groups[i].Kind) < groupRank(res.Groups[j].Kind)
	})
	return res, nil
}

func groupRank(kind string) int {
	switch kind {
	case "quran":
		return 1
	case "hadith":
		return 2
	case "duas":
		return 3
	case "journal":
		return 4
	default:
		return 50
	}
}

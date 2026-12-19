package journal

import (
	"context"

	"islamic-guide/internal/kernel/tools"
)

func tagsArg(args map[string]any, key string) []string {
	raw, ok := args[key]
	if !ok || raw == nil {
		return nil
	}
	switch list := raw.(type) {
	case []string:
		return list
	case []any:
		out := make([]string, 0, len(list))
		for _, v := range list {
			if s, ok := v.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

func inputFromArgs(args map[string]any) EntryInput {
	return EntryInput{
		Title:     tools.StringArg(args, "title"),
		Body:      tools.StringArg(args, "body"),
		EntryDate: tools.StringArg(args, "entryDate"),
		Tags:      tagsArg(args, "tags"),
	}
}

func registerTools(r *tools.Registry, s *Service) {
	r.MustRegister(tools.Tool{
		Name: "journal_list", Module: "journal", Kind: tools.KindRead,
		Description: "List journal entries newest first, optionally filtered by tag and/or date range.",
		Schema: tools.Obj(map[string]any{
			"tag":      tools.PStr("Tag name filter (optional)"),
			"from":     tools.PStr("Start entry date YYYY-MM-DD (optional)"),
			"to":       tools.PStr("End entry date YYYY-MM-DD (optional)"),
			"page":     tools.PInt("Page number (1-based, default 1)", tools.Num(1), nil),
			"pageSize": tools.PInt("Page size (1-100, default 20)", tools.Num(1), tools.Num(100)),
		}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.List(Filter{
				Tag:      tools.StringArg(args, "tag"),
				From:     tools.StringArg(args, "from"),
				To:       tools.StringArg(args, "to"),
				Page:     int(tools.IntArg(args, "page", 1)),
				PageSize: int(tools.IntArg(args, "pageSize", 20)),
			})
		},
	})
	r.MustRegister(tools.Tool{
		Name: "journal_get", Module: "journal", Kind: tools.KindRead,
		Description: "Get one journal entry with its full body and tags.",
		Schema: tools.Obj(map[string]any{
			"id": tools.PInt("Entry id", tools.Num(1), nil),
		}, "id"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.Get(tools.IntArg(args, "id", 0))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "journal_search", Module: "journal", Kind: tools.KindRead,
		Description: "Search journal entries by title or body text (Bangla full-text search with LIKE fallback).",
		Schema: tools.Obj(map[string]any{
			"query":  tools.PStrRange("Search text", 1, 200),
			"limit":  tools.PInt("Result limit (1-100, default 20)", tools.Num(1), tools.Num(100)),
			"offset": tools.PInt("Result offset (default 0)", tools.Num(0), nil),
		}, "query"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.Search(tools.StringArg(args, "query"), int(tools.IntArg(args, "limit", 20)), int(tools.IntArg(args, "offset", 0)))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "journal_create", Module: "journal", Kind: tools.KindWrite,
		Description: "Create a new journal entry with an optional list of tags.",
		Schema: tools.Obj(map[string]any{
			"title":     tools.PStrRange("Entry title", 1, 200),
			"body":      tools.PStr("Entry body (optional, up to 100000 characters)"),
			"entryDate": tools.PStr("Entry date YYYY-MM-DD (optional, default today)"),
			"tags":      tools.PArray("Optional tag names (at most 12)", "string"),
		}, "title"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.Create(inputFromArgs(args))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "journal_update", Module: "journal", Kind: tools.KindWrite,
		Description: "Update an existing journal entry's title, body, date and tags.",
		Schema: tools.Obj(map[string]any{
			"id":        tools.PInt("Entry id", tools.Num(1), nil),
			"title":     tools.PStrRange("Entry title", 1, 200),
			"body":      tools.PStr("Entry body (optional, up to 100000 characters)"),
			"entryDate": tools.PStr("Entry date YYYY-MM-DD (optional, keeps existing date when omitted)"),
			"tags":      tools.PArray("Replacement tag names (at most 12)", "string"),
		}, "id", "title"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.Update(tools.IntArg(args, "id", 0), inputFromArgs(args))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "journal_delete", Module: "journal", Kind: tools.KindDelete,
		Description: "Permanently delete a journal entry by id. Always requires user approval.",
		Schema: tools.Obj(map[string]any{
			"id": tools.PInt("Entry id", tools.Num(1), nil),
		}, "id"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			id := tools.IntArg(args, "id", 0)
			if err := s.Delete(id); err != nil {
				return nil, err
			}
			return map[string]any{"deleted": id}, nil
		},
	})
}

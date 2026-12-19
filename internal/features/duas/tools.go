package duas

import (
	"context"

	"islamic-guide/internal/kernel/tools"
)

func registerTools(r *tools.Registry, s *Service) {
	r.MustRegister(tools.Tool{
		Name: "duas_search", Module: "duas", Kind: tools.KindRead,
		Description: "Search duas and adhkar by Bangla title, meaning or transliteration.",
		Schema: tools.Obj(map[string]any{
			"query":  tools.PStr("Search text in Bangla"),
			"limit":  tools.PInt("Maximum hits (1-30)", tools.Num(1), tools.Num(30)),
			"offset": tools.PInt("Result offset", tools.Num(0), nil),
		}, "query"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.Search(tools.StringArg(args, "query"), int(tools.IntArg(args, "limit", 10)), int(tools.IntArg(args, "offset", 0)))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "duas_list_categories", Module: "duas", Kind: tools.KindRead,
		Description: "List all dua categories with descriptions and counts.",
		Schema: tools.Obj(map[string]any{}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.ListCategories()
		},
	})
	r.MustRegister(tools.Tool{
		Name: "duas_get", Module: "duas", Kind: tools.KindRead,
		Description: "Get one dua by id, including Arabic text, Bangla transliteration and meaning.",
		Schema: tools.Obj(map[string]any{
			"id": tools.PInt("Dua id", tools.Num(1), nil),
		}, "id"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.GetDua(int(tools.IntArg(args, "id", 0)))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "duas_get_daily_adhkar", Module: "duas", Kind: tools.KindRead,
		Description: "Get the daily adhkar list for a date (YYYY-MM-DD) with completion state.",
		Schema: tools.Obj(map[string]any{
			"date": tools.PStr("Date in YYYY-MM-DD format"),
		}, "date"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.GetDailyAdhkar(tools.StringArg(args, "date"))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "duas_add_bookmark", Module: "duas", Kind: tools.KindWrite,
		Description: "Bookmark a dua by id.",
		Schema: tools.Obj(map[string]any{
			"duaId": tools.PInt("Dua id", tools.Num(1), nil),
		}, "duaId"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.AddBookmark(int(tools.IntArg(args, "duaId", 0)))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "duas_toggle_adhkar_item", Module: "duas", Kind: tools.KindWrite,
		Description: "Toggle completion of one daily adhkar item for a date.",
		Schema: tools.Obj(map[string]any{
			"date":  tools.PStr("Date in YYYY-MM-DD format"),
			"duaId": tools.PInt("Dua id", tools.Num(1), nil),
		}, "date", "duaId"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			done, err := s.ToggleAdhkarItem(tools.StringArg(args, "date"), int(tools.IntArg(args, "duaId", 0)))
			if err != nil {
				return nil, err
			}
			return map[string]any{"completed": done}, nil
		},
	})
	r.MustRegister(tools.Tool{
		Name: "duas_delete_bookmark", Module: "duas", Kind: tools.KindDelete,
		Description: "Delete a dua bookmark by id. Always requires user approval.",
		Schema: tools.Obj(map[string]any{
			"id": tools.PInt("Bookmark id", tools.Num(1), nil),
		}, "id"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			id := tools.IntArg(args, "id", 0)
			if err := s.DeleteBookmark(id); err != nil {
				return nil, err
			}
			return map[string]any{"deleted": id}, nil
		},
	})
}

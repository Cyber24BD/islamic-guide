package hadith

import (
	"context"

	"islamic-guide/internal/kernel/tools"
)

func registerTools(r *tools.Registry, s *Service) {
	r.MustRegister(tools.Tool{
		Name: "hadith_search", Module: "hadith", Kind: tools.KindRead,
		Description: "Search hadith collections by Bangla meaning. Returns narration references and snippets.",
		Schema: tools.Obj(map[string]any{
			"query":        tools.PStr("Search text in Bangla (at least 2 characters)"),
			"collectionId": tools.PStr("Optional collection id: bukhari, muslim, abudawud, tirmidhi, nasai, ibnmajah, malik or nawawi"),
			"limit":        tools.PInt("Maximum hits (1-30)", tools.Num(1), tools.Num(30)),
			"offset":       tools.PInt("Result offset", tools.Num(0), nil),
		}, "query"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.Search(tools.StringArg(args, "query"), tools.StringArg(args, "collectionId"),
				int(tools.IntArg(args, "limit", 10)), int(tools.IntArg(args, "offset", 0)))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "hadith_get", Module: "hadith", Kind: tools.KindRead,
		Description: "Get one hadith by collection id and hadith number (e.g. collectionId 'bukhari', hadithNumber '1').",
		Schema: tools.Obj(map[string]any{
			"collectionId": tools.PStr("Collection id: bukhari, muslim, abudawud, tirmidhi, nasai, ibnmajah, malik or nawawi"),
			"hadithNumber": tools.PStr("Hadith number inside the collection, e.g. '1' or '402.2'"),
		}, "collectionId", "hadithNumber"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.GetHadith(tools.StringArg(args, "collectionId"), tools.StringArg(args, "hadithNumber"))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "hadith_list_collections", Module: "hadith", Kind: tools.KindRead,
		Description: "List installed hadith collections with their counts.",
		Schema:      tools.Obj(map[string]any{}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.ListCollections()
		},
	})
	r.MustRegister(tools.Tool{
		Name: "hadith_list_books", Module: "hadith", Kind: tools.KindRead,
		Description: "List the books/chapters of a hadith collection.",
		Schema: tools.Obj(map[string]any{
			"collectionId": tools.PStr("Collection id: bukhari, muslim, abudawud, tirmidhi, nasai, ibnmajah, malik or nawawi"),
		}, "collectionId"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.ListBooks(tools.StringArg(args, "collectionId"))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "hadith_list_bookmarks", Module: "hadith", Kind: tools.KindRead,
		Description: "List the user's saved hadith bookmarks.",
		Schema:      tools.Obj(map[string]any{}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.ListBookmarks()
		},
	})
	r.MustRegister(tools.Tool{
		Name: "hadith_add_bookmark", Module: "hadith", Kind: tools.KindWrite,
		Description: "Bookmark a hadith with an optional note.",
		Schema: tools.Obj(map[string]any{
			"collectionId": tools.PStr("Collection id"),
			"hadithNumber": tools.PStr("Hadith number"),
			"note":         tools.PStrRange("Optional short note", 0, 500),
		}, "collectionId", "hadithNumber"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.AddBookmark(tools.StringArg(args, "collectionId"), tools.StringArg(args, "hadithNumber"), tools.StringArg(args, "note"))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "hadith_delete_bookmark", Module: "hadith", Kind: tools.KindDelete,
		Description: "Delete a hadith bookmark by its id. Always requires user approval.",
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

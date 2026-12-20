package quran

import (
	"context"
	"errors"

	"islamic-guide/internal/kernel/tools"
)

func registerTools(r *tools.Registry, s *Service) {
	r.MustRegister(tools.Tool{
		Name: "quran_search", Module: "quran", Kind: tools.KindRead,
		Description: "Search the Quran by Arabic text or Bangla translation meaning. Returns matching verses with surah/ayah references.",
		Schema: tools.Obj(map[string]any{
			"query":         tools.PStr("Search text in Arabic or Bangla (at least 2 characters)"),
			"translationId": tools.PStr("Optional translation id; defaults to the installed default"),
			"limit":         tools.PInt("Maximum hits to return (1-30)", tools.Num(1), tools.Num(30)),
			"offset":        tools.PInt("Result offset for pagination", tools.Num(0), nil),
		}, "query"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			limit := int(tools.IntArg(args, "limit", 10))
			offset := int(tools.IntArg(args, "offset", 0))
			return s.SearchCtx(ctx, tools.StringArg(args, "query"), tools.StringArg(args, "translationId"), limit, offset)
		},
	})
	r.MustRegister(tools.Tool{
		Name: "quran_get_ayah", Module: "quran", Kind: tools.KindRead,
		Description: "Get one Quran verse with its Arabic text and Bangla translation by surah and ayah number.",
		Schema: tools.Obj(map[string]any{
			"surah":         tools.PInt("Surah number (1-114)", tools.Num(1), tools.Num(114)),
			"ayah":          tools.PInt("Ayah number within the surah", tools.Num(1), tools.Num(286)),
			"translationId": tools.PStr("Optional translation id"),
		}, "surah", "ayah"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			surah := int(tools.IntArg(args, "surah", 0))
			ayah := int(tools.IntArg(args, "ayah", 0))
			a, err := s.GetAyah(surah, ayah, tools.StringArg(args, "translationId"))
			if err != nil {
				return nil, err
			}
			var name string
			_ = s.st.DB().QueryRow(`SELECT name_bn FROM surahs WHERE id=?`, surah).Scan(&name)
			return map[string]any{"surahId": a.SurahID, "surahNameBn": name, "ayah": a.Ayah, "textAr": a.TextAr, "textBn": a.TextBn, "reference": refString(name, a.SurahID, a.Ayah)}, nil
		},
	})
	r.MustRegister(tools.Tool{
		Name: "quran_get_surah", Module: "quran", Kind: tools.KindRead,
		Description: "Get one complete surah with all ayahs (Arabic + Bangla translation) and chapter metadata.",
		Schema: tools.Obj(map[string]any{
			"surah":         tools.PInt("Surah number (1-114)", tools.Num(1), tools.Num(114)),
			"translationId": tools.PStr("Optional translation id"),
		}, "surah"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			d, err := s.GetSurah(int(tools.IntArg(args, "surah", 0)), tools.StringArg(args, "translationId"))
			if err != nil {
				return nil, err
			}
			return d, nil
		},
	})
	r.MustRegister(tools.Tool{
		Name: "quran_get_surah_info", Module: "quran", Kind: tools.KindRead,
		Description: "Get advanced Bangla introduction for a surah: revelation context, reason/occasion, audience, central theme, topics, key stories, important ayah ranges and lessons.",
		Schema: tools.Obj(map[string]any{
			"surah": tools.PInt("Surah number (1-114)", tools.Num(1), tools.Num(114)),
		}, "surah"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.GetSurahInfo(int(tools.IntArg(args, "surah", 0)))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "quran_list_translations", Module: "quran", Kind: tools.KindRead,
		Description: "List installed Quran translations available in the app.",
		Schema:      tools.Obj(map[string]any{}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.ListTranslations()
		},
	})
	r.MustRegister(tools.Tool{
		Name: "quran_list_bookmarks", Module: "quran", Kind: tools.KindRead,
		Description: "List the user's saved Quran bookmarks.",
		Schema:      tools.Obj(map[string]any{}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.ListBookmarks()
		},
	})
	r.MustRegister(tools.Tool{
		Name: "quran_get_last_read", Module: "quran", Kind: tools.KindRead,
		Description: "Get the verse the user last read in the Quran.",
		Schema:      tools.Obj(map[string]any{}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.GetLastRead()
		},
	})
	r.MustRegister(tools.Tool{
		Name: "quran_add_bookmark", Module: "quran", Kind: tools.KindWrite,
		Description: "Bookmark a Quran verse (surah and ayah) with an optional note.",
		Schema: tools.Obj(map[string]any{
			"surah": tools.PInt("Surah number (1-114)", tools.Num(1), tools.Num(114)),
			"ayah":  tools.PInt("Ayah number", tools.Num(1), tools.Num(286)),
			"note":  tools.PStrRange("Optional short note", 0, 500),
		}, "surah", "ayah"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.AddBookmark(int(tools.IntArg(args, "surah", 0)), int(tools.IntArg(args, "ayah", 0)), tools.StringArg(args, "note"))
		},
		Undo: func(ctx context.Context, beforeJSON string) error {
			_ = beforeJSON
			return errors.New("quran bookmark undo is handled by the audit layer")
		},
	})
	r.MustRegister(tools.Tool{
		Name: "quran_set_last_read", Module: "quran", Kind: tools.KindWrite,
		Description: "Record the Quran verse the user is currently reading (updates the continue-reading card).",
		Schema: tools.Obj(map[string]any{
			"surah": tools.PInt("Surah number (1-114)", tools.Num(1), tools.Num(114)),
			"ayah":  tools.PInt("Ayah number", tools.Num(1), tools.Num(286)),
		}, "surah", "ayah"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.SetLastRead(int(tools.IntArg(args, "surah", 0)), int(tools.IntArg(args, "ayah", 0)))
		},
	})
	r.MustRegister(tools.Tool{
		Name: "quran_delete_bookmark", Module: "quran", Kind: tools.KindDelete,
		Description: "Delete a Quran bookmark by its id. Always requires user approval.",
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

func refString(name string, surah, ayah int) string {
	if name == "" {
		return "কুরআন " + itoa(surah) + ":" + itoa(ayah)
	}
	return name + " আয়াত " + itoa(surah) + ":" + itoa(ayah)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

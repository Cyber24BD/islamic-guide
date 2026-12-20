package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"islamic-guide/internal/ai/guard"
	"islamic-guide/internal/features/calendar"
	"islamic-guide/internal/features/journal"
	"islamic-guide/internal/kernel/store"
)

// registerAIGuardSpecs attaches audit descriptions and undo handlers to every
// mutating tool that supports reversal. Specs are registered in one place so
// the AI loop, MCP server and audit UI share identical semantics.
func (rt *Runtime) registerAIGuardSpecs(grd *guard.Executor) {
	rt.registerJournalSpecs(grd)
	rt.registerCalendarSpecs(grd)
	rt.registerQuranSpecs(grd)
	rt.registerHadithSpecs(grd)
	rt.registerDuasSpecs(grd)
	rt.registerTasbihSpecs(grd)
	rt.registerWorshipSpecs(grd)
	rt.registerDailySpecs(grd)
	rt.registerPrayerSpecs(grd)
	rt.registerBackupSpecs(grd)
}

func guardBeforeMap(row *store.AuditRow) map[string]any {
	if row == nil || row.BeforeJSON == nil {
		return map[string]any{}
	}
	return guard.DecodeMap(*row.BeforeJSON)
}

func guardDecodeBefore[T any](row *store.AuditRow) (T, error) {
	var out T
	if row == nil || row.BeforeJSON == nil {
		return out, errors.New("missing before snapshot")
	}
	if err := json.Unmarshal([]byte(*row.BeforeJSON), &out); err != nil {
		return out, err
	}
	return out, nil
}

func guardStrings(v []any) []string {
	out := make([]string, 0, len(v))
	for _, item := range v {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func idLabel(id int64) string { return "#" + strconv.FormatInt(id, 10) }

func tagNames(tags []journal.Tag) []string {
	out := make([]string, 0, len(tags))
	for _, t := range tags {
		out = append(out, t.Name)
	}
	return out
}

func journalInputFromEntry(e journal.Entry) journal.EntryInput {
	return journal.EntryInput{Title: e.Title, Body: e.Body, EntryDate: e.EntryDate, Tags: tagNames(e.Tags)}
}

func (rt *Runtime) registerJournalSpecs(grd *guard.Executor) {
	grd.Register("journal_create", guard.Spec{
		Title: "জার্নাল এন্ট্রি তৈরি",
		Summary: func(args map[string]any) string {
			return "নতুন জার্নাল এন্ট্রি তৈরি হবে: " + guard.StringArg(args, "title")
		},
		Undo: func(ctx context.Context, row *store.AuditRow) error {
			if row.EntityID <= 0 {
				return errors.New("journal entry id is missing")
			}
			return rt.Journal.Delete(row.EntityID)
		},
	})
	grd.Register("journal_update", guard.Spec{
		Title: "জার্নাল এন্ট্রি সম্পাদনা",
		Summary: func(args map[string]any) string {
			return "জার্নাল এন্ট্রি " + idLabel(guard.ArgsID(args, "id")) + " সম্পাদনা হবে: " + guard.StringArg(args, "title")
		},
		Before: func(ctx context.Context, args map[string]any) (any, error) {
			e, err := rt.Journal.Get(guard.ArgsID(args, "id"))
			if err != nil {
				return nil, err
			}
			return journalInputFromEntry(e), nil
		},
		Undo: func(ctx context.Context, row *store.AuditRow) error {
			in, err := guardDecodeBefore[journal.EntryInput](row)
			if err != nil {
				return err
			}
			_, err = rt.Journal.Update(row.EntityID, in)
			return err
		},
	})
	grd.Register("journal_delete", guard.Spec{
		Title: "জার্নাল এন্ট্রি মুছে ফেলা",
		Summary: func(args map[string]any) string {
			return "জার্নাল এন্ট্রি " + idLabel(guard.ArgsID(args, "id")) + " স্থায়ীভাবে মুছে ফেলা হবে"
		},
		Before: func(ctx context.Context, args map[string]any) (any, error) {
			e, err := rt.Journal.Get(guard.ArgsID(args, "id"))
			if err != nil {
				return nil, err
			}
			return journalInputFromEntry(e), nil
		},
		Undo: func(ctx context.Context, row *store.AuditRow) error {
			in, err := guardDecodeBefore[journal.EntryInput](row)
			if err != nil {
				return err
			}
			_, err = rt.Journal.Create(in)
			return err
		},
	})
}

func eventInputFromEvent(e calendar.Event) calendar.EventInput {
	return calendar.EventInput{
		Title: e.Title, Description: e.Description, StartDate: e.StartDate, StartTime: e.StartTime,
		EndDate: e.EndDate, AllDay: e.AllDay, Basis: e.Basis, HijriYear: e.HijriYear,
		HijriMonth: e.HijriMonth, HijriDay: e.HijriDay, ReminderMinutes: e.ReminderMinutes,
		Color: e.Color, Tag: e.Tag,
	}
}

func (rt *Runtime) registerCalendarSpecs(grd *guard.Executor) {
	grd.Register("calendar_create_event", guard.Spec{
		Title: "ক্যালেন্ডার ইভেন্ট তৈরি",
		Summary: func(args map[string]any) string {
			return "নতুন ক্যালেন্ডার ইভেন্ট: " + guard.StringArg(args, "title")
		},
		Undo: func(ctx context.Context, row *store.AuditRow) error {
			if row.EntityID <= 0 {
				return errors.New("calendar event id is missing")
			}
			return rt.Calendar.DeleteEvent(row.EntityID)
		},
	})
	grd.Register("calendar_update_event", guard.Spec{
		Title: "ক্যালেন্ডার ইভেন্ট সম্পাদনা",
		Summary: func(args map[string]any) string {
			return "ক্যালেন্ডার ইভেন্ট " + idLabel(guard.ArgsID(args, "id")) + " সম্পাদনা হবে"
		},
		Before: func(ctx context.Context, args map[string]any) (any, error) {
			e, err := rt.Calendar.GetEvent(guard.ArgsID(args, "id"))
			if err != nil {
				return nil, err
			}
			return eventInputFromEvent(e), nil
		},
		Undo: func(ctx context.Context, row *store.AuditRow) error {
			in, err := guardDecodeBefore[calendar.EventInput](row)
			if err != nil {
				return err
			}
			_, err = rt.Calendar.UpdateEvent(row.EntityID, in)
			return err
		},
	})
	grd.Register("calendar_delete_event", guard.Spec{
		Title: "ক্যালেন্ডার ইভেন্ট মুছে ফেলা",
		Summary: func(args map[string]any) string {
			return "ক্যালেন্ডার ইভেন্ট " + idLabel(guard.ArgsID(args, "id")) + " স্থায়ীভাবে মুছে ফেলা হবে"
		},
		Before: func(ctx context.Context, args map[string]any) (any, error) {
			e, err := rt.Calendar.GetEvent(guard.ArgsID(args, "id"))
			if err != nil {
				return nil, err
			}
			return eventInputFromEvent(e), nil
		},
		Undo: func(ctx context.Context, row *store.AuditRow) error {
			in, err := guardDecodeBefore[calendar.EventInput](row)
			if err != nil {
				return err
			}
			_, err = rt.Calendar.CreateEvent(in)
			return err
		},
	})
}

func (rt *Runtime) registerQuranSpecs(grd *guard.Executor) {
	grd.Register("quran_add_bookmark", guard.Spec{
		Title: "কুরআন আয়াত বুকমার্ক",
		Summary: func(args map[string]any) string {
			return fmt.Sprintf("সূরা %d, আয়াত %d বুকমার্ক করা হবে", guard.ArgsID(args, "surah"), guard.ArgsID(args, "ayah"))
		},
		Before: func(ctx context.Context, args map[string]any) (any, error) {
			surah, ayah := guard.ArgsID(args, "surah"), guard.ArgsID(args, "ayah")
			list, err := rt.Quran.ListBookmarks()
			if err != nil {
				return nil, err
			}
			for _, b := range list {
				if int64(b.SurahID) == surah && int64(b.Ayah) == ayah {
					return map[string]any{"exists": true, "surah": surah, "ayah": ayah, "note": b.Note}, nil
				}
			}
			return map[string]any{"exists": false, "surah": surah, "ayah": ayah, "note": ""}, nil
		},
		Undo: func(ctx context.Context, row *store.AuditRow) error {
			m := guardBeforeMap(row)
			if guard.DecodeBool(m, "exists") {
				_, err := rt.Quran.AddBookmark(int(guard.DecodeInt(m, "surah")), int(guard.DecodeInt(m, "ayah")), guard.DecodeString(m, "note"))
				return err
			}
			if row.EntityID > 0 {
				return rt.Quran.DeleteBookmark(row.EntityID)
			}
			return nil
		},
	})
	grd.Register("quran_delete_bookmark", guard.Spec{
		Title: "কুরআন বুকমার্ক মুছে ফেলা",
		Summary: func(args map[string]any) string {
			return "কুরআন বুকমার্ক " + idLabel(guard.ArgsID(args, "id")) + " মুছে ফেলা হবে"
		},
		Before: func(ctx context.Context, args map[string]any) (any, error) {
			list, err := rt.Quran.ListBookmarks()
			if err != nil {
				return nil, err
			}
			id := guard.ArgsID(args, "id")
			for _, b := range list {
				if b.ID == id {
					return map[string]any{"surah": b.SurahID, "ayah": b.Ayah, "note": b.Note}, nil
				}
			}
			return nil, errors.New("quran bookmark not found")
		},
		Undo: func(ctx context.Context, row *store.AuditRow) error {
			m := guardBeforeMap(row)
			_, err := rt.Quran.AddBookmark(int(guard.DecodeInt(m, "surah")), int(guard.DecodeInt(m, "ayah")), guard.DecodeString(m, "note"))
			return err
		},
	})
	grd.Register("quran_set_last_read", guard.Spec{
		Title: "কুরআন পঠনস্থল সংরক্ষণ",
		Summary: func(args map[string]any) string {
			return fmt.Sprintf("সর্বশেষ পঠিত আয়াত সূরা %d:%d হিসেবে সংরক্ষণ হবে", guard.ArgsID(args, "surah"), guard.ArgsID(args, "ayah"))
		},
		Before: func(ctx context.Context, args map[string]any) (any, error) {
			lr, err := rt.Quran.GetLastRead()
			if err != nil {
				return nil, err
			}
			return map[string]any{"exists": lr.Exists, "surah": lr.SurahID, "ayah": lr.Ayah}, nil
		},
		Undo: func(ctx context.Context, row *store.AuditRow) error {
			m := guardBeforeMap(row)
			if guard.DecodeBool(m, "exists") {
				_, err := rt.Quran.SetLastRead(int(guard.DecodeInt(m, "surah")), int(guard.DecodeInt(m, "ayah")))
				return err
			}
			_, err := rt.Store.DB().Exec(`DELETE FROM quran_last_read WHERE id=1`)
			return err
		},
	})
}

func (rt *Runtime) registerHadithSpecs(grd *guard.Executor) {
	grd.Register("hadith_add_bookmark", guard.Spec{
		Title: "হাদিস বুকমার্ক",
		Summary: func(args map[string]any) string {
			return "হাদিস বুকমার্ক করা হবে: " + guard.StringArg(args, "collectionId") + " " + guard.StringArg(args, "hadithNumber")
		},
		Before: func(ctx context.Context, args map[string]any) (any, error) {
			col, num := guard.StringArg(args, "collectionId"), guard.StringArg(args, "hadithNumber")
			list, err := rt.Hadith.ListBookmarks()
			if err != nil {
				return nil, err
			}
			for _, b := range list {
				if b.CollectionID == col && b.HadithNumber == num {
					return map[string]any{"exists": true, "collectionId": col, "hadithNumber": num, "note": b.Note}, nil
				}
			}
			return map[string]any{"exists": false, "collectionId": col, "hadithNumber": num, "note": ""}, nil
		},
		Undo: func(ctx context.Context, row *store.AuditRow) error {
			m := guardBeforeMap(row)
			if guard.DecodeBool(m, "exists") {
				_, err := rt.Hadith.AddBookmark(guard.DecodeString(m, "collectionId"), guard.DecodeString(m, "hadithNumber"), guard.DecodeString(m, "note"))
				return err
			}
			if row.EntityID > 0 {
				return rt.Hadith.DeleteBookmark(row.EntityID)
			}
			return nil
		},
	})
	grd.Register("hadith_delete_bookmark", guard.Spec{
		Title: "হাদিস বুকমার্ক মুছে ফেলা",
		Summary: func(args map[string]any) string {
			return "হাদিস বুকমার্ক " + idLabel(guard.ArgsID(args, "id")) + " মুছে ফেলা হবে"
		},
		Before: func(ctx context.Context, args map[string]any) (any, error) {
			list, err := rt.Hadith.ListBookmarks()
			if err != nil {
				return nil, err
			}
			id := guard.ArgsID(args, "id")
			for _, b := range list {
				if b.ID == id {
					return map[string]any{"collectionId": b.CollectionID, "hadithNumber": b.HadithNumber, "note": b.Note}, nil
				}
			}
			return nil, errors.New("hadith bookmark not found")
		},
		Undo: func(ctx context.Context, row *store.AuditRow) error {
			m := guardBeforeMap(row)
			_, err := rt.Hadith.AddBookmark(guard.DecodeString(m, "collectionId"), guard.DecodeString(m, "hadithNumber"), guard.DecodeString(m, "note"))
			return err
		},
	})
}

func (rt *Runtime) registerDuasSpecs(grd *guard.Executor) {
	grd.Register("duas_add_bookmark", guard.Spec{
		Title: "দুআ বুকমার্ক",
		Summary: func(args map[string]any) string {
			return "দুআ " + idLabel(guard.ArgsID(args, "duaId")) + " বুকমার্ক করা হবে"
		},
		Before: func(ctx context.Context, args map[string]any) (any, error) {
			duaID := guard.ArgsID(args, "duaId")
			list, err := rt.Duas.ListBookmarks()
			if err != nil {
				return nil, err
			}
			for _, b := range list {
				if int64(b.DuaID) == duaID {
					return map[string]any{"exists": true, "duaId": duaID}, nil
				}
			}
			return map[string]any{"exists": false, "duaId": duaID}, nil
		},
		Undo: func(ctx context.Context, row *store.AuditRow) error {
			m := guardBeforeMap(row)
			if guard.DecodeBool(m, "exists") {
				return nil
			}
			if row.EntityID > 0 {
				return rt.Duas.DeleteBookmark(row.EntityID)
			}
			return nil
		},
	})
	grd.Register("duas_delete_bookmark", guard.Spec{
		Title: "দুআ বুকমার্ক মুছে ফেলা",
		Summary: func(args map[string]any) string {
			return "দুআ বুকমার্ক " + idLabel(guard.ArgsID(args, "id")) + " মুছে ফেলা হবে"
		},
		Before: func(ctx context.Context, args map[string]any) (any, error) {
			list, err := rt.Duas.ListBookmarks()
			if err != nil {
				return nil, err
			}
			id := guard.ArgsID(args, "id")
			for _, b := range list {
				if b.ID == id {
					return map[string]any{"duaId": b.DuaID}, nil
				}
			}
			return nil, errors.New("dua bookmark not found")
		},
		Undo: func(ctx context.Context, row *store.AuditRow) error {
			m := guardBeforeMap(row)
			_, err := rt.Duas.AddBookmark(int(guard.DecodeInt(m, "duaId")))
			return err
		},
	})
	grd.Register("duas_toggle_adhkar_item", guard.Spec{
		Title: "আজকার আযকার হালনাগাদ",
		Summary: func(args map[string]any) string {
			return "আযকার আইটেম " + idLabel(guard.ArgsID(args, "duaId")) + " সম্পন্ন/অসম্পন্ন চিহ্নিত হবে"
		},
		Undo: func(ctx context.Context, row *store.AuditRow) error {
			args := guard.DecodeMap(row.ArgsJSON)
			duaID := guard.ArgsID(args, "duaId")
			if duaID <= 0 {
				return errors.New("dua id is missing")
			}
			_, err := rt.Duas.ToggleAdhkarItem(strings.TrimSpace(guard.DecodeString(args, "date")), int(duaID))
			return err
		},
	})
}

package duas

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"islamic-guide/internal/kernel/store"
)

const (
	// CustomCategoryID is the synthetic category holding user-authored duas.
	CustomCategoryID = 1000
	customDuaBaseID  = 2000000
	customCatTitle   = "আমার দুআ"
	customCatDesc    = "নিজের যোগ করা দুআ, বাংলা উচ্চারণ ও অর্থ"
)

// CustomDuaInput is the editable payload for a user-authored dua.
type CustomDuaInput struct {
	TitleBn           string `json:"titleBn"`
	TextAr            string `json:"textAr"`
	TransliterationBn string `json:"transliterationBn"`
	MeaningBn         string `json:"meaningBn"`
	ReferenceBn       string `json:"referenceBn"`
	RepeatCount       int    `json:"repeatCount"`
}

const customSelect = `SELECT c.id, 1000, '` + customCatTitle + `', c.title_bn, c.text_ar, c.transliteration_bn,
	c.meaning_bn, c.reference_bn, c.repeat_count, 0, '', 0,
	EXISTS(SELECT 1 FROM dua_bookmarks b WHERE b.dua_id = c.id)
	FROM custom_duas c `

func (s *Service) customCategory() Category {
	c := Category{
		ID: CustomCategoryID, Slug: "custom", TitleBn: customCatTitle,
		DescriptionBn: customCatDesc, SortOrder: 1000, Icon: "custom",
	}
	_ = s.st.DB().QueryRow(`SELECT COUNT(*) FROM custom_duas`).Scan(&c.DuaCount)
	return c
}

func (s *Service) listCustomDuas() ([]Dua, error) {
	rows, err := s.st.DB().Query(customSelect + `ORDER BY c.updated_at DESC, c.id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Dua{}
	for rows.Next() {
		d, err := scanDua(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *Service) getCustomDua(id int) (Dua, error) {
	d, err := scanDua(s.st.DB().QueryRow(customSelect+`WHERE c.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return d, ErrNotFound
	}
	return d, err
}

func cleanCustomInput(in CustomDuaInput) (CustomDuaInput, error) {
	in.TitleBn = strings.TrimSpace(in.TitleBn)
	in.TextAr = strings.TrimSpace(in.TextAr)
	in.TransliterationBn = strings.TrimSpace(in.TransliterationBn)
	in.MeaningBn = strings.TrimSpace(in.MeaningBn)
	in.ReferenceBn = strings.TrimSpace(in.ReferenceBn)
	if in.TitleBn == "" {
		return in, errors.New("duas: title is required")
	}
	if in.TextAr == "" && in.TransliterationBn == "" && in.MeaningBn == "" {
		return in, errors.New("duas: add Arabic text, Bangla transliteration or Bangla meaning")
	}
	if in.RepeatCount <= 0 {
		in.RepeatCount = 1
	}
	if in.RepeatCount > 1000 {
		in.RepeatCount = 1000
	}
	return in, nil
}

// CreateCustomDua stores a user-authored dua in the custom category.
func (s *Service) CreateCustomDua(in CustomDuaInput) (Dua, error) {
	in, err := cleanCustomInput(in)
	if err != nil {
		return Dua{}, err
	}
	var next int
	if err := s.st.DB().QueryRow(`SELECT COALESCE(MAX(id), ?) + 1 FROM custom_duas`, customDuaBaseID).Scan(&next); err != nil {
		return Dua{}, err
	}
	now := nowUTC()
	if _, err := s.st.DB().Exec(`INSERT INTO custom_duas(id, title_bn, text_ar, transliteration_bn, meaning_bn, reference_bn, repeat_count, created_at, updated_at)
		VALUES(?,?,?,?,?,?,?,?,?)`, next, in.TitleBn, in.TextAr, in.TransliterationBn, in.MeaningBn, in.ReferenceBn, in.RepeatCount, now, now); err != nil {
		return Dua{}, err
	}
	if s.bus != nil {
		s.bus.Changed("duas", "custom_created", int64(next))
	}
	return s.getCustomDua(next)
}

// UpdateCustomDua edits an existing custom dua.
func (s *Service) UpdateCustomDua(id int, in CustomDuaInput) (Dua, error) {
	if id < customDuaBaseID {
		return Dua{}, ErrNotFound
	}
	in, err := cleanCustomInput(in)
	if err != nil {
		return Dua{}, err
	}
	res, err := s.st.DB().Exec(`UPDATE custom_duas SET title_bn=?, text_ar=?, transliteration_bn=?, meaning_bn=?, reference_bn=?, repeat_count=?, updated_at=? WHERE id=?`,
		in.TitleBn, in.TextAr, in.TransliterationBn, in.MeaningBn, in.ReferenceBn, in.RepeatCount, nowUTC(), id)
	if err != nil {
		return Dua{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return Dua{}, ErrNotFound
	}
	if s.bus != nil {
		s.bus.Changed("duas", "custom_updated", int64(id))
	}
	return s.getCustomDua(id)
}

// DeleteCustomDua removes a custom dua and any bookmark pointing at it.
func (s *Service) DeleteCustomDua(id int) error {
	if id < customDuaBaseID {
		return ErrNotFound
	}
	tx, err := s.st.DB().Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM dua_bookmarks WHERE dua_id=?`, id); err != nil {
		return fmt.Errorf("duas: delete bookmark: %w", err)
	}
	res, err := tx.Exec(`DELETE FROM custom_duas WHERE id=?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if s.bus != nil {
		s.bus.Changed("duas", "custom_deleted", int64(id))
	}
	return nil
}

func (s *Service) searchCustomLike(norm string) ([]Dua, error) {
	pat := store.LikePattern(norm)
	rows, err := s.st.DB().Query(customSelect+`WHERE c.title_bn LIKE ? ESCAPE '\' OR c.meaning_bn LIKE ? ESCAPE '\'
		OR c.transliteration_bn LIKE ? ESCAPE '\' OR c.text_ar LIKE ? ESCAPE '\'
		ORDER BY c.updated_at DESC, c.id DESC`, pat, pat, pat, pat)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Dua{}
	for rows.Next() {
		d, err := scanDua(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

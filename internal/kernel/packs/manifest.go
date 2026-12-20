// Package packs defines the content-pack manifest, kinds and safe table specs.
package packs

import (
	"context"
	"errors"
	"regexp"
	"strings"
)

// Pack kinds (fixed vocabulary; features register importers per kind).
const (
	KindQuranText        = "quran_text"
	KindQuranTranslation = "quran_translation"
	KindQuranTafsir      = "quran_tafsir"
	KindQuranSurahInfo   = "quran_surah_info"
	KindHadithCollection = "hadith_collection"
	KindDuas             = "duas"
)

// FileSpec is one data file inside a pack archive.
type FileSpec struct {
	Table  string `json:"table"`
	File   string `json:"file"`
	SHA256 string `json:"sha256"`
	Rows   int    `json:"rows"`
	// Format is "json" (array of row objects) or "jsonl" (one row object per line).
	Format string `json:"format,omitempty"`
}

// Manifest is manifest.json inside every pack archive.
type Manifest struct {
	ID            string     `json:"id"`
	Version       string     `json:"version"`
	Kind          string     `json:"kind"`
	Language      string     `json:"language"`
	Title         string     `json:"title"`
	Description   string     `json:"description,omitempty"`
	Source        string     `json:"source"`
	License       string     `json:"license"`
	MinAppVersion string     `json:"minAppVersion"`
	RowCount      int        `json:"rowCount"`
	Files         []FileSpec `json:"files"`
	// DataScope identifies the rows owned by this pack inside shared tables
	// (e.g. translation_id for quran translations, collection_id for hadith).
	DataScope *DataScope `json:"dataScope,omitempty"`
}

// DataScope names the column/value pair owned by a pack inside shared tables.
type DataScope struct {
	Column string `json:"column"`
	Value  string `json:"value"`
}

// TableSpec is a code-controlled allowlist entry for one destination table.
type TableSpec struct {
	Table   string
	Columns []string
	// Mode is "replace" (DELETE FROM table, then insert) or "upsert" (INSERT OR REPLACE).
	Mode string
	// Conflict lists columns forming the primary key for upsert mode.
	Conflict []string
	// Required lists columns every row must contain (blank values rejected for non-empty flag).
	Required []string
}

// KindDef lists the tables a pack kind may write.
type KindDef struct {
	Kind        string
	Bundle      bool
	Description string
	Tables      []TableSpec
}

// Index describes one row in an FTS table after import (optional).
type IndexDef struct {
	FTS   string
	Query string
}

// Registry maps kind -> allowed tables. It is code-controlled, never manifest-controlled.
var kindDefs = map[string]KindDef{
	KindQuranText: {Kind: KindQuranText, Bundle: true, Description: "Quran Arabic text and surah metadata", Tables: []TableSpec{
		{Table: "surahs", Columns: []string{"id", "name_ar", "name_bn", "meaning_bn", "revelation", "ayah_count"}, Mode: "upsert", Conflict: []string{"id"}},
		{Table: "ayahs", Columns: []string{"surah_id", "ayah", "text_ar", "text_ar_norm"}, Mode: "replace"},
	}},
	KindQuranTranslation: {Kind: KindQuranTranslation, Bundle: true, Description: "Quran translation", Tables: []TableSpec{
		{Table: "quran_translations", Columns: []string{"translation_id", "surah_id", "ayah", "text_bn", "text_norm"}, Mode: "replace"},
		{Table: "quran_translation_meta", Columns: []string{"translation_id", "name_bn", "author", "language", "source", "license", "is_default"}, Mode: "upsert", Conflict: []string{"translation_id"}},
	}},
	KindQuranTafsir: {Kind: KindQuranTafsir, Bundle: false, Description: "Quran tafsir", Tables: []TableSpec{
		{Table: "quran_tafsir", Columns: []string{"tafsir_id", "surah_id", "ayah", "text_bn"}, Mode: "replace"},
	}},
	KindQuranSurahInfo: {Kind: KindQuranSurahInfo, Bundle: true, Description: "Quran surah introductions, context and highlights", Tables: []TableSpec{
		{Table: "quran_surah_info", Columns: []string{
			"surah_id", "other_names_bn", "revelation_order", "pages_bn",
			"context_bn", "reason_bn", "audience_bn", "central_theme_bn",
			"topics_json", "stories_json", "highlights_json", "lessons_json",
			"note_bn", "sajdah_ayah",
		}, Mode: "replace", Required: []string{"surah_id", "context_bn", "central_theme_bn"}},
	}},
	KindHadithCollection: {Kind: KindHadithCollection, Bundle: true, Description: "Hadith collection", Tables: []TableSpec{
		{Table: "hadith_collections", Columns: []string{"id", "name_bn", "name_ar", "author_bn", "description_bn", "hadith_count", "book_count"}, Mode: "upsert", Conflict: []string{"id"}},
		{Table: "hadith_books", Columns: []string{"collection_id", "book_number", "name_bn", "name_en"}, Mode: "replace"},
		{Table: "hadiths", Columns: []string{"collection_id", "hadith_number", "arabic_number", "book_number", "text_ar", "text_bn", "text_bn_norm", "grade", "reference"}, Mode: "replace"},
	}},
	KindDuas: {Kind: KindDuas, Bundle: true, Description: "Duas and adhkar", Tables: []TableSpec{
		{Table: "dua_categories", Columns: []string{"id", "slug", "title_bn", "description_bn", "sort_order", "icon"}, Mode: "replace"},
		{Table: "duas", Columns: []string{"id", "category_id", "title_bn", "text_ar", "transliteration_bn", "meaning_bn", "reference_bn", "repeat_count", "is_daily", "daily_slot", "sort_order"}, Mode: "replace"},
	}},
}

var idRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,60}$`)
var fileRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,80}$`)

// Kind returns the definition for a pack kind.
func Kind(kind string) (KindDef, bool) {
	d, ok := kindDefs[kind]
	return d, ok
}

// Kinds returns all kind definitions.
func Kinds() []KindDef {
	out := make([]KindDef, 0, len(kindDefs))
	for _, d := range kindDefs {
		out = append(out, d)
	}
	return out
}

// ValidateManifest checks required fields and per-kind file allowlists.
func ValidateManifest(m Manifest) error {
	if !idRe.MatchString(m.ID) {
		return errors.New("manifest: invalid pack id")
	}
	if strings.TrimSpace(m.Version) == "" || len(m.Version) > 32 {
		return errors.New("manifest: version is required")
	}
	if strings.TrimSpace(m.Title) == "" {
		return errors.New("manifest: title is required")
	}
	if len(m.Title) > 200 || len(m.Description) > 2000 {
		return errors.New("manifest: title/description is too long")
	}
	if strings.TrimSpace(m.Source) == "" || strings.TrimSpace(m.License) == "" {
		return errors.New("manifest: source and license are required")
	}
	if m.MinAppVersion != "" && !semverRe.MatchString(m.MinAppVersion) {
		return errors.New("manifest: minAppVersion must be x.y.z")
	}
	def, ok := Kind(m.Kind)
	if !ok {
		return errors.New("manifest: unknown pack kind " + m.Kind)
	}
	if len(m.Files) == 0 {
		return errors.New("manifest: at least one file is required")
	}
	allowed := map[string]bool{}
	for _, t := range def.Tables {
		allowed[t.Table] = true
	}
	seen := map[string]bool{}
	for _, f := range m.Files {
		if !allowed[f.Table] {
			return errors.New("manifest: table " + f.Table + " is not allowed for kind " + m.Kind)
		}
		if seen[f.Table] {
			return errors.New("manifest: duplicate table " + f.Table)
		}
		seen[f.Table] = true
		if !fileRe.MatchString(f.File) || strings.Contains(f.File, "..") {
			return errors.New("manifest: invalid file name " + f.File)
		}
		if len(f.SHA256) != 64 {
			return errors.New("manifest: file " + f.File + " needs a sha256")
		}
		if f.Rows < 0 || f.Rows > 5_000_000 {
			return errors.New("manifest: invalid row count for " + f.File)
		}
	}
	if m.DataScope != nil {
		if !scopeColumns[m.DataScope.Column] || !scopeValueRe.MatchString(m.DataScope.Value) {
			return errors.New("manifest: invalid dataScope")
		}
	}
	return nil
}

var scopeColumns = map[string]bool{"translation_id": true, "collection_id": true, "tafsir_id": true}
var scopeValueRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,40}$`)

var semverRe = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)

// CheckMinVersion reports whether appVersion satisfies manifest.MinAppVersion.
func CheckMinVersion(minVersion, appVersion string) error {
	if minVersion == "" {
		return nil
	}
	if compareSemver(appVersion, minVersion) < 0 {
		return errors.New("pack requires app version " + minVersion + " or newer")
	}
	return nil
}

func compareSemver(a, b string) int {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < 3; i++ {
		var x, y int
		if i < len(pa) {
			x = atoi(pa[i])
		}
		if i < len(pb) {
			y = atoi(pb[i])
		}
		if x < y {
			return -1
		}
		if x > y {
			return 1
		}
	}
	return 0
}

func atoi(s string) int {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			break
		}
		n = n*10 + int(r-'0')
	}
	return n
}

// Source opens a pack data file by manifest file name.
type Source func(name string) ([]byte, error)

// Importer imports a pack into the database. Implemented by internal/content.
type Importer interface {
	Import(ctx context.Context, m Manifest, open Source) (ImportResult, error)
	Remove(ctx context.Context, packID string, kind string) error
}

// ImportResult summarizes an import.
type ImportResult struct {
	Rows   int      `json:"rows"`
	Tables []string `json:"tables"`
}

// Command packs builds the offline content packs from pinned upstream sources.
// Sources are cached outside the repository; every file is SHA-256 verified
// before use, and archives are reproducible.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"islamic-guide/internal/content"
	"islamic-guide/internal/kernel/packs"
)

const appVersion = "0.1.0"

type sourceSpec struct {
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
}

type builder struct {
	root     string
	cacheDir string
	outDir   string
	sources  map[string]sourceSpec
	bookBn   map[string]string
}

func main() {
	root := flag.String("root", ".", "repository root")
	cache := flag.String("cache", defaultCache(), "download cache directory")
	out := flag.String("out", "internal/content", "output content directory (relative to root)")
	only := flag.String("only", "", "comma-separated pack ids to build (default all)")
	flag.Parse()

	b := &builder{root: *root, cacheDir: *cache, outDir: filepath.Join(*root, filepath.FromSlash(*out))}
	if err := b.loadSources(); err != nil {
		fatal(err)
	}
	filter := map[string]bool{}
	for _, id := range strings.Split(*only, ",") {
		if id = strings.TrimSpace(id); id != "" {
			filter[id] = true
		}
	}
	start := time.Now()
	packsList := []struct {
		id string
		fn func() (packs.Manifest, map[string][]byte, bool, error)
	}{
		{"quran-text", b.buildQuranText},
		{"quran-translation-bn-default", b.buildQuranTranslationDefault},
		{"quran-translation-bn-zohurul", b.buildQuranTranslationZohurul},
		{"quran-surah-info", b.buildQuranSurahInfo},
		{"hadith-bukhari", b.buildBukhari},
		{"hadith-muslim", b.buildMuslim},
		{"hadith-abudawud", b.buildAbuDawud},
		{"hadith-tirmidhi", b.buildTirmidhi},
		{"hadith-nasai", b.buildNasai},
		{"hadith-ibnmajah", b.buildIbnMajah},
		{"hadith-malik", b.buildMalik},
		{"hadith-nawawi", b.buildNawawi},
		{"duas-core", b.buildDuas},
	}
	for _, p := range packsList {
		if len(filter) > 0 && !filter[p.id] {
			continue
		}
		m, files, bundled, err := p.fn()
		if err != nil {
			fatal(fmt.Errorf("%s: %w", p.id, err))
		}
		raw, err := content.BuildArchive(m, files)
		if err != nil {
			fatal(fmt.Errorf("%s: build archive: %w", p.id, err))
		}
		dir := filepath.Join(b.outDir, "optional")
		if bundled {
			dir = filepath.Join(b.outDir, "bundled")
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			fatal(err)
		}
		target := filepath.Join(dir, m.ID+".zip")
		if err := os.WriteFile(target, raw, 0o644); err != nil {
			fatal(err)
		}
		fmt.Printf("built %-32s %7d rows  %7.1f KB  -> %s\n", m.ID, m.RowCount, float64(len(raw))/1024, target)
	}
	fmt.Printf("done in %s\n", time.Since(start).Round(time.Millisecond))
}

func defaultCache() string {
	if v := os.Getenv("ISLAMIC_GUIDE_PACK_CACHE"); v != "" {
		return v
	}
	return filepath.Join(os.TempDir(), "islamic-guide-pack-cache")
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "packs:", err)
	os.Exit(1)
}

func (b *builder) loadSources() error {
	data, err := os.ReadFile(filepath.Join(b.root, "packs", "sources.json"))
	if err != nil {
		return err
	}
	b.sources = map[string]sourceSpec{}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("packs/sources.json: %w", err)
	}
	for name, value := range raw {
		if strings.HasPrefix(name, "_") {
			continue
		}
		var spec sourceSpec
		if err := json.Unmarshal(value, &spec); err != nil {
			return fmt.Errorf("packs/sources.json %s: %w", name, err)
		}
		b.sources[name] = spec
	}
	booksRaw, err := os.ReadFile(filepath.Join(b.root, "packs", "hadith-books-bn.json"))
	if err != nil {
		return err
	}
	b.bookBn = map[string]string{}
	if err := json.Unmarshal(booksRaw, &b.bookBn); err != nil {
		return fmt.Errorf("packs/hadith-books-bn.json: %w", err)
	}
	return nil
}

// localizeBookName maps an English hadith-api section name to Bangla when known.
func (b *builder) localizeBookName(name string) string {
	name = strings.TrimSpace(name)
	if bn, ok := b.bookBn[name]; ok && strings.TrimSpace(bn) != "" {
		return bn
	}
	return name
}

// file returns the SHA-256 verified bytes of a pinned source.
func (b *builder) file(name string) ([]byte, error) {
	spec, ok := b.sources[name]
	if !ok {
		return nil, fmt.Errorf("unknown source %s", name)
	}
	if err := os.MkdirAll(b.cacheDir, 0o755); err != nil {
		return nil, err
	}
	path := filepath.Join(b.cacheDir, name)
	if data, err := os.ReadFile(path); err == nil {
		if sum(data) == spec.SHA256 {
			return data, nil
		}
	}
	// Large files are streamed through a hash, then verified before being kept.
	if err := download(spec.URL, path); err != nil {
		return nil, fmt.Errorf("download %s: %w", name, err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if got := sum(data); got != spec.SHA256 {
		_ = os.Remove(path)
		return nil, fmt.Errorf("checksum mismatch for %s: got %s", name, got)
	}
	return data, nil
}

func sum(data []byte) string {
	s := sha256.Sum256(data)
	return hex.EncodeToString(s[:])
}

func download(url, path string) error {
	client := &http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	tmp := path + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, io.LimitReader(resp.Body, 128<<20)); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// dataFile marshals rows and returns the bytes plus the matching manifest FileSpec.
func dataFile(table, name, format string, rows any, count int) (packs.FileSpec, []byte, error) {
	data, err := json.Marshal(rows)
	if err != nil {
		return packs.FileSpec{}, nil, err
	}
	return packs.FileSpec{Table: table, File: name, SHA256: sum(data), Rows: count, Format: format}, data, nil
}

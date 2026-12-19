package content

import (
	"embed"
	"io/fs"
	"sort"
	"strings"
)

// bundled holds the always-installed offline packs baked into the binary.
//
//go:embed all:bundled
var bundled embed.FS

// optional holds additional packs embedded in the binary and installed on demand.
//
//go:embed all:optional
var optional embed.FS

// EmbeddedPack is one zip archive discovered in the embedded content folders.
type EmbeddedPack struct {
	FileName string
	Bundled  bool
	Raw      []byte
}

// EmbeddedPacks returns every embedded pack archive (bundled first, then optional).
func EmbeddedPacks() ([]EmbeddedPack, error) {
	var out []EmbeddedPack
	for _, item := range []struct {
		dir     string
		fsys    embed.FS
		bundled bool
	}{{"bundled", bundled, true}, {"optional", optional, false}} {
		entries, err := fs.ReadDir(item.fsys, item.dir)
		if err != nil {
			continue
		}
		names := make([]string, 0, len(entries))
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".zip") {
				names = append(names, e.Name())
			}
		}
		sort.Strings(names)
		for _, n := range names {
			raw, err := item.fsys.ReadFile(item.dir + "/" + n)
			if err != nil {
				return nil, err
			}
			out = append(out, EmbeddedPack{FileName: n, Bundled: item.bundled, Raw: raw})
		}
	}
	return out, nil
}

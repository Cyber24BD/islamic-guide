package backup

import (
	"archive/zip"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// archiveLimits bounds untrusted backup archives (docs/BACKEND.md §9).
type archiveLimits struct {
	maxEntries      int
	maxEntryBytes   uint64
	maxTotalBytes   uint64
	ratioThreshold  uint64
	maxRatio        uint64
	maxManifestSize int64
	maxSettingsSize int64
}

func defaultLimits() archiveLimits {
	return archiveLimits{
		maxEntries:      10000,
		maxEntryBytes:   2 << 30, // 2 GB per entry
		maxTotalBytes:   8 << 30, // 8 GB total
		ratioThreshold:  8 << 20, // ratio checked above 8 MB
		maxRatio:        200,
		maxManifestSize: 4 << 20,
		maxSettingsSize: 2 << 20,
	}
}

const (
	entryManifest   = "manifest"
	entrySettings   = "settings"
	entryDB         = "db"
	entryAttachment = "attachment"
	entryDir        = "dir"
)

// classifyEntry validates an archive entry name and returns its kind. Only the
// fixed backup layout is accepted (manifest, settings, db, attachments/**).
func classifyEntry(name string) (string, error) {
	if isDirEntry := strings.HasSuffix(name, "/"); isDirEntry {
		trimmed := strings.TrimSuffix(name, "/")
		if trimmed == "attachments" {
			return entryDir, nil
		}
		if strings.HasPrefix(trimmed+"/", attachEntryPrefix) && validRelPath(strings.TrimPrefix(trimmed, "attachments")) {
			return entryDir, nil
		}
		return "", fmt.Errorf("%w: unexpected directory %q", ErrUnsafeArchive, name)
	}
	switch name {
	case manifestEntryName:
		return entryManifest, nil
	case settingsEntryName:
		return entrySettings, nil
	case dbEntryName:
		return entryDB, nil
	}
	if strings.HasPrefix(name, attachEntryPrefix) {
		rest := strings.TrimPrefix(name, attachEntryPrefix)
		if !validRelPath(rest) {
			return "", fmt.Errorf("%w: invalid attachment path %q", ErrUnsafeArchive, name)
		}
		return entryAttachment, nil
	}
	return "", fmt.Errorf("%w: unexpected entry %q", ErrUnsafeArchive, name)
}

func validRelPath(p string) bool {
	p = strings.TrimPrefix(p, "/")
	if p == "" || len(p) > 1024 || strings.ContainsAny(p, "\\\x00:") {
		return false
	}
	segs := strings.Split(p, "/")
	if len(segs) > 16 {
		return false
	}
	for _, seg := range segs {
		if seg == "" || seg == "." || seg == ".." || len(seg) > 255 {
			return false
		}
	}
	return true
}

// archiveInspection is the metadata validated before any extraction.
type archiveInspection struct {
	manifest    Manifest
	settings    map[string]string
	entries     int
	attachments int
	dbSize      int64
	dbSHA256    string
	fileSize    int64
}

// inspectArchive verifies the zip structure, safety limits, manifest, schema
// compatibility and database checksum without writing anything to disk.
func inspectArchive(path string, lim archiveLimits, svc *Service) (*archiveInspection, error) {
	st, err := os.Stat(path)
	if err != nil || !st.Mode().IsRegular() {
		return nil, fmt.Errorf("%w: ব্যাকআপ ফাইল পাওয়া যায়নি", ErrValidation)
	}
	zr, err := zip.OpenReader(path)
	if err != nil {
		return nil, fmt.Errorf("%w: অবৈধ ZIP আর্কাইভ", ErrValidation)
	}
	defer zr.Close()

	info := &archiveInspection{fileSize: st.Size()}
	seen := map[string]bool{}
	var total uint64
	var manifestFile, dbFile, settingsFile *zip.File
	for _, f := range zr.File {
		info.entries++
		if info.entries > lim.maxEntries {
			return nil, fmt.Errorf("%w: too many entries (max %d)", ErrUnsafeArchive, lim.maxEntries)
		}
		if seen[f.Name] {
			return nil, fmt.Errorf("%w: duplicate entry %q", ErrUnsafeArchive, f.Name)
		}
		seen[f.Name] = true
		kind, err := classifyEntry(f.Name)
		if err != nil {
			return nil, err
		}
		mode := f.FileInfo().Mode()
		if mode&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("%w: symbolic links are not allowed (%q)", ErrUnsafeArchive, f.Name)
		}
		if !mode.IsRegular() && !mode.IsDir() {
			return nil, fmt.Errorf("%w: non-regular entry %q", ErrUnsafeArchive, f.Name)
		}
		if kind == entryDir {
			continue
		}
		if f.UncompressedSize64 > lim.maxEntryBytes {
			return nil, fmt.Errorf("%w: entry %q is too large", ErrUnsafeArchive, f.Name)
		}
		if f.UncompressedSize64 > lim.ratioThreshold {
			if f.CompressedSize64 == 0 || f.UncompressedSize64/f.CompressedSize64 > lim.maxRatio {
				return nil, fmt.Errorf("%w: entry %q has a suspicious compression ratio", ErrUnsafeArchive, f.Name)
			}
		}
		total += f.UncompressedSize64
		if total > lim.maxTotalBytes {
			return nil, fmt.Errorf("%w: archive expands beyond the size limit", ErrUnsafeArchive)
		}
		switch kind {
		case entryManifest:
			manifestFile = f
		case entrySettings:
			settingsFile = f
		case entryDB:
			dbFile = f
		case entryAttachment:
			info.attachments++
		}
	}
	if manifestFile == nil || dbFile == nil {
		return nil, fmt.Errorf("%w: manifest or database is missing", ErrValidation)
	}
	if manifestFile.UncompressedSize64 > uint64(lim.maxManifestSize) {
		return nil, fmt.Errorf("%w: manifest is too large", ErrUnsafeArchive)
	}
	rawManifest, err := readZipEntry(manifestFile, lim.maxManifestSize)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(rawManifest, &info.manifest); err != nil {
		return nil, fmt.Errorf("%w: অবৈধ manifest", ErrValidation)
	}
	if err := validateManifest(info.manifest); err != nil {
		return nil, err
	}
	if err := svc.checkSchema(info.manifest); err != nil {
		return nil, err
	}
	info.settings = map[string]string{}
	if settingsFile != nil {
		if settingsFile.UncompressedSize64 > uint64(lim.maxSettingsSize) {
			return nil, fmt.Errorf("%w: settings file is too large", ErrUnsafeArchive)
		}
		rawSettings, err := readZipEntry(settingsFile, lim.maxSettingsSize)
		if err != nil {
			return nil, err
		}
		if len(bytes.TrimSpace(rawSettings)) > 0 {
			parsed := map[string]string{}
			if err := json.Unmarshal(rawSettings, &parsed); err != nil {
				return nil, fmt.Errorf("%w: অবৈধ settings.json", ErrValidation)
			}
			for k, v := range parsed {
				if isSecretSetting(k) || len(k) > 64 || len(v) > 8192 {
					continue
				}
				info.settings[k] = v
			}
		}
	}
	sum, size, err := hashZipEntry(dbFile, lim.maxEntryBytes)
	if err != nil {
		return nil, err
	}
	if size != int64(dbFile.UncompressedSize64) {
		return nil, fmt.Errorf("%w: database entry size mismatch", ErrUnsafeArchive)
	}
	if !strings.EqualFold(sum, info.manifest.DBSHA256) || (info.manifest.DBSize > 0 && size != info.manifest.DBSize) {
		return nil, fmt.Errorf("%w: ডাটাবেস চেকসাম মেলেনি", ErrChecksum)
	}
	info.dbSize = size
	info.dbSHA256 = strings.ToLower(sum)
	return info, nil
}

func validateManifest(m Manifest) error {
	if m.Format != FormatName {
		return fmt.Errorf("%w: অসমর্থিত ব্যাকআপ ফরম্যাট", ErrValidation)
	}
	if m.FormatVersion < 1 || m.FormatVersion > FormatVersion {
		return fmt.Errorf("%w: unsupported backup format version %d", ErrValidation, m.FormatVersion)
	}
	if m.SchemaVersion < 1 || m.DBFile != dbEntryName {
		return fmt.Errorf("%w: manifest metadata is invalid", ErrValidation)
	}
	if len(m.DBSHA256) != 64 {
		return fmt.Errorf("%w: manifest checksum is invalid", ErrValidation)
	}
	if _, err := hex.DecodeString(m.DBSHA256); err != nil {
		return fmt.Errorf("%w: manifest checksum is invalid", ErrValidation)
	}
	if strings.TrimSpace(m.CreatedAt) == "" {
		return fmt.Errorf("%w: manifest createdAt is missing", ErrValidation)
	}
	return nil
}

// isSecretSetting filters credential-like keys out of settings.json.
func isSecretSetting(key string) bool {
	k := strings.ToLower(strings.TrimSpace(key))
	for _, needle := range []string{"secret", "token", "password", "passwd", "api_key", "apikey", "api-key", "key_ref", "credential", "private"} {
		if strings.Contains(k, needle) {
			return true
		}
	}
	return false
}

// problemFor maps restore errors to user-facing Bangla validation messages.
func problemFor(err error) string {
	switch {
	case errors.Is(err, ErrSchemaNewer):
		return "ব্যাকআপটি নতুন সংস্করণের অ্যাপ থেকে তৈরি — এই সংস্করণে পুনরুদ্ধার করা যাবে না"
	case errors.Is(err, ErrUnsafeArchive):
		return "আর্কাইভটি নিরাপত্তা সীমা লঙ্ঘন করেছে: " + err.Error()
	case errors.Is(err, ErrChecksum):
		return "ডাটাবেস চেকসাম মেলেনি — ব্যাকআপটি ক্ষতিগ্রস্ত হতে পারে"
	case errors.Is(err, ErrValidation):
		return "অবৈধ ব্যাকআপ: " + err.Error()
	default:
		return "ব্যাকআপ পড়া যায়নি: " + err.Error()
	}
}

// ValidateBackup checks an archive and reports whether it can be restored.
func (s *Service) ValidateBackup(path string) Validation {
	v := Validation{Path: path, FileName: filepath.Base(path)}
	st, err := os.Stat(path)
	if err != nil || !st.Mode().IsRegular() {
		v.Problems = []string{"ব্যাকআপ ফাইল পাওয়া যায়নি বা এটি নিয়মিত ফাইল নয়"}
		return v
	}
	v.SizeBytes = st.Size()
	info, err := inspectArchive(path, s.limits, s)
	if err != nil {
		v.Problems = []string{problemFor(err)}
		return v
	}
	v.OK = true
	v.Entries = info.entries
	v.Attachments = info.attachments
	manifest := info.manifest
	v.Manifest = &manifest
	return v
}

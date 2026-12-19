package services

import (
	"context"

	"islamic-guide/internal/app"
	"islamic-guide/internal/content"
)

// ContentService is the Wails-bound facade for content pack management.
type ContentService struct{ rt *app.Runtime }

// NewContentService creates the content facade.
func NewContentService(rt *app.Runtime) *ContentService { return &ContentService{rt: rt} }

// ListPacks returns installed and available content packs.
func (s *ContentService) ListPacks() ([]content.PackInfo, error) { return s.rt.Content.List() }

// InstallPack installs an optional embedded pack by id.
func (s *ContentService) InstallPack(packID string) (content.PackInfo, error) {
	return s.rt.Content.InstallEmbedded(context.Background(), packID)
}

// InstallPackArchive installs a pack zip from a local file path.
func (s *ContentService) InstallPackArchive(path string) (content.PackInfo, error) {
	return s.rt.Content.InstallFromArchiveFile(context.Background(), path)
}

// RemovePack uninstalls an optional pack and compacts the database.
func (s *ContentService) RemovePack(packID string) (int64, error) {
	return s.rt.Content.RemoveWithCompact(context.Background(), packID)
}

// StorageStats returns disk usage summary.
func (s *ContentService) StorageStats() (content.StorageStats, error) { return s.rt.Content.Stats() }

// CompactDatabase runs VACUUM and returns the size before and after in bytes.
func (s *ContentService) CompactDatabase() (int64, int64, error) {
	return s.rt.Content.Compact(context.Background())
}

package app

import (
	"runtime"

	"islamic-guide/internal/platform"
)

// Status is the runtime status payload shown in the UI and returned by AppService.
type Status struct {
	Version          string   `json:"version"`
	AppName          string   `json:"appName"`
	AppNameBn        string   `json:"appNameBn"`
	AppID            string   `json:"appId"`
	DataDir          string   `json:"dataDir"`
	OS               string   `json:"os"`
	SchemaVersion    int      `json:"schemaVersion"`
	FTSSearch        bool     `json:"ftsSearch"`
	Features         []string `json:"features"`
	Packs            []string `json:"packs"`
	ServerSupported  bool     `json:"serverSupported"`
	ServerRunning    bool     `json:"serverRunning"`
	ServerURL        string   `json:"serverUrl"`
	ServerPort       int      `json:"serverPort"`
	StartedAt        string   `json:"startedAt"`
	DataDirBytes     int64    `json:"dataDirBytes"`
	TasbihEnabled    bool     `json:"tasbihEnabled"`
	Notifications    bool     `json:"notifications"`
}

// Status builds the current runtime status snapshot.
func (rt *Runtime) Status() Status {
	s := Status{
		Version:         Version,
		AppName:         AppName,
		AppNameBn:       AppNameBn,
		AppID:           AppID,
		DataDir:         rt.DataDir(),
		OS:              runtime.GOOS,
		SchemaVersion:   rt.Store.SchemaVersion(),
		FTSSearch:       rt.Store.FTSAvailable(),
		Features:        rt.Modules.Names(),
		Packs:           rt.Content.InstalledPacks(),
		ServerSupported: platform.LocalServerSupported(),
		ServerRunning:   rt.Server.Running(),
		ServerURL:       rt.Server.BaseURL(),
		ServerPort:      rt.Server.Port(),
		StartedAt:       rt.startedAt.UTC().Format("2006-01-02T15:04:05Z07:00"),
		TasbihEnabled:   true,
		Notifications:   true,
	}
	if s.Features == nil {
		s.Features = []string{}
	}
	if s.Packs == nil {
		s.Packs = []string{}
	}
	if stats, err := rt.Content.Stats(); err == nil {
		s.DataDirBytes = stats.DataDirBytes
	}
	return s
}

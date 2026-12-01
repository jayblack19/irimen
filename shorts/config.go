package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

const (
	appName    = "GypsiVibeShorts"
	appVersion = "1.0.0"
	listenAddr = "127.0.0.1:47812"
)

// Settings are remembered between runs.
type Settings struct {
	LastVideo    string  `json:"lastVideo"`
	Count        int     `json:"count"`        // how many Shorts (3–4)
	MinLen       float64 `json:"minLen"`       // seconds
	MaxLen       float64 `json:"maxLen"`       // seconds
	Mode         string  `json:"mode"`         // auto | dil | pisen
	CropSubs     string  `json:"cropSubs"`     // auto | ano | ne  (episode has burned-in subtitles at the bottom)
	Frame        string  `json:"frame"`        // stred (fills the middle) | cely (whole picture)
	BurnLang     string  `json:"burnLang"`     // language of the captions burned into the picture
	CutPauses    bool    `json:"cutPauses"`    // remove long pauses between lines
	EndCard      bool    `json:"endCard"`      // "▶ CELÝ DÍL" card at the end
	Series       string  `json:"series"`       // shown in the small line at the top
	Boost        string  `json:"boost"`        // extra phrases that make a moment better, one per line
	OutDirName   string  `json:"outDirName"`   // folder created next to the video
	ProgressBar  bool    `json:"progressBar"`  // thin bar at the bottom
	KeepTempFile bool    `json:"keepTempFile"` // keep .ass files (debugging)
}

func defaultSettings() Settings {
	return Settings{
		Count: 4, MinLen: 20, MaxLen: 40, Mode: "auto", CropSubs: "auto", Frame: "stred",
		BurnLang: "cs", CutPauses: true, EndCard: true, Series: "Šéfové z Gypsi Vibe",
		Boost:      "Dík, aká peknučka\nBáro Fero\nzhlédnutí\nviews\nbabička\ndevět dětí",
		OutDirName: "Shorts", ProgressBar: true,
	}
}

func (s *Settings) fix() {
	d := defaultSettings()
	if s.Count < 1 || s.Count > 8 {
		s.Count = d.Count
	}
	if s.MinLen < 8 || s.MinLen > 58 {
		s.MinLen = d.MinLen
	}
	if s.MaxLen < s.MinLen+4 || s.MaxLen > 59 {
		s.MaxLen = d.MaxLen
		if s.MaxLen < s.MinLen+4 {
			s.MaxLen = s.MinLen + 4
		}
	}
	switch s.Mode {
	case "auto", "dil", "pisen":
	default:
		s.Mode = "auto"
	}
	switch s.CropSubs {
	case "auto", "ano", "ne":
	default:
		s.CropSubs = "auto"
	}
	if s.Frame != "cely" {
		s.Frame = "stred"
	}
	if s.BurnLang == "" {
		s.BurnLang = "cs"
	}
	if s.OutDirName == "" {
		s.OutDirName = "Shorts"
	}
}

type store struct {
	mu sync.Mutex
	s  Settings
}

func dataDir() string {
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		base = "."
	}
	d := filepath.Join(base, appName)
	os.MkdirAll(d, 0o755)
	return d
}

func loadStore() *store {
	st := &store{s: defaultSettings()}
	if b, err := os.ReadFile(filepath.Join(dataDir(), "nastaveni.json")); err == nil {
		json.Unmarshal(b, &st.s)
	}
	st.s.fix()
	return st
}

func (st *store) get() Settings {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.s
}

func (st *store) set(s Settings) error {
	s.fix()
	st.mu.Lock()
	st.s = s
	st.mu.Unlock()
	b, _ := json.MarshalIndent(s, "", "  ")
	p := filepath.Join(dataDir(), "nastaveni.json")
	if err := os.WriteFile(p+".tmp", b, 0o644); err != nil {
		return err
	}
	return os.Rename(p+".tmp", p)
}

// exeDir is where the app is installed (ffmpeg/ and assets/ live next to it).
func exeDir() string {
	if p, err := os.Executable(); err == nil {
		d := filepath.Dir(p)
		if _, err := os.Stat(filepath.Join(d, "assets")); err == nil {
			return d
		}
	}
	wd, _ := os.Getwd()
	return wd
}

func ffmpegPath() string  { return toolPath("ffmpeg") }
func ffprobePath() string { return toolPath("ffprobe") }

func toolPath(name string) string {
	exe := name
	if isWindows {
		exe += ".exe"
	}
	p := filepath.Join(exeDir(), "ffmpeg", exe)
	if _, err := os.Stat(p); err == nil {
		return p
	}
	return name
}

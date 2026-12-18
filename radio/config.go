package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const (
	appName       = "GypsiVibeRadio"
	appVersion    = "1.8.0"
	listenAddr    = "127.0.0.1:47811"
	defaultRTMP   = "rtmp://a.rtmp.youtube.com/live2"
	defaultName   = "GYPSI VIBE RADIO"
	defaultTag    = "Romská hudba nonstop • 24/7"
	defaultSlideS = 20
)

// Config is what the user sets in the app. The stream key is kept
// encrypted (Windows DPAPI) in StreamKeyEnc and never sent to the browser.
type Config struct {
	MusicDir     string   `json:"musicDir"`
	JingleDir    string   `json:"jingleDir"`
	JingleEvery  int      `json:"jingleEvery"`
	ImagesDir    string   `json:"imagesDir"`
	BgVideo      string   `json:"bgVideo"`
	SlideSeconds int      `json:"slideSeconds"`
	StationName  string   `json:"stationName"`
	Tagline      string   `json:"tagline"`
	Quality      string   `json:"quality"` // "720p" or "1080p"
	Shuffle      bool     `json:"shuffle"`
	Normalize    bool     `json:"normalize"`
	AutoStart    bool     `json:"autoStart"`
	StyleBlocks  bool     `json:"styleBlocks"`
	BlockSize    int      `json:"blockSize"`
	Promos       []string `json:"promos"`
	PromoSeconds int      `json:"promoSeconds"`
	RTMPURL      string   `json:"rtmpUrl"`
	StreamKeyEnc string   `json:"streamKeyEnc,omitempty"`
	Dests        []Dest   `json:"dests"`
	// live chat on screen (YouTube Data API key, DPAPI-encrypted)
	ChatOverlay bool   `json:"chatOverlay"`
	ChatChannel string `json:"chatChannel"`
	APIKeyEnc   string `json:"apiKeyEnc,omitempty"`
	SupportLine string `json:"supportLine"`
}

func defaultConfig() Config {
	return Config{
		JingleEvery:  4,
		SlideSeconds: defaultSlideS,
		StationName:  defaultName,
		Tagline:      defaultTag,
		Quality:      "720p",
		Shuffle:      true,
		Normalize:    true,
		RTMPURL:      defaultRTMP,
		StyleBlocks:  true,
		BlockSize:    4,
		Promos:       defaultPromos,
		PromoSeconds: 20,
		Dests:        defaultDests(),
		ChatOverlay:  true,
		ChatChannel:  "@GypsiVibe",
		SupportLine:  defaultSupport,
	}
}

func (c *Config) fix() {
	d := defaultConfig()
	if c.SlideSeconds < 5 {
		c.SlideSeconds = d.SlideSeconds
	}
	if c.SlideSeconds > 120 {
		c.SlideSeconds = 120
	}
	if c.Promos == nil {
		c.Promos = d.Promos
	}
	if c.PromoSeconds < 8 {
		c.PromoSeconds = d.PromoSeconds
	}
	if c.BlockSize < 1 {
		c.BlockSize = d.BlockSize
	}
	if c.JingleEvery < 0 {
		c.JingleEvery = 0
	}
	if c.StationName == "" {
		c.StationName = d.StationName
	}
	if c.Quality != "1080p" {
		c.Quality = "720p"
	}
	if c.RTMPURL == "" {
		c.RTMPURL = d.RTMPURL
	}
	c.Dests = fixDests(c.Dests)
	if strings.TrimSpace(c.ChatChannel) == "" {
		c.ChatChannel = d.ChatChannel
	}
}

func (c Config) size() (int, int) {
	if c.Quality == "1080p" {
		return 1920, 1080
	}
	return 1280, 720
}

func (c Config) videoBitrate() string {
	if c.Quality == "1080p" {
		return "4500k"
	}
	return "2800k"
}

// Calls to action that take turns on screen.
var defaultPromos = []string{
	"Líbí se ti rádio? Dej ODBĚR a zapni zvoneček!",
	"Staň se ČLENEM kanálu: tlačítko Připojit se pod videem",
	"VIP členové si můžou přát písničku",
	"Pomozte nám k 5 000! Odebírej rodinu Gypsi Vibe",
	"Seriál Šéfové z Gypsi Vibe: nový díl každou neděli ve 20:00",
	"Napiš do chatu, odkud posloucháš!",
	"Dej LIKE, ať nás najde víc lidí",
	"Gypsi Vibe najdeš i na TikToku: @gypsi_vibe",
}

type store struct {
	mu   sync.Mutex
	path string
	cfg  Config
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
	s := &store{path: filepath.Join(dataDir(), "config.json"), cfg: defaultConfig()}
	if b, err := os.ReadFile(s.path); err == nil {
		json.Unmarshal(b, &s.cfg)
	}
	s.cfg.fix()
	return s
}

func (s *store) get() Config {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cfg
}

func (s *store) set(c Config) error {
	c.fix()
	s.mu.Lock()
	s.cfg = c
	s.mu.Unlock()
	b, _ := json.MarshalIndent(c, "", "  ")
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *store) streamKey() string {
	c := s.get()
	if c.StreamKeyEnc == "" {
		return ""
	}
	k, err := unprotect(c.StreamKeyEnc)
	if err != nil {
		return ""
	}
	return k
}

const defaultSupport = "★ Podpořte naše rádio: Superchat • Super nálepky • Členství"

func (s *store) apiKey() string {
	c := s.get()
	if c.APIKeyEnc == "" {
		return ""
	}
	k, err := unprotect(c.APIKeyEnc)
	if err != nil {
		return ""
	}
	return k
}

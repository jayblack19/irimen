// Gypsi Vibe Radio: plays a folder of songs 24/7 as a YouTube live stream
// with an animated picture and "now playing" titles. No OBS needed.
// The control panel is a small web page served on this computer only.
package main

import (
	"context"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

//go:embed web
var webFS embed.FS

type server struct {
	st     *store
	eng    *Engine
	prevMu sync.Mutex
	quit   chan struct{}
}

func main() {
	autostart := flag.Bool("autostart", false, "spuštěno po startu Windows")
	noBrowser := flag.Bool("no-browser", false, "neotevírat ovládací panel")
	flag.Parse()

	url := "http://" + listenAddr + "/"
	ln, err := net.Listen("tcp", listenAddr)
	if err != nil {
		// already running: just show its panel
		openPath(url)
		return
	}
	killChildrenWithApp()
	killStaleFFmpeg()
	adoptSandboxData(dataDir())
	st := loadStore()
	s := &server{st: st, eng: newEngine(st), quit: make(chan struct{})}
	s.eng.logf("Gypsi Vibe Radio %s spuštěno.", appVersion)
	s.eng.chat = &chatWatcher{pl: func() *Playlist { return s.eng.curPl.Load() }}
	go s.eng.chat.run(context.Background(), st, s.eng.isLive, s.eng.logf)

	mux := http.NewServeMux()
	sub, _ := fs.Sub(webFS, "web")
	mux.Handle("/", http.FileServer(http.FS(sub)))
	mux.HandleFunc("/api/state", s.state)
	mux.HandleFunc("/api/config", s.config)
	mux.HandleFunc("/api/start", s.start)
	mux.HandleFunc("/api/stop", s.post(func() { s.eng.Stop() }))
	mux.HandleFunc("/api/skip", s.post(func() { s.eng.Skip() }))
	mux.HandleFunc("/api/pick", s.pick)
	mux.HandleFunc("/api/preview.png", s.preview)
	mux.HandleFunc("/api/open", s.open)
	mux.HandleFunc("/api/quit", s.post(func() { go func() { time.Sleep(300 * time.Millisecond); close(s.quit) }() }))

	srv := &http.Server{Handler: guard(mux)}
	go srv.Serve(ln)

	c := st.get()
	if *autostart {
		if c.AutoStart && st.streamKey() != "" && c.MusicDir != "" {
			go func() {
				time.Sleep(20 * time.Second) // let the network come up after boot
				if err := s.eng.Start("live"); err != nil {
					s.eng.logf("Automatický start nevyšel: %v", err)
				}
			}()
		}
	} else if !*noBrowser {
		openPath(url)
	}

	<-s.quit
	s.eng.Stop()
	srv.Close()
}

// guard only lets this computer's browser talk to the panel.
func guard(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if host != listenAddr && host != strings.Replace(listenAddr, "127.0.0.1", "localhost", 1) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if r.Method == http.MethodPost {
			if o := r.Header.Get("Origin"); o != "" && o != "http://"+host {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
		}
		w.Header().Set("Cache-Control", "no-store")
		h.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func (s *server) post(f func()) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST", http.StatusMethodNotAllowed)
			return
		}
		f()
		writeJSON(w, map[string]bool{"ok": true})
	}
}

type publicConfig struct {
	Config
	HasKey     bool   `json:"hasKey"`
	HasAPIKey  bool   `json:"hasApiKey"`
	DestHasKey []bool `json:"destHasKey"`
	Version    string `json:"version"`
	MusicCount int    `json:"musicCount"`
	ImageCount int    `json:"imageCount"`
	DataDir    string `json:"dataDir"`
}

func (s *server) public() publicConfig {
	c := s.st.get()
	hasKey := c.StreamKeyEnc != ""
	c.StreamKeyEnc = ""
	hasAPI := c.APIKeyEnc != ""
	c.APIKeyEnc = ""
	ds := make([]Dest, len(c.Dests))
	dk := make([]bool, len(c.Dests))
	for i, d := range c.Dests {
		dk[i] = d.KeyEnc != ""
		d.KeyEnc = ""
		ds[i] = d
	}
	c.Dests = ds
	return publicConfig{Config: c, HasKey: hasKey, HasAPIKey: hasAPI, DestHasKey: dk, Version: appVersion,
		MusicCount: len(scanFiles(c.MusicDir, audioExt)), ImageCount: len(backgroundImages(c)), DataDir: dataDir()}
}

func (s *server) state(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"engine": s.eng.Snapshot(), "config": s.public()})
}

func (s *server) config(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		writeJSON(w, s.public())
		return
	}
	var in struct {
		Config
		StreamKey string   `json:"streamKey"`
		ClearKey  bool     `json:"clearKey"`
		DestKeys  []string `json:"destKeys"`
		DestClear []bool   `json:"destClear"`
		APIKey    string   `json:"apiKey"`
		ClearAPI  bool     `json:"clearApiKey"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		fail(w, "Špatná data: "+err.Error())
		return
	}
	old := s.st.get()
	c := in.Config
	c.StreamKeyEnc = old.StreamKeyEnc
	if in.ClearKey {
		c.StreamKeyEnc = ""
	}
	if k := strings.TrimSpace(in.StreamKey); k != "" {
		if strings.ContainsAny(k, " /\\") {
			fail(w, "Tohle nevypadá jako klíč streamu. Zkopíruj v YouTube Studiu jen „Klíč streamu“ (bez adresy).")
			return
		}
		enc, err := protect(k)
		if err != nil {
			fail(w, "Klíč se nepodařilo bezpečně uložit: "+err.Error())
			return
		}
		c.StreamKeyEnc = enc
	}
	c.APIKeyEnc = old.APIKeyEnc
	if in.ClearAPI {
		c.APIKeyEnc = ""
	}
	if k := strings.TrimSpace(in.APIKey); k != "" {
		if strings.ContainsAny(k, " /\\") || len(k) < 30 {
			fail(w, "Tohle nevypadá jako klíč API (začíná obvykle AIza…).")
			return
		}
		enc, err := protect(k)
		if err != nil {
			fail(w, "Klíč API se nepodařilo bezpečně uložit: "+err.Error())
			return
		}
		c.APIKeyEnc = enc
	}
	c.Dests = fixDests(c.Dests)
	for i := range c.Dests {
		c.Dests[i].KeyEnc = old.Dests[i].KeyEnc
		if i < len(in.DestClear) && in.DestClear[i] {
			c.Dests[i].KeyEnc = ""
		}
		u := c.Dests[i].URL
		if u != "" && !strings.HasPrefix(u, "rtmp://") && !strings.HasPrefix(u, "rtmps://") {
			fail(w, c.Dests[i].Name+": adresa serveru musí začínat rtmp:// nebo rtmps://")
			return
		}
		if i < len(in.DestKeys) {
			if k := strings.TrimSpace(in.DestKeys[i]); k != "" {
				if strings.ContainsAny(k, " \\") || strings.HasPrefix(k, "rtmp") {
					fail(w, c.Dests[i].Name+": vlož jen klíč streamu, bez adresy serveru.")
					return
				}
				enc, err := protect(k)
				if err != nil {
					fail(w, "Klíč se nepodařilo bezpečně uložit: "+err.Error())
					return
				}
				c.Dests[i].KeyEnc = enc
			}
		}
	}
	for _, p := range []string{c.MusicDir, c.ImagesDir, c.JingleDir} {
		if p != "" {
			if st, err := os.Stat(p); err != nil || !st.IsDir() {
				fail(w, "Složka neexistuje: "+p)
				return
			}
		}
	}
	if c.BgVideo != "" {
		if _, err := os.Stat(c.BgVideo); err != nil {
			fail(w, "Video na pozadí neexistuje: "+c.BgVideo)
			return
		}
	}
	if err := s.st.set(c); err != nil {
		fail(w, "Uložení se nepovedlo: "+err.Error())
		return
	}
	if s.eng.Running() {
		s.eng.logf("Nastavení uloženo. Změny vzhledu a hudby se projeví po dalším spuštění, další platformy se přepnou hned.")
		s.eng.SettingsChanged()
	}
	writeJSON(w, s.public())
}

func (s *server) start(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST", http.StatusMethodNotAllowed)
		return
	}
	mode := r.URL.Query().Get("mode")
	if mode != "test" {
		mode = "live"
	}
	if err := s.eng.Start(mode); err != nil {
		fail(w, err.Error())
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *server) pick(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST", http.StatusMethodNotAllowed)
		return
	}
	kind := r.URL.Query().Get("kind")
	title := map[string]string{"music": "Vyber složku s písničkami", "images": "Vyber složku s obrázky na pozadí", "jingles": "Vyber složku s jingly", "video": "Vyber video na pozadí"}[kind]
	k := "folder"
	if kind == "video" {
		k = "video"
	}
	p, err := pick(k, title)
	if err != nil {
		fail(w, err.Error())
		return
	}
	writeJSON(w, map[string]string{"path": p})
}

func (s *server) preview(w http.ResponseWriter, r *http.Request) {
	s.prevMu.Lock()
	defer s.prevMu.Unlock()
	out := filepath.Join(dataDir(), "nahled.png")
	if err := renderPreview(s.st.get(), out); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	http.ServeFile(w, r, out)
}

func (s *server) open(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST", http.StatusMethodNotAllowed)
		return
	}
	switch r.URL.Query().Get("what") {
	case "data":
		openPath(dataDir())
	case "test":
		p := filepath.Join(dataDir(), "zkusebni-video.mp4")
		if _, err := os.Stat(p); err != nil {
			fail(w, "Zkušební video zatím neexistuje.")
			return
		}
		openPath(p)
	case "studio":
		openPath("https://studio.youtube.com/channel/UC/livestreaming/stream")
	default:
		fail(w, fmt.Sprint("neznámé"))
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

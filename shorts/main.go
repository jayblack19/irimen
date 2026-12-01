// Gypsi Vibe Shorts: one click turns an episode or a song video into 3–4
// vertical Shorts with animated captions, a hook and subtitles cs/sk/en/hu.
// The control panel is a small web page served on this computer only.
// Nothing is uploaded anywhere: the Shorts are saved next to the video.
package main

import (
	"embed"
	"encoding/json"
	"flag"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

//go:embed web
var webFS embed.FS

type server struct {
	st   *store
	mk   *Maker
	quit chan struct{}
}

func main() {
	noBrowser := flag.Bool("no-browser", false, "neotevírat okno aplikace")
	video := flag.String("video", "", "rovnou vyrobit Shorts z tohoto videa")
	flag.Parse()
	if *video == "" && flag.NArg() > 0 {
		*video = flag.Arg(0) // "Otevřít v programu" / drag & drop on the icon
	}

	url := "http://" + listenAddr + "/"
	ln, err := net.Listen("tcp", listenAddr)
	if err != nil {
		if *video != "" {
			http.Post(url+"api/make?video="+urlq(*video), "application/json", strings.NewReader("{}"))
		}
		openPath(url)
		return
	}
	killChildrenWithApp()
	s := &server{st: loadStore(), mk: &Maker{}, quit: make(chan struct{})}

	mux := http.NewServeMux()
	sub, _ := fs.Sub(webFS, "web")
	mux.Handle("/", http.FileServer(http.FS(sub)))
	mux.HandleFunc("/api/state", s.state)
	mux.HandleFunc("/api/settings", s.settings)
	mux.HandleFunc("/api/info", s.info)
	mux.HandleFunc("/api/pick", s.pick)
	mux.HandleFunc("/api/make", s.make)
	mux.HandleFunc("/api/cancel", s.post(func() { s.mk.Cancel() }))
	mux.HandleFunc("/api/rerender", s.rerender)
	mux.HandleFunc("/api/open", s.open)
	mux.HandleFunc("/media", s.media)
	mux.HandleFunc("/api/quit", s.post(func() { go func() { time.Sleep(300 * time.Millisecond); close(s.quit) }() }))

	srv := &http.Server{Handler: guard(mux)}
	go srv.Serve(ln)

	if *video != "" {
		if err := s.mk.Start(*video, s.st.get()); err == nil {
			c := s.st.get()
			c.LastVideo = *video
			s.st.set(c)
		}
	}
	if !*noBrowser {
		openPath(url)
	}
	<-s.quit
	s.mk.Cancel()
	srv.Close()
}

func urlq(s string) string {
	r := strings.NewReplacer("%", "%25", " ", "%20", "&", "%26", "#", "%23", "+", "%2B", "?", "%3F")
	return r.Replace(s)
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

func isPost(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodPost {
		http.Error(w, "POST", http.StatusMethodNotAllowed)
		return false
	}
	return true
}

func (s *server) post(f func()) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !isPost(w, r) {
			return
		}
		f()
		writeJSON(w, map[string]bool{"ok": true})
	}
}

func (s *server) state(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"job": s.mk.Snapshot(), "settings": s.st.get(), "version": appVersion})
}

func (s *server) settings(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		writeJSON(w, s.st.get())
		return
	}
	var c Settings
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		fail(w, "Špatná data: "+err.Error())
		return
	}
	if c.LastVideo == "" {
		c.LastVideo = s.st.get().LastVideo
	}
	if err := s.st.set(c); err != nil {
		fail(w, "Uložení se nepovedlo: "+err.Error())
		return
	}
	writeJSON(w, s.st.get())
}

// info: what the app found for a video before making anything.
func (s *server) info(w http.ResponseWriter, r *http.Request) {
	v := strings.Trim(strings.TrimSpace(r.URL.Query().Get("video")), `"`)
	fi, err := os.Stat(v)
	if err != nil || fi.IsDir() {
		fail(w, "Video nenalezeno.")
		return
	}
	pr, err := probe(r.Context(), v)
	if err != nil {
		fail(w, err.Error())
		return
	}
	subs := map[string]string{}
	for l, p := range findSubtitles(v) {
		subs[l] = filepath.Base(p)
	}
	writeJSON(w, map[string]any{"duration": pr.Duration, "w": pr.W, "h": pr.H, "subs": subs,
		"episode": episodeNumber(v), "name": prettyName(strings.TrimSuffix(filepath.Base(v), filepath.Ext(v)))})
}

func (s *server) pick(w http.ResponseWriter, r *http.Request) {
	if !isPost(w, r) {
		return
	}
	start := filepath.Dir(s.st.get().LastVideo)
	p, err := pickVideo("Vyber díl nebo klip, ze kterého udělám Shorts", start)
	if err != nil {
		fail(w, err.Error())
		return
	}
	writeJSON(w, map[string]string{"path": p})
}

func (s *server) make(w http.ResponseWriter, r *http.Request) {
	if !isPost(w, r) {
		return
	}
	var in struct {
		Video    string    `json:"video"`
		Settings *Settings `json:"settings"`
	}
	json.NewDecoder(r.Body).Decode(&in)
	if in.Video == "" {
		in.Video = r.URL.Query().Get("video")
	}
	c := s.st.get()
	if in.Settings != nil {
		c = *in.Settings
	}
	c.LastVideo = strings.Trim(strings.TrimSpace(in.Video), `"`)
	s.st.set(c)
	if err := s.mk.Start(c.LastVideo, s.st.get()); err != nil {
		fail(w, err.Error())
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *server) rerender(w http.ResponseWriter, r *http.Request) {
	if !isPost(w, r) {
		return
	}
	var in struct {
		N     int      `json:"n"`
		Hook  *string  `json:"hook"`
		Start *float64 `json:"start"`
		End   *float64 `json:"end"`
		Swap  bool     `json:"swap"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		fail(w, "Špatná data")
		return
	}
	if err := s.mk.Rerender(in.N-1, in.Hook, in.Start, in.End, in.Swap); err != nil {
		fail(w, err.Error())
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *server) shortFile(r *http.Request) (string, bool) {
	n, _ := strconv.Atoi(r.URL.Query().Get("n"))
	st := s.mk.Snapshot()
	if n < 1 || n > len(st.Shorts) {
		return "", false
	}
	return st.Shorts[n-1].File, true
}

func (s *server) media(w http.ResponseWriter, r *http.Request) {
	p, ok := s.shortFile(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "video/mp4")
	http.ServeFile(w, r, p)
}

func (s *server) open(w http.ResponseWriter, r *http.Request) {
	if !isPost(w, r) {
		return
	}
	st := s.mk.Snapshot()
	switch r.URL.Query().Get("what") {
	case "folder":
		if st.OutDir == "" {
			fail(w, "Složka zatím neexistuje.")
			return
		}
		openPath(st.OutDir)
	case "file":
		p, ok := s.shortFile(r)
		if !ok {
			fail(w, "Short nenalezen.")
			return
		}
		selectInExplorer(p)
	case "texts":
		if st.OutDir == "" {
			fail(w, "Zatím nic není.")
			return
		}
		openPath(filepath.Join(st.OutDir, "popisky.txt"))
	default:
		fail(w, "neznámé")
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

package main

import (
	"context"
	"encoding/json"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

var audioExt = map[string]bool{".mp3": true, ".wav": true, ".m4a": true, ".flac": true, ".ogg": true, ".aac": true, ".opus": true, ".wma": true}
var imageExt = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true, ".bmp": true}

type Track struct {
	Path   string `json:"path"`
	Title  string `json:"title"`
	Jingle bool   `json:"jingle"`
}

func scanFiles(dir string, ext map[string]bool) []string {
	var out []string
	if dir == "" {
		return out
	}
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !d.IsDir() && ext[strings.ToLower(filepath.Ext(p))] {
			out = append(out, p)
		}
		return nil
	})
	sort.Strings(out)
	return out
}

type Playlist struct {
	mu          sync.Mutex
	musicDir    string
	jingleDir   string
	jingleEvery int
	shuffle     bool
	queue       []string
	jingles     []string
	last        string
	sinceJingle int
	titles      map[string]string
	rnd         *rand.Rand
	total       int
}

func newPlaylist(c Config) *Playlist {
	return &Playlist{
		musicDir: c.MusicDir, jingleDir: c.JingleDir, jingleEvery: c.JingleEvery,
		shuffle: c.Shuffle, titles: map[string]string{},
		rnd: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// refill rescans the folder, so songs added while the radio runs join the next round.
func (p *Playlist) refill() {
	files := scanFiles(p.musicDir, audioExt)
	p.total = len(files)
	p.jingles = scanFiles(p.jingleDir, audioExt)
	if len(files) == 0 {
		return
	}
	if p.shuffle {
		p.rnd.Shuffle(len(files), func(i, j int) { files[i], files[j] = files[j], files[i] })
		if len(files) > 1 && files[0] == p.last {
			files[0], files[len(files)-1] = files[len(files)-1], files[0]
		}
	}
	p.queue = files
}

func (p *Playlist) Count() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.total == 0 {
		p.refill()
	}
	return p.total
}

func (p *Playlist) Next() *Track {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.jingleEvery > 0 && p.sinceJingle >= p.jingleEvery && len(p.jingles) > 0 {
		p.sinceJingle = 0
		j := p.jingles[p.rnd.Intn(len(p.jingles))]
		return &Track{Path: j, Title: "", Jingle: true}
	}
	for tries := 0; tries < 2; tries++ {
		if len(p.queue) == 0 {
			p.refill()
		}
		for len(p.queue) > 0 {
			f := p.queue[0]
			p.queue = p.queue[1:]
			if _, err := os.Stat(f); err != nil { // removed meanwhile
				continue
			}
			p.last = f
			p.sinceJingle++
			return &Track{Path: f, Title: p.title(f)}
		}
	}
	return nil
}

func (p *Playlist) PeekTitle() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.queue) == 0 {
		p.refill()
	}
	if len(p.queue) == 0 {
		return ""
	}
	return p.title(p.queue[0])
}

var leadingNum = regexp.MustCompile(`^\s*\d{1,3}\s*[-._)]\s*`)

func (p *Playlist) title(path string) string {
	if t, ok := p.titles[path]; ok {
		return t
	}
	t := probeTitle(path)
	if t == "" {
		t = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		t = strings.ReplaceAll(t, "_", " ")
		t = leadingNum.ReplaceAllString(t, "")
		t = strings.Join(strings.Fields(t), " ")
	}
	p.titles[path] = t
	return t
}

func probeTitle(path string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, ffprobePath(), "-v", "quiet", "-show_entries", "format_tags=title,artist", "-of", "json", path)
	hideWindow(cmd)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	var r struct {
		Format struct {
			Tags map[string]string `json:"tags"`
		} `json:"format"`
	}
	if json.Unmarshal(out, &r) != nil {
		return ""
	}
	var title, artist string
	for k, v := range r.Format.Tags {
		switch strings.ToLower(k) {
		case "title":
			title = strings.TrimSpace(v)
		case "artist":
			artist = strings.TrimSpace(v)
		}
	}
	if title == "" {
		return ""
	}
	if artist != "" && !strings.Contains(strings.ToLower(title), strings.ToLower(artist)) {
		return artist + " – " + title
	}
	return title
}

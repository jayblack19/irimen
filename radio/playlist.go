package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	_ "time/tzdata"
)

var audioExt = map[string]bool{".mp3": true, ".wav": true, ".m4a": true, ".flac": true, ".ogg": true, ".aac": true, ".opus": true, ".wma": true}
var imageExt = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true, ".bmp": true}

type Track struct {
	Path   string  `json:"path"`
	Title  string  `json:"title"`
	Jingle bool    `json:"jingle"`
	Style  string  `json:"style"`
	Dur    float64 `json:"dur"`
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
	durs        map[string]float64
	rnd         *rand.Rand
	total       int
	styles      bool
	blockSize   int
	intros      map[string][]string // style key -> intro jingles (subfolder introDirName)
	lastStyle   string
	pending     *Track           // song held back while its style intro plays
	hours       map[int][]string // hour 0-23 -> time-announcement jingles (subfolder hoursDirName)
	lastHour    int
	now         func() time.Time
}

// hoursDirName is the subfolder of the jingle folder with time announcements
// ("Je dvanáct hodin a vítáme vás…"). A file's name starts with its hour (0–23);
// it plays at the first song change after that full hour (Prague time).
const hoursDirName = "cele hodiny"

var pragueLoc = func() *time.Location {
	if l, err := time.LoadLocation("Europe/Prague"); err == nil {
		return l
	}
	return time.Local
}()

func inSubdir(jingleDir, f, name string) bool {
	rel, err := filepath.Rel(jingleDir, f)
	if err != nil {
		return false
	}
	parts := strings.Split(filepath.ToSlash(rel), "/")
	return len(parts) > 1 && strings.EqualFold(strings.TrimSpace(parts[0]), name)
}

// introDirName is the subfolder of the jingle folder with style-block intros
// ("Teď si pustíme sérii čardášů…"). A file belongs to a style when its name
// starts with the style folder's name (or its number, e.g. "2 - …" or "2 Čardáš…").
// These files are never used as random jingles.
const introDirName = "uvody stylu"

func isIntro(jingleDir, f string) bool { return inSubdir(jingleDir, f, introDirName) }

var styleNumOnly = regexp.MustCompile(`^\s*(\d{1,3})`)

// introKey normalizes a style folder name or intro file name to its leading number,
// or to its lowercase label when it has none.
func introKey(s string) string {
	if m := styleNumOnly.FindStringSubmatch(s); m != nil {
		return strings.TrimLeft(m[1], "0")
	}
	return strings.ToLower(styleLabel(s))
}

func newPlaylist(c Config) *Playlist {
	return &Playlist{
		musicDir: c.MusicDir, jingleDir: c.JingleDir, jingleEvery: c.JingleEvery,
		shuffle: c.Shuffle, titles: map[string]string{}, durs: map[string]float64{},
		styles: c.StyleBlocks, blockSize: c.BlockSize,
		rnd:      rand.New(rand.NewSource(time.Now().UnixNano())),
		lastHour: -1, now: time.Now,
	}
}

// refill rescans the folder, so songs added while the radio runs join the next round.
func (p *Playlist) refill() {
	files := scanFiles(p.musicDir, audioExt)
	p.total = len(files)
	p.jingles, p.intros, p.hours = nil, map[string][]string{}, map[int][]string{}
	for _, j := range scanFiles(p.jingleDir, audioExt) {
		if inSubdir(p.jingleDir, j, hoursDirName) {
			if m := styleNumOnly.FindStringSubmatch(filepath.Base(j)); m != nil {
				var h int
				fmt.Sscan(m[1], &h)
				if h >= 0 && h < 24 {
					p.hours[h] = append(p.hours[h], j)
				}
			}
		} else if isIntro(p.jingleDir, j) {
			k := introKey(strings.TrimSuffix(filepath.Base(j), filepath.Ext(j)))
			p.intros[k] = append(p.intros[k], j)
		} else {
			p.jingles = append(p.jingles, j)
		}
	}
	if len(files) == 0 {
		return
	}
	shuffle := func(f []string) {
		if p.shuffle {
			p.rnd.Shuffle(len(f), func(i, j int) { f[i], f[j] = f[j], f[i] })
		}
	}
	if !p.styles {
		shuffle(files)
		p.queue = files
	} else {
		// blocks by style: each first-level subfolder is one style,
		// styles take turns in folder-name order, blockSize songs at a time
		groups := map[string][]string{}
		var names []string
		for _, f := range files {
			s := styleOf(p.musicDir, f)
			if _, ok := groups[s]; !ok {
				names = append(names, s)
			}
			groups[s] = append(groups[s], f)
		}
		sort.Strings(names)
		for _, n := range names {
			shuffle(groups[n])
		}
		bs := p.blockSize
		if bs < 1 {
			bs = 4
		}
		var q []string
		for len(q) < len(files) {
			for _, n := range names {
				g := groups[n]
				k := bs
				if k > len(g) {
					k = len(g)
				}
				q = append(q, g[:k]...)
				groups[n] = g[k:]
			}
		}
		p.queue = q
	}
	if len(p.queue) > 1 && p.queue[0] == p.last {
		p.queue[0], p.queue[1] = p.queue[1], p.queue[0]
	}
}

// styleOf returns the first-level subfolder (the style) of a song, "" for songs in the root.
func styleOf(root, f string) string {
	rel, err := filepath.Rel(root, f)
	if err != nil {
		return ""
	}
	parts := strings.Split(filepath.ToSlash(rel), "/")
	if len(parts) < 2 {
		return ""
	}
	return parts[0]
}

var styleNum = regexp.MustCompile(`^\s*\d{1,3}[\s\-._)]+`)

func styleLabel(s string) string {
	s = styleNum.ReplaceAllString(s, "")
	return strings.TrimSpace(strings.ReplaceAll(s, "_", " "))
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
	if t := p.pending; t != nil {
		p.pending = nil
		return t
	}
	if h := p.now().In(pragueLoc).Hour(); h != p.lastHour {
		first := p.lastHour < 0
		p.lastHour = h
		if hs := p.hours[h]; !first && len(hs) > 0 {
			p.sinceJingle = 0
			return &Track{Path: hs[p.rnd.Intn(len(hs))], Jingle: true}
		}
	}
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
			st := styleOf(p.musicDir, f)
			t := &Track{Path: f, Title: p.title(f), Style: styleLabel(st), Dur: p.durs[f]}
			if p.styles && st != p.lastStyle {
				p.lastStyle = st
				if in := p.intros[introKey(st)]; st != "" && len(in) > 0 {
					p.pending = t
					p.sinceJingle = 1 // the intro counts as this block's jingle; the held song is the first played
					return &Track{Path: in[p.rnd.Intn(len(in))], Jingle: true}
				}
			}
			return t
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
	t, d := probeInfo(path)
	p.durs[path] = d
	if t == "" {
		t = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		t = strings.ReplaceAll(t, "_", " ")
		t = leadingNum.ReplaceAllString(t, "")
		t = strings.Join(strings.Fields(t), " ")
	}
	p.titles[path] = t
	return t
}

func probeInfo(path string) (string, float64) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, ffprobePath(), "-v", "quiet", "-show_entries", "format=duration:format_tags=title,artist", "-of", "json", path)
	hideWindow(cmd)
	out, err := cmd.Output()
	if err != nil {
		return "", 0
	}
	var r struct {
		Format struct {
			Duration string            `json:"duration"`
			Tags     map[string]string `json:"tags"`
		} `json:"format"`
	}
	if json.Unmarshal(out, &r) != nil {
		return "", 0
	}
	var dur float64
	fmt.Sscanf(r.Format.Duration, "%f", &dur)
	var title, artist string
	for k, v := range r.Format.Tags {
		switch strings.ToLower(k) {
		case "title":
			title = strings.TrimSpace(v)
		case "artist":
			artist = strings.TrimSpace(v)
		}
	}
	_ = artist // artist tag from Suno is the account name, so show the title only
	return title, dur
}

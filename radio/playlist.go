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
	Note   string  `json:"note,omitempty"` // replaces the "Další:" line while it plays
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
	programs    []*Program
	progLoaded  time.Time
	progQueue   []string
	playedTimed map[string]bool
	// live chat features
	requests    []*Track // songs wished in the chat, played next
	extra       []string // jingles to play after the current song (thanks for a Super Chat)
	thanks      []string // subfolder thanksDirName
	forceStyle  string   // style folder chosen by a chat vote for the next block
	blockEnding bool     // the song now playing is the last of its block
	// premieres of unreleased songs (subfolder novinkyDirName)
	nov       *novinky
	novPos    map[string]int // next song per novinky group (kept across rescans)
	novTurn   int
	playedNov map[string]bool
	// premiere announcements (announceDirName) and one-off items (timedDirName)
	ann         []stamped
	timed       []stamped
	playedAt    map[string]bool
	stampLoaded time.Time
}

// thanksDirName holds spoken thanks ("Děkujeme za Superchat!"), played after
// the current song when a Super Chat, Super Sticker or membership arrives.
const thanksDirName = "podekovani"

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
		lastHour: -1, now: time.Now, playedTimed: map[string]bool{}, playedNov: map[string]bool{}, novPos: map[string]int{}, playedAt: map[string]bool{},
	}
}

// refill rescans the folder, so songs added while the radio runs join the next round.
func (p *Playlist) refill() {
	files := scanFiles(p.musicDir, audioExt)
	p.total = len(files)
	p.jingles, p.intros, p.hours, p.thanks = nil, map[string][]string{}, map[int][]string{}, nil
	p.nov = loadNovinky(p.jingleDir)
	for _, j := range scanFiles(p.jingleDir, audioExt) {
		if inSubdir(p.jingleDir, j, specialDirName) || inSubdir(p.jingleDir, j, novinkyDirName) {
			continue // special programs and premieres are handled separately
		} else if inSubdir(p.jingleDir, j, announceDirName) || inSubdir(p.jingleDir, j, timedDirName) {
			continue // see ohlaseni.go
		} else if inSubdir(p.jingleDir, j, thanksDirName) {
			p.thanks = append(p.thanks, j)
		} else if inSubdir(p.jingleDir, j, hoursDirName) {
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
	p.loadStamped()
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
	if len(p.extra) > 0 {
		j := p.extra[0]
		p.extra = p.extra[1:]
		return &Track{Path: j, Jingle: true}
	}
	if len(p.requests) > 0 {
		t := p.requests[0]
		p.requests = p.requests[1:]
		if _, err := os.Stat(t.Path); err == nil {
			p.last = t.Path
			return t
		}
	}
	if pr := p.activeProgram(); pr != nil {
		if t := p.nextInProgram(pr); t != nil {
			return t
		}
	}
	if p.nov == nil && p.total == 0 {
		p.refill()
	}
	if p.now().Sub(p.stampLoaded) > 10*time.Minute {
		p.loadStamped() // new announcements count without waiting for the next round
	}
	if f := p.dueTimed(); f != "" {
		p.sinceJingle = 0
		return &Track{Path: f, Jingle: true}
	}
	if key := p.dueNovinka(); key != "" {
		if t := p.nextNovinka(key); t != nil {
			return t
		}
	}
	if h := p.now().In(pragueLoc).Hour(); h != p.lastHour {
		first := p.lastHour < 0
		p.lastHour = h
		if !first {
			ann := p.dueAnnouncement()
			if hs := p.hours[h]; len(hs) > 0 {
				if ann != "" {
					p.extra = append(p.extra, ann) // right after the time call
				}
				p.sinceJingle = 0
				return &Track{Path: hs[p.rnd.Intn(len(hs))], Jingle: true}
			}
			if ann != "" {
				p.sinceJingle = 0
				return &Track{Path: ann, Jingle: true}
			}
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
			if p.styles && p.forceStyle != "" && styleOf(p.musicDir, p.queue[0]) != p.lastStyle {
				p.pullStyle(p.forceStyle)
				p.forceStyle = ""
			}
			f := p.queue[0]
			p.queue = p.queue[1:]
			if _, err := os.Stat(f); err != nil { // removed meanwhile
				continue
			}
			p.last = f
			p.sinceJingle++
			st := styleOf(p.musicDir, f)
			p.blockEnding = p.styles && len(p.queue) > 0 && styleOf(p.musicDir, p.queue[0]) != st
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
	if len(p.requests) > 0 {
		return p.requests[0].Title + " (přání z chatu)"
	}
	if pr := p.activeProgram(); pr != nil {
		if len(p.progQueue) > 0 {
			return p.title(p.progQueue[0])
		}
		return ""
	}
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

// activeProgram returns the special program running now (programs are re-read
// at most once a minute, so a program prepared while the radio runs is picked up).
func (p *Playlist) activeProgram() *Program {
	now := p.now()
	if p.progLoaded.IsZero() || now.Sub(p.progLoaded) > time.Minute || now.Before(p.progLoaded) {
		p.programs = loadPrograms(p.jingleDir)
		p.progLoaded = now
	}
	for _, pr := range p.programs {
		if pr.active(now) {
			return pr
		}
	}
	p.progQueue = nil
	return nil
}

func (p *Playlist) nextInProgram(pr *Program) *Track {
	now := p.now()
	p.lastHour = now.In(pragueLoc).Hour() // no hour announcements during the program
	// a timed announcement that is due (only the latest one if several were missed)
	var due *timedJingle
	for i := range pr.Timed {
		tj := &pr.Timed[i]
		key := tj.Path + "@" + tj.At.String()
		if tj.At.After(now) || p.playedTimed[key] {
			continue
		}
		p.playedTimed[key] = true
		due = tj
	}
	if due != nil {
		p.sinceJingle = 0
		return &Track{Path: due.Path, Jingle: true}
	}
	if p.jingleEvery > 0 && p.sinceJingle >= p.jingleEvery {
		js := pr.Jingles
		if len(js) == 0 {
			js = p.jingles
		}
		if len(js) > 0 {
			p.sinceJingle = 0
			return &Track{Path: js[p.rnd.Intn(len(js))], Jingle: true}
		}
	}
	for tries := 0; tries < 2; tries++ {
		if len(p.progQueue) == 0 {
			var q []string
			for _, f := range scanFiles(p.musicDir, audioExt) {
				if pr.allows(styleOf(p.musicDir, f)) {
					q = append(q, f)
				}
			}
			p.rnd.Shuffle(len(q), func(i, j int) { q[i], q[j] = q[j], q[i] })
			if len(q) > 1 && q[0] == p.last {
				q[0], q[len(q)-1] = q[len(q)-1], q[0]
			}
			p.progQueue = q
		}
		for len(p.progQueue) > 0 {
			f := p.progQueue[0]
			p.progQueue = p.progQueue[1:]
			if _, err := os.Stat(f); err != nil {
				continue
			}
			p.last = f
			p.sinceJingle++
			st := styleOf(p.musicDir, f)
			p.lastStyle = "" // after the program the next block starts with its intro
			return &Track{Path: f, Title: p.title(f), Style: styleLabel(st), Dur: p.durs[f]}
		}
	}
	return nil // no songs for this program: fall back to the normal order
}

// NextExact returns the earliest exact-time jingle after t, if any.
func (p *Playlist) NextExact(t time.Time) *timedJingle {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.activeProgram() // keeps the program list fresh
	var best *timedJingle
	for _, pr := range p.programs {
		for i := range pr.Exact {
			ex := pr.Exact[i]
			if ex.At.After(t) && (best == nil || ex.At.Before(best.At)) {
				best = &ex
			}
		}
	}
	return best
}

// pullStyle moves up to blockSize songs of a style to the front of the queue.
func (p *Playlist) pullStyle(style string) {
	bs := p.blockSize
	if bs < 1 {
		bs = 4
	}
	var picked, rest []string
	for _, f := range p.queue {
		if len(picked) < bs && styleOf(p.musicDir, f) == style {
			picked = append(picked, f)
		} else {
			rest = append(rest, f)
		}
	}
	if len(picked) < bs { // not enough left in this round: take any of that style
		for _, f := range scanFiles(filepath.Join(p.musicDir, style), audioExt) {
			if len(picked) >= bs {
				break
			}
			dup := false
			for _, x := range picked {
				dup = dup || x == f
			}
			if !dup && f != p.last {
				picked = append(picked, f)
			}
		}
	}
	p.queue = append(picked, rest...)
}

// Styles lists the style folders (for chat votes).
func (p *Playlist) Styles() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	seen := map[string]bool{}
	var out []string
	for _, f := range scanFiles(p.musicDir, audioExt) {
		if st := styleOf(p.musicDir, f); st != "" && !seen[st] {
			seen[st] = true
			out = append(out, st)
		}
	}
	sort.Strings(out)
	return out
}

// VoteInfo reports whether the song now playing ends its block, and the
// style that is playing (no votes during special programs).
func (p *Playlist) VoteInfo() (ending bool, current string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.styles || p.activeProgram() != nil {
		return false, ""
	}
	return p.blockEnding, p.lastStyle
}

// SetForceStyle makes the next block play this style ("" = normal order).
func (p *Playlist) SetForceStyle(style string) {
	p.mu.Lock()
	p.forceStyle = style
	p.mu.Unlock()
}

// Thank queues a spoken thanks to play after the current song.
func (p *Playlist) Thank() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.thanks) == 0 {
		p.refill()
	}
	if len(p.thanks) == 0 || len(p.extra) > 0 {
		return false
	}
	p.extra = append(p.extra, p.thanks[p.rnd.Intn(len(p.thanks))])
	return true
}

var reNotWord = regexp.MustCompile(`[^a-z0-9 ]+`)

func normTitle(s string) string {
	return strings.Join(strings.Fields(reNotWord.ReplaceAllString(fold(s), " ")), " ")
}

// Request finds a wished song in the library and queues it. It returns the
// title found, or (when nothing matches) a suggestion of one of our songs.
// queued=false with a title means it is already waiting or the queue is full.
func (p *Playlist) Request(query string, front bool) (title string, found, queued bool, suggest string) {
	files := scanFiles(p.musicDir, audioExt)
	q := normTitle(query)
	if q == "" || len(files) == 0 {
		return "", false, false, ""
	}
	qw := strings.Fields(q)
	best, bestScore := "", 0.0
	var all []string
	for _, f := range files {
		p.mu.Lock()
		t := p.title(f)
		p.mu.Unlock()
		all = append(all, f)
		n := normTitle(t)
		score := 0.0
		switch {
		case n == q:
			score = 3
		case strings.Contains(n, q) && len(q) >= 4:
			score = 2 + float64(len(q))/float64(len(n)+1)
		case strings.Contains(q, n) && len(n) >= 4:
			score = 1.8
		default:
			hit := 0
			for _, w := range qw {
				if len(w) >= 3 && strings.Contains(" "+n+" ", " "+w) {
					hit++
				}
			}
			if hit > 0 {
				score = float64(hit) / float64(len(qw)) * 1.5
			}
		}
		if score > bestScore {
			best, bestScore = f, score
		}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if bestScore < 1 {
		s := all[p.rnd.Intn(len(all))]
		return "", false, false, p.title(s)
	}
	title = p.title(best)
	for _, r := range p.requests {
		if r.Path == best {
			return title, true, false, ""
		}
	}
	if len(p.requests) >= 3 && !front {
		return title, true, false, ""
	}
	st := styleOf(p.musicDir, best)
	t := &Track{Path: best, Title: title, Style: styleLabel(st), Dur: p.durs[best]}
	if front {
		p.requests = append([]*Track{t}, p.requests...)
	} else {
		p.requests = append(p.requests, t)
	}
	return title, true, true, ""
}

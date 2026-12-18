package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// novinkyDirName is the subfolder of the jingle folder with featured new songs.
// Every day at the times in casy.txt (Prague time, "HH:MM" one per line;
// default 12:00, 15:30, 18:30) the radio plays, at the first song change after
// that time, one intro jingle and then one featured song. A time is skipped
// when the radio was off for over an hour after it.
//
// Two groups take turns (released songs first):
//   - novinky\pisne: songs not released yet. Intros are the audio files in
//     novinky itself ("exkluzivně jen u nás, brzy na YouTube").
//   - novinky\nove na youtube\pisne: songs that just came out on YouTube.
//     Intros are the audio files in "nove na youtube" itself ("právě vyšla,
//     pusťte si ji kdykoliv na YouTube Gypsi Vibe"). A file name may start with
//     the release date "RRRR-MM-DD "; such a song is featured for 7 days from
//     that date and then skipped automatically.
const novinkyDirName = "novinky"

// releasedDirName is the subfolder of novinky with songs just released on YouTube.
const releasedDirName = "nove na youtube"

const releasedDays = 7

var defaultNovinkyTimes = []string{"12:00", "15:30", "18:30"}

var releaseDate = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})[ _]`)

type novGroup struct {
	intros []string
	songs  []string
	label  string // shown after "TEĎ HRAJE •"
	note   string // shown in place of "Další: …"
}

type novinky struct {
	groups []*novGroup
	times  [][2]int
}

func findDir(parent, name string) string {
	top, _ := os.ReadDir(parent)
	want := foldName(name)
	for _, d := range top {
		if d.IsDir() && foldName(d.Name()) == want {
			return filepath.Join(parent, d.Name())
		}
	}
	return ""
}

// foldName compares folder names without case, accents and extra spaces.
func foldName(s string) string {
	r := strings.NewReplacer("é", "e", "É", "e", "á", "a", "Á", "a", "í", "i", "ý", "y", "ú", "u", "ů", "u", "ě", "e", "š", "s", "č", "c", "ř", "r", "ž", "z")
	return strings.Join(strings.Fields(strings.ToLower(r.Replace(s))), " ")
}

func loadNovinky(jingleDir string) *novinky {
	if jingleDir == "" {
		return nil
	}
	root := findDir(jingleDir, novinkyDirName)
	if root == "" {
		return nil
	}
	rel := findDir(root, releasedDirName)
	pre := &novGroup{label: "Exkluzivně jen u nás", note: "Exkluzivně jako první v našem rádiu – brzy na YouTube Gypsi Vibe"}
	out := &novGroup{label: "Právě vyšlo na YouTube", note: "Pusťte si ji kdykoliv na YouTube Gypsi Vibe"}
	for _, f := range scanFiles(root, audioExt) {
		dir := filepath.Dir(f)
		switch {
		case rel != "" && dir == rel:
			out.intros = append(out.intros, f)
		case rel != "" && strings.HasPrefix(f, rel+string(filepath.Separator)):
			out.songs = append(out.songs, f)
		case dir == root:
			pre.intros = append(pre.intros, f)
		default:
			pre.songs = append(pre.songs, f)
		}
	}
	n := &novinky{}
	for _, g := range []*novGroup{out, pre} {
		if len(g.songs) > 0 {
			n.groups = append(n.groups, g)
		}
	}
	lines := defaultNovinkyTimes
	if b, err := os.ReadFile(filepath.Join(root, "casy.txt")); err == nil {
		lines = strings.Split(strings.ReplaceAll(strings.TrimPrefix(string(b), "\ufeff"), "\r", ""), "\n")
	}
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		var h, m int
		if _, err := fmt.Sscanf(strings.Replace(l, ".", ":", 1), "%d:%d", &h, &m); err == nil && h >= 0 && h < 24 && m >= 0 && m < 60 {
			n.times = append(n.times, [2]int{h, m})
		}
	}
	if len(n.groups) == 0 || len(n.times) == 0 {
		return nil
	}
	return n
}

// featured tells whether a song of the group may play now (released songs only
// for releasedDays from the date at the start of their file name).
func (p *Playlist) featured(f string) bool {
	if _, err := os.Stat(f); err != nil {
		return false
	}
	m := releaseDate.FindStringSubmatch(filepath.Base(f))
	if m == nil {
		return true
	}
	d, err := time.ParseInLocation("2006-01-02", m[1], pragueLoc)
	if err != nil {
		return true
	}
	now := p.now().In(pragueLoc)
	return !now.Before(d) && now.Before(d.AddDate(0, 0, releasedDays))
}

// dueNovinka returns the slot key of a premiere time that is due now and not played yet.
func (p *Playlist) dueNovinka() string {
	if p.nov == nil {
		return ""
	}
	now := p.now().In(pragueLoc)
	for _, t := range p.nov.times {
		at := time.Date(now.Year(), now.Month(), now.Day(), t[0], t[1], 0, 0, pragueLoc)
		key := at.Format("2006-01-02 15:04")
		if now.Before(at) || now.Sub(at) > time.Hour || p.playedNov[key] {
			continue
		}
		return key
	}
	return ""
}

// nextNovinka plays the slot: intro jingle first, the song held as pending.
// The groups take turns; a group with nothing to play now gives its turn away.
func (p *Playlist) nextNovinka(key string) *Track {
	p.playedNov[key] = true
	n := p.nov
	for k := 0; k < len(n.groups); k++ {
		g := n.groups[(p.novTurn+k)%len(n.groups)]
		for i := 0; i < len(g.songs); i++ {
			f := g.songs[p.novPos[g.label]%len(g.songs)]
			p.novPos[g.label]++
			if !p.featured(f) {
				continue
			}
			p.novTurn = (p.novTurn + k + 1) % len(n.groups)
			p.last = f
			t := &Track{Path: f, Title: p.title(f), Style: g.label, Note: g.note, Dur: p.durs[f]}
			if len(g.intros) > 0 {
				p.pending = t
				p.sinceJingle = 1
				return &Track{Path: g.intros[p.rnd.Intn(len(g.intros))], Jingle: true}
			}
			return t
		}
	}
	return nil
}

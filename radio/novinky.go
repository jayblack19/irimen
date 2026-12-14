package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// novinkyDirName is the subfolder of the jingle folder with songs that are not
// released yet ("novinky před oficiálním vydáním"). Every day at the times in
// casy.txt (Prague time, "HH:MM" one per line; default 12:00, 15:30, 18:30)
// the radio plays, at the first song change after that time, one intro jingle
// from the folder itself, then the next song from its subfolder "pisne"
// (taking turns). A time is skipped when the radio was off for over an hour after it.
const novinkyDirName = "novinky"

var defaultNovinkyTimes = []string{"12:00", "15:30", "18:30"}

type novinky struct {
	intros []string
	songs  []string
	times  [][2]int
}

func loadNovinky(jingleDir string) *novinky {
	if jingleDir == "" {
		return nil
	}
	var root string
	top, _ := os.ReadDir(jingleDir)
	for _, d := range top {
		if d.IsDir() && strings.EqualFold(strings.TrimSpace(d.Name()), novinkyDirName) {
			root = filepath.Join(jingleDir, d.Name())
		}
	}
	if root == "" {
		return nil
	}
	n := &novinky{}
	for _, f := range scanFiles(root, audioExt) {
		if filepath.Dir(f) == root {
			n.intros = append(n.intros, f)
		} else {
			n.songs = append(n.songs, f)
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
	if len(n.songs) == 0 || len(n.times) == 0 {
		return nil
	}
	return n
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

// nextNovinka plays the premiere slot: intro jingle first, the song held as pending.
func (p *Playlist) nextNovinka(key string) *Track {
	p.playedNov[key] = true
	f := p.nov.songs[p.novIdx%len(p.nov.songs)]
	p.novIdx++
	if _, err := os.Stat(f); err != nil {
		return nil
	}
	p.last = f
	t := &Track{Path: f, Title: p.title(f), Style: "Novinka před vydáním", Dur: p.durs[f]}
	if len(p.nov.intros) > 0 {
		p.pending = t
		p.sinceJingle = 1
		return &Track{Path: p.nov.intros[p.rnd.Intn(len(p.nov.intros))], Jingle: true}
	}
	return t
}

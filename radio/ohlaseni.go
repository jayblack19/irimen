package main

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"time"
)

// announceDirName is the subfolder of the jingle folder with announcements of
// upcoming YouTube premieres. A file's name starts with the premiere time,
// "RRRR-MM-DD HH-MM …" (Prague time). In the 3 days before that time the
// radio plays it at every full hour from 8:00 to 22:00, right after the time
// call. When several premieres are near, the closest one plays.
const announceDirName = "ohlaseni premier"

// timedDirName holds one-off items, e.g. the weekly dedications block. A file
// named "RRRR-MM-DD HH-MM …" plays once at the first song change after that
// time; it is skipped when the radio was off for over an hour after it.
const timedDirName = "v urcity cas"

const announceLead = 72 * time.Hour

var announceFirst, announceLast = 8, 22

var stampRe = regexp.MustCompile(`^\s*(\d{4})-(\d{2})-(\d{2})[\s_T]+(\d{1,2})[-.:h]?(\d{2})`)

type stamped struct {
	at   time.Time
	path string
}

func stampOf(f string) (time.Time, bool) {
	m := stampRe.FindStringSubmatch(filepath.Base(f))
	if m == nil {
		return time.Time{}, false
	}
	t, err := time.ParseInLocation("2006-01-02 15:04", m[1]+"-"+m[2]+"-"+m[3]+" "+pad2(m[4])+":"+m[5], pragueLoc)
	return t, err == nil
}

func pad2(s string) string {
	if len(s) == 1 {
		return "0" + s
	}
	return s
}

func stampedFiles(files []string) []stamped {
	var out []stamped
	for _, f := range files {
		if t, ok := stampOf(f); ok {
			out = append(out, stamped{t, f})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].at.Before(out[j].at) })
	return out
}

// dueAnnouncement returns the premiere announcement for this full hour, if any.
func (p *Playlist) dueAnnouncement() string {
	now := p.now().In(pragueLoc)
	if h := now.Hour(); h < announceFirst || h > announceLast {
		return ""
	}
	for _, a := range p.ann { // sorted: the first upcoming one is the closest
		if now.Before(a.at) && a.at.Sub(now) <= announceLead {
			if _, err := os.Stat(a.path); err == nil {
				return a.path
			}
		}
	}
	return ""
}

// dueTimed returns a one-off item whose time has come and that has not played yet.
func (p *Playlist) dueTimed() string {
	now := p.now()
	for _, a := range p.timed {
		key := a.path
		if now.Before(a.at) || now.Sub(a.at) > time.Hour || p.playedAt[key] {
			continue
		}
		p.playedAt[key] = true
		if _, err := os.Stat(a.path); err == nil {
			return a.path
		}
	}
	return ""
}

// loadStamped rescans the announcement and one-off folders.
func (p *Playlist) loadStamped() {
	p.stampLoaded = p.now()
	p.ann, p.timed = nil, nil
	if p.jingleDir == "" {
		return
	}
	top, _ := os.ReadDir(p.jingleDir)
	for _, d := range top {
		if !d.IsDir() {
			continue
		}
		dir := filepath.Join(p.jingleDir, d.Name())
		switch {
		case inSubdir(p.jingleDir, filepath.Join(dir, "x"), announceDirName):
			p.ann = stampedFiles(scanFiles(dir, audioExt))
		case inSubdir(p.jingleDir, filepath.Join(dir, "x"), timedDirName):
			p.timed = stampedFiles(scanFiles(dir, audioExt))
		}
	}
}

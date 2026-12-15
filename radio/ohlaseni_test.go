package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAnnouncementsAndTimed(t *testing.T) {
	d := t.TempDir()
	mk := func(p string) {
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte("x"), 0o644)
	}
	music, jing := filepath.Join(d, "m"), filepath.Join(d, "j")
	for _, n := range []string{"a", "b", "c", "e", "f", "g"} {
		mk(filepath.Join(music, "1 Balady", n+".mp3"))
	}
	mk(filepath.Join(jing, "x jingle.mp3"))
	mk(filepath.Join(jing, "cele hodiny", "12 - poledne.mp3"))
	mk(filepath.Join(jing, "cele hodiny", "13 - jedna.mp3"))
	mk(filepath.Join(jing, "cele hodiny", "23 - noc.mp3"))
	mk(filepath.Join(jing, "Ohlaseni premier", "2026-12-30 18-00 Na som korkoro.mp3"))
	mk(filepath.Join(jing, "Ohlaseni premier", "2027-01-02 18-00 Po otcovi hlas.mp3"))
	mk(filepath.Join(jing, "v urcity cas", "2026-12-27 19-00 Venovani.mp3"))

	p := newPlaylist(Config{MusicDir: music, JingleDir: jing, JingleEvery: 0, StyleBlocks: true, BlockSize: 4})
	now := time.Date(2026, 12, 26, 12, 30, 0, 0, pragueLoc) // 4 days before: nothing
	p.now = func() time.Time { return now }
	p.Next()
	now = time.Date(2026, 12, 26, 13, 1, 0, 0, pragueLoc)
	if tr := p.Next(); filepath.Base(tr.Path) != "13 - jedna.mp3" {
		t.Fatalf("expected hour call, got %+v", tr)
	}
	if tr := p.Next(); tr.Jingle {
		t.Fatalf("announcement too early: %+v", tr)
	}
	now = time.Date(2026, 12, 28, 12, 0, 30, 0, pragueLoc) // inside 3 days
	if tr := p.Next(); filepath.Base(tr.Path) != "12 - poledne.mp3" {
		t.Fatalf("expected hour call, got %+v", tr)
	}
	if tr := p.Next(); filepath.Base(tr.Path) != "2026-12-30 18-00 Na som korkoro.mp3" {
		t.Fatalf("expected announcement after the hour call, got %+v", tr)
	}
	if tr := p.Next(); tr.Jingle {
		t.Fatalf("announcement twice in an hour: %+v", tr)
	}
	now = time.Date(2026, 12, 28, 23, 0, 30, 0, pragueLoc) // night: no announcement
	p.Next()
	if tr := p.Next(); tr.Jingle {
		t.Fatalf("announcement at night: %+v", tr)
	}
	now = time.Date(2026, 12, 30, 18, 0, 30, 0, pragueLoc) // premiere started: next one is 2. 1. (inside 72 h)
	p.lastHour = 17
	if tr := p.Next(); filepath.Base(tr.Path) != "2027-01-02 18-00 Po otcovi hlas.mp3" {
		t.Fatalf("expected next premiere announcement, got %+v", tr)
	}
	// one-off item
	now = time.Date(2026, 12, 27, 18, 59, 0, 0, pragueLoc)
	p.lastHour = 18
	if tr := p.Next(); tr.Jingle {
		t.Fatalf("one-off too early: %+v", tr)
	}
	now = time.Date(2026, 12, 27, 19, 2, 0, 0, pragueLoc)
	p.lastHour = 19
	if tr := p.Next(); filepath.Base(tr.Path) != "2026-12-27 19-00 Venovani.mp3" {
		t.Fatalf("expected one-off, got %+v", tr)
	}
	if tr := p.Next(); tr.Jingle {
		t.Fatalf("one-off played twice: %+v", tr)
	}
	for i := 0; i < 20; i++ { // never a random jingle
		p.jingleEvery = 1
		if tr := p.Next(); inSubdir(jing, tr.Path, announceDirName) || inSubdir(jing, tr.Path, timedDirName) {
			t.Fatalf("stamped file used as random jingle: %s", tr.Path)
		}
	}
}

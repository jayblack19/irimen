package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNovinky(t *testing.T) {
	d := t.TempDir()
	mk := func(p string) {
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte("x"), 0o644)
	}
	music, jing := filepath.Join(d, "m"), filepath.Join(d, "j")
	mk(filepath.Join(music, "1 Romské balady", "a.mp3"))
	mk(filepath.Join(music, "2 Čardáš", "c.mp3"))
	mk(filepath.Join(jing, "x jingle.mp3"))
	nd := filepath.Join(jing, "Novinky")
	mk(filepath.Join(nd, "uvod novinka.mp3"))
	mk(filepath.Join(nd, "pisne", "Av pale.mp3"))
	mk(filepath.Join(nd, "pisne", "Duj phrala.mp3"))
	os.WriteFile(filepath.Join(nd, "casy.txt"), []byte("\ufeff12:00\r\n18:30\r\n"), 0o644)

	p := newPlaylist(Config{MusicDir: music, JingleDir: jing, JingleEvery: 0, StyleBlocks: true, BlockSize: 4})
	now := time.Date(2026, 12, 15, 11, 50, 0, 0, pragueLoc)
	p.now = func() time.Time { return now }
	for i := 0; i < 3; i++ {
		if tr := p.Next(); inSubdir(jing, tr.Path, novinkyDirName) {
			t.Fatalf("novinka before its time: %s", tr.Path)
		}
	}
	now = time.Date(2026, 12, 15, 12, 3, 0, 0, pragueLoc)
	if tr := p.Next(); !tr.Jingle || filepath.Base(tr.Path) != "uvod novinka.mp3" {
		t.Fatalf("expected intro, got %+v", tr)
	}
	tr := p.Next()
	if tr.Jingle || filepath.Base(tr.Path) != "Av pale.mp3" || tr.Style != "Exkluzivně jen u nás" {
		t.Fatalf("expected first novinka, got %+v", tr)
	}
	for i := 0; i < 3; i++ {
		if tr := p.Next(); inSubdir(jing, tr.Path, novinkyDirName) {
			t.Fatalf("novinka played twice in one slot: %s", tr.Path)
		}
	}
	now = time.Date(2026, 12, 15, 18, 31, 0, 0, pragueLoc)
	p.Next()
	if tr := p.Next(); filepath.Base(tr.Path) != "Duj phrala.mp3" {
		t.Fatalf("expected second novinka, got %+v", tr)
	}
	// a slot missed by more than an hour is skipped
	now = time.Date(2026, 12, 16, 13, 30, 0, 0, pragueLoc)
	if tr := p.Next(); inSubdir(jing, tr.Path, novinkyDirName) {
		t.Fatalf("stale slot played: %s", tr.Path)
	}
	// random jingles never come from the novinky folder
	for _, j := range p.jingles {
		if inSubdir(jing, j, novinkyDirName) {
			t.Fatalf("novinky file used as random jingle: %s", j)
		}
	}
}

func TestNovinkyReleased(t *testing.T) {
	d := t.TempDir()
	mk := func(p string) {
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte("x"), 0o644)
	}
	music, jing := filepath.Join(d, "m"), filepath.Join(d, "j")
	mk(filepath.Join(music, "1 Romské balady", "a.mp3"))
	mk(filepath.Join(jing, "x jingle.mp3"))
	nd := filepath.Join(jing, "novinky")
	mk(filepath.Join(nd, "uvod exkluzivne.mp3"))
	mk(filepath.Join(nd, "pisne", "Na som korkoro.mp3"))
	rd := filepath.Join(nd, "Nové na YouTube")
	mk(filepath.Join(rd, "uvod vyslo.mp3"))
	mk(filepath.Join(rd, "pisne", "2026-12-17 Po otcovi hlas.mp3"))
	mk(filepath.Join(rd, "pisne", "2026-12-01 Stara.mp3"))
	os.WriteFile(filepath.Join(nd, "casy.txt"), []byte("12:00\n15:30\n18:30\n"), 0o644)

	p := newPlaylist(Config{MusicDir: music, JingleDir: jing, JingleEvery: 0, StyleBlocks: true, BlockSize: 4})
	now := time.Date(2026, 12, 18, 12, 0, 30, 0, pragueLoc)
	p.now = func() time.Time { return now }
	slot := func() (string, string, string) {
		for i := 0; i < 5; i++ {
			tr := p.Next()
			if tr.Jingle && inSubdir(jing, tr.Path, novinkyDirName) {
				intro := filepath.Base(tr.Path)
				s := p.Next()
				return intro, filepath.Base(s.Path), s.Note
			}
		}
		return "", "", ""
	}
	intro, song, note := slot()
	if intro != "uvod vyslo.mp3" || song != "2026-12-17 Po otcovi hlas.mp3" || note == "" {
		t.Fatalf("released slot: %q %q %q", intro, song, note)
	}
	now = time.Date(2026, 12, 18, 15, 30, 30, 0, pragueLoc)
	intro, song, _ = slot()
	if intro != "uvod exkluzivne.mp3" || song != "Na som korkoro.mp3" {
		t.Fatalf("pre-release slot: %q %q", intro, song)
	}
	// after 7 days the released song is skipped and the turn goes to pre-release
	p.playedNov = map[string]bool{}
	now = time.Date(2026, 12, 24, 12, 0, 30, 0, pragueLoc)
	if _, song, _ = slot(); song != "Na som korkoro.mp3" {
		t.Fatalf("expired release still featured: %q", song)
	}
	for _, j := range p.jingles {
		if inSubdir(jing, j, novinkyDirName) {
			t.Fatalf("novinky file used as random jingle: %s", j)
		}
	}
}

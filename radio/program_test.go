package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSpecialProgram(t *testing.T) {
	d := t.TempDir()
	mk := func(p string) {
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte("x"), 0o644)
	}
	music, jing := filepath.Join(d, "m"), filepath.Join(d, "j")
	mk(filepath.Join(music, "1 Romské balady", "a.mp3"))
	mk(filepath.Join(music, "2 Čardáš", "c.mp3"))
	mk(filepath.Join(music, "2 Čardáš", "d.mp3"))
	mk(filepath.Join(jing, "x jingle.mp3"))
	pd := filepath.Join(jing, "Specialni program", "2026-12-31 2000-0030 Silvestr")
	mk(filepath.Join(pd, "silvestr jingle.mp3"))
	mk(filepath.Join(pd, "2300 - Hodina do pulnoci.mp3"))
	mk(filepath.Join(pd, "PRESNE 235950 - Odpocet.mp3"))
	os.WriteFile(filepath.Join(pd, "styles.txt"), []byte("\ufeff2\r\n"), 0o644)

	p := newPlaylist(Config{MusicDir: music, JingleDir: jing, JingleEvery: 2, StyleBlocks: true, BlockSize: 4})
	now := time.Date(2026, 12, 31, 22, 50, 0, 0, pragueLoc)
	p.now = func() time.Time { return now }
	for i := 0; i < 12; i++ {
		tr := p.Next()
		if tr.Jingle {
			if filepath.Base(tr.Path) != "silvestr jingle.mp3" {
				t.Fatalf("wrong jingle in program: %s", tr.Path)
			}
			continue
		}
		if tr.Style != "Čardáš" {
			t.Fatalf("non-čardáš song in program: %s", tr.Path)
		}
	}
	now = time.Date(2026, 12, 31, 23, 1, 0, 0, pragueLoc)
	if tr := p.Next(); filepath.Base(tr.Path) != "2300 - Hodina do pulnoci.mp3" {
		t.Fatalf("want 23:00 announcement, got %s", tr.Path)
	}
	if tr := p.Next(); filepath.Base(tr.Path) == "2300 - Hodina do pulnoci.mp3" {
		t.Fatal("timed announcement must play once")
	}
	ex := p.NextExact(now)
	if ex == nil || !ex.At.Equal(time.Date(2026, 12, 31, 23, 59, 50, 0, pragueLoc)) || !isCountdown(ex.Path) {
		t.Fatalf("exact event wrong: %+v", ex)
	}
	if p.NextExact(ex.At) != nil {
		t.Fatal("only one exact event expected")
	}
	// after the program everything is back to normal
	now = time.Date(2027, 1, 1, 0, 31, 0, 0, pragueLoc)
	if p.activeProgram() != nil {
		t.Fatal("program should be over at 0:31")
	}
	for _, j := range p.jingles {
		if filepath.Base(j) != "x jingle.mp3" {
			t.Fatalf("program file leaked into normal jingles: %s", j)
		}
	}
}

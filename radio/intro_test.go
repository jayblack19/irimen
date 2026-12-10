package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStyleIntros(t *testing.T) {
	d := t.TempDir()
	mk := func(p string) {
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte("x"), 0o644)
	}
	music, jing := filepath.Join(d, "m"), filepath.Join(d, "j")
	for _, f := range []string{"1 Romské balady/a.mp3", "1 Romské balady/b.mp3", "2 Čardáš/c.mp3", "2 Čardáš/d.mp3"} {
		mk(filepath.Join(music, f))
	}
	mk(filepath.Join(jing, "01 jingle.mp3"))
	mk(filepath.Join(jing, "Uvody stylu", "2 - Teď čardáše.mp3"))
	p := newPlaylist(Config{MusicDir: music, JingleDir: jing, JingleEvery: 0, StyleBlocks: true, BlockSize: 2})
	var seq []string
	for i := 0; i < 5; i++ {
		tr := p.Next()
		seq = append(seq, filepath.Base(tr.Path))
	}
	// balady block (no intro), then čardáš intro, then 2 čardáše
	if seq[2] != "2 - Teď čardáše.mp3" || filepath.Ext(seq[3]) != ".mp3" || seq[3][0] != 'c' && seq[3][0] != 'd' {
		t.Fatalf("unexpected order %v", seq)
	}
	if len(p.jingles) != 1 {
		t.Fatalf("intro leaked into random jingles: %v", p.jingles)
	}
}

func TestHourAnnouncement(t *testing.T) {
	d := t.TempDir()
	mk := func(p string) {
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte("x"), 0o644)
	}
	music, jing := filepath.Join(d, "m"), filepath.Join(d, "j")
	mk(filepath.Join(music, "a.mp3"))
	mk(filepath.Join(music, "b.mp3"))
	mk(filepath.Join(jing, "Cele hodiny", "12 - Je dvanact.mp3"))
	mk(filepath.Join(jing, "Cele hodiny", "13 - Je jedna.mp3"))
	p := newPlaylist(Config{MusicDir: music, JingleDir: jing})
	now := time.Date(2026, 12, 10, 11, 58, 0, 0, pragueLoc)
	p.now = func() time.Time { return now }
	if tr := p.Next(); tr.Jingle {
		t.Fatal("no announcement right after start")
	}
	now = now.Add(5 * time.Minute) // 12:03
	if tr := p.Next(); filepath.Base(tr.Path) != "12 - Je dvanact.mp3" {
		t.Fatalf("want 12 o'clock announcement, got %v", tr.Path)
	}
	if tr := p.Next(); tr.Jingle {
		t.Fatal("announcement must play once per hour")
	}
	if len(p.jingles) != 0 {
		t.Fatalf("hour files leaked into random jingles: %v", p.jingles)
	}
}

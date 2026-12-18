package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestChatItems(t *testing.T) {
	var m liveMsg
	m.Snippet.Type = "textMessageEvent"
	m.Author.Name = "@annaconkova2976"
	m.Snippet.TextMessageDetails.MessageText = "zdravíme z Teplic 🌹💯 https://spam.cz/x"
	it, ok := toItem(m)
	if !ok || it.Body != "zdravíme z Teplic" || it.Head != "annaconkova2976 píše:" {
		t.Fatalf("text: %+v %v", it, ok)
	}
	m.Snippet.TextMessageDetails.MessageText = "👌👌🎶"
	if _, ok := toItem(m); ok {
		t.Fatal("emoji-only message should be skipped")
	}
	m.Snippet.TextMessageDetails.MessageText = "ty kokote"
	if _, ok := toItem(m); ok {
		t.Fatal("rude message should be skipped")
	}
	m.Author.IsOwner = true
	m.Snippet.TextMessageDetails.MessageText = "Zdravíme do Teplic"
	if _, ok := toItem(m); ok {
		t.Fatal("own message should be skipped")
	}
	var s liveMsg
	s.Snippet.Type = "superChatEvent"
	s.Author.Name = "Jano"
	s.Snippet.SuperChatDetails.Amount = "100,00 Kč"
	it, ok = toItem(s)
	if !ok || !it.Super || it.Body != "Moc děkujeme za podporu!" {
		t.Fatalf("super: %+v", it)
	}
	if pic := " " + fold("Picnik u řeky") + " "; rude("Picnik u řeky") {
		t.Fatalf("false positive %q", pic)
	}
}

// TestChatPreview renders a frame with chat boxes (set GV_PREVIEW=out.png).
func TestChatPreview(t *testing.T) {
	out := os.Getenv("GV_PREVIEW")
	if out == "" {
		t.Skip("GV_PREVIEW not set")
	}
	c := defaultConfig()
	c.ImagesDir = os.Getenv("GV_IMAGES")
	if err := prepareOverlayFiles(c); err != nil {
		t.Fatal(err)
	}
	rd := runDir()
	if os.Getenv("GV_SUPER") != "" {
		writeText(filepath.Join(rd, "supn.txt"), "★ Jano – Superchat 100,00 Kč")
		writeText(filepath.Join(rd, "supm.txt"), "Pozdrav pro celou rodinu z Děčína!")
	} else {
		writeText(filepath.Join(rd, "chatn.txt"), "annaconkova2976 píše:")
		writeText(filepath.Join(rd, "chatm.txt"), "a jedeme do práce s dobrou hudbou")
	}
	if err := renderPreviewNoPrep(c, out); err != nil {
		t.Fatal(err)
	}
}

func TestRequestParse(t *testing.T) {
	for in, want := range map[string]string{"!píseň Lokes lokes": "Lokes lokes", "!PISEN: Tire jakha": "Tire jakha", "!song": "", "!prání Čoro som": "Čoro som"} {
		if got, ok := parseRequest(in); !ok || got != want {
			t.Errorf("%q -> %q %v", in, got, ok)
		}
	}
	if _, ok := parseRequest("píseň Lokes"); ok {
		t.Error("no ! must not be a command")
	}
	if thousands(5000) != "5 000" || thousands(123456) != "123 456" || thousands(999) != "999" {
		t.Error("thousands")
	}
	if s := statsLine(23, 4612, true); s != "▶ Posloucháte nás: 23 • do 5 000 odběratelů chybí 388" {
		t.Error(s)
	}
	if s := statsLine(0, 4902, true); s != "▶ Pomozte nám k 5 000! Chybí jen 98 – odebírej rodinu Gypsi Vibe" {
		t.Fatalf("last stretch: %q", s)
	}
	if nextMilestone(5000) != 10000 {
		t.Error("milestone")
	}
	at := time.Date(2026, 12, 19, 18, 0, 0, 0, pragueLoc)
	l := []premiere{{at, "Báro Fero – Lokes lokes"}}
	if s := premiereLine(at.Add(-2*time.Hour-5*time.Second), l); s != "★ PREMIÉRA DNES V 18:00: Báro Fero – Lokes lokes • za 2:00:05" {
		t.Error(s)
	}
	if s := premiereLine(at.Add(-13*time.Hour), l); s != "" {
		t.Error(s)
	}
	if s := premiereLine(at.Add(10*time.Minute), l); !strings.Contains(s, "PRÁVĚ VYŠLO") {
		t.Error(s)
	}
}

// TestSuperAnim records a few seconds of the live look with a Super Chat
// arriving (set GV_ANIM=out.mp4).
func TestSuperAnim(t *testing.T) {
	out := os.Getenv("GV_ANIM")
	if out == "" {
		t.Skip("GV_ANIM not set")
	}
	c := defaultConfig()
	c.ImagesDir = os.Getenv("GV_IMAGES")
	if err := prepareOverlayFiles(c); err != nil {
		t.Fatal(err)
	}
	rd := runDir()
	writeText(filepath.Join(rd, "np.txt"), "Lokes lokes")
	writeText(filepath.Join(rd, "stats.txt"), statsLine(23, 4712, true))
	writeText(filepath.Join(rd, "prem.txt"), "★ PREMIÉRA DNES V 18:00: Báro Fero – Lokes lokes • za 5:37:12")
	writeText(filepath.Join(rd, "vote.txt"), "HLASUJ V CHATU – další blok: 1 = ČARDÁŠ (4) • 2 = JAZZ (2)")
	w := &chatWatcher{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	imgs := backgroundImages(c)
	args := []string{"-hide_banner", "-nostdin", "-y", "-v", "error",
		"-re", "-f", "lavfi", "-i", "aevalsrc=0.6*sin(2*PI*220*t)*sin(2*PI*1.3*t):s=44100:d=12",
		"-re", "-loop", "1", "-framerate", "30", "-i", imgs[0]}
	args = append(args, shadeInput()...)
	args = append(args, "-filter_complex", filterGraph(c), "-map", "[v]", "-map", "[aout]", "-t", "11",
		"-c:v", "libx264", "-preset", "veryfast", "-crf", "23", "-pix_fmt", "yuv420p", "-c:a", "aac", out)
	cmd := exec.Command(ffmpegPath(), args...)
	cmd.Dir = rd
	go func() {
		time.Sleep(1500 * time.Millisecond)
		w.push(chatItem{true, "★ Jano – Superchat 100,00 Kč", "Pozdrav pro celou rodinu z Děčína!", "SUPERCHAT"})
		w.display(ctx, c)
	}()
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(b))
	}
}

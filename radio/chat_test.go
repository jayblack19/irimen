package main

import (
	"os"
	"path/filepath"
	"testing"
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

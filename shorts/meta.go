package main

import (
	"fmt"
	"strings"
)

// texts builds a title and a description for every subtitle language.
// The line comes from the same moment in each language's subtitles, so the
// translation is the one already checked for the episode (Romani spelling included).
func texts(mat *Material, c Clip, ep int, name, series string, isSong bool) (map[string]string, map[string]string) {
	titles, descs := map[string]string{}, map[string]string{}
	ls := []string{}
	for _, l := range langs {
		if mat.Subs[l] != nil {
			ls = append(ls, l)
		}
	}
	if len(ls) == 0 {
		ls = []string{"cs"}
	}
	for _, l := range ls {
		line := lineAt(mat.Subs[l], c.HookAt)
		if line == "" || hasBanned(line) {
			line = fallbackTitle(l, isSong, name)
		}
		line = titleLine(line)
		emoji := " 😂"
		if isSong {
			emoji = " 🎶"
		}
		t := line + emoji
		if isSong {
			t = name + " – " + line + emoji
		}
		t += " #shorts"
		if r := []rune(t); len(r) > 100 {
			t = string(r[:90]) + "… #shorts"
		}
		titles[l] = t
		descs[l] = description(l, ep, name, series, isSong)
	}
	return titles, descs
}

func lineAt(cues []Cue, t float64) string {
	for _, c := range cues {
		if t >= c.Start-0.3 && t < c.End {
			return c.Text
		}
	}
	return ""
}

func fallbackTitle(l string, isSong bool, name string) string {
	if isSong {
		return map[string]string{"cs": "Nová písnička", "sk": "Nová pesnička", "en": "New song", "hu": "Új dal"}[l]
	}
	return map[string]string{"cs": "Tohle nečekal nikdo", "sk": "Toto nečakal nikto", "en": "Nobody saw this coming", "hu": "Erre senki sem számított"}[l]
}

func description(l string, ep int, name, series string, isSong bool) string {
	tags := "#gypsivibe #sefovezgypsivibe #shorts"
	if isSong {
		tags = "#gypsivibe #romskahudba #shorts"
		switch l {
		case "sk":
			return fmt.Sprintf("Celú pesničku %s od Gypsi Vibe nájdeš na kanáli ▶ klikni na video dole.\n%s", name, tags)
		case "en":
			return fmt.Sprintf("Watch the full song %s by Gypsi Vibe on the channel ▶ tap the video below.\n%s", name, tags)
		case "hu":
			return fmt.Sprintf("A teljes %s dalt a Gypsi Vibe csatornán találod ▶ kattints a lenti videóra.\n%s", name, tags)
		}
		return fmt.Sprintf("Celou písničku %s od Gypsi Vibe najdeš na kanálu ▶ klikni na video dole.\n%s", name, tags)
	}
	n := ""
	switch l {
	case "sk":
		n = " diel"
		if ep > 0 {
			n = fmt.Sprintf(" %d. diel", ep)
		}
		return fmt.Sprintf("Celý%s seriálu %s nájdeš na kanáli ▶ klikni na video dole.\n%s", n, series, tags)
	case "en":
		n = " episode of"
		if ep > 0 {
			n = fmt.Sprintf(" Episode %d of", ep)
		}
		return fmt.Sprintf("Watch the full%s %s on the channel ▶ tap the video below.\n%s", n, series, tags)
	case "hu":
		if ep > 0 {
			n = fmt.Sprintf(" %d. részét", ep)
		} else {
			n = " részt"
		}
		return fmt.Sprintf("A %s teljes%s a csatornán találod ▶ kattints a lenti videóra.\n%s", series, n, tags)
	}
	n = " díl"
	if ep > 0 {
		n = fmt.Sprintf(" %d. díl", ep)
	}
	return fmt.Sprintf("Celý%s seriálu %s najdeš na kanálu ▶ klikni na video dole.\n%s", n, series, tags)
}

// titleLine keeps the first sentence of a long line and tidies the end.
func titleLine(s string) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\n", " "))
	s = strings.ReplaceAll(s, "...", "…")
	if len([]rune(s)) > 60 {
		for i, r := range s {
			if (r == '!' || r == '?' || r == '.' || r == '…') && i > 10 {
				s = s[:i+len(string(r))]
				break
			}
		}
	}
	if !strings.HasSuffix(s, "…") {
		s = strings.TrimSuffix(s, ".")
	}
	return s
}

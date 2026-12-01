package main

import (
	"strings"
	"unicode"
)

// Phrases the channel never uses in new content (Jiří, 30. 11. 2026).
// Moments containing them are skipped and they never appear in hooks or titles.
var bannedPhrases = []string{"nacholar", "nachular", "sar kames", "sar kame"}

var foldRepl = strings.NewReplacer(
	"á", "a", "č", "c", "ď", "d", "é", "e", "ě", "e", "í", "i", "ň", "n", "ó", "o", "ř", "r", "š", "s", "ť", "t",
	"ú", "u", "ů", "u", "ý", "y", "ž", "z", "ä", "a", "ľ", "l", "ĺ", "l", "ô", "o", "ŕ", "r", "ö", "o", "ő", "o",
	"ü", "u", "ű", "u", "ch", "ch")

// fold lowercases and removes diacritics, so "Sar kameš" matches "sar kames".
func fold(s string) string { return foldRepl.Replace(strings.ToLower(s)) }

func hasBanned(s string) bool {
	f := fold(s)
	for _, b := range bannedPhrases {
		if strings.Contains(f, b) {
			return true
		}
	}
	return false
}

func wordsOf(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return unicode.IsSpace(r) })
}

// punch rates how much a line works as a hook or a punchline.
func punch(s string) float64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	p := 0.0
	p += 0.9 * float64(strings.Count(s, "!"))
	p += 0.8 * float64(strings.Count(s, "?"))
	if strings.Contains(s, "…") || strings.Contains(s, "...") {
		p += 0.4
	}
	n := len(wordsOf(s))
	switch {
	case n >= 2 && n <= 8:
		p += 0.8
	case n <= 12:
		p += 0.3
	}
	for _, w := range wordsOf(s) {
		w = strings.Trim(w, ".,!?…\"'„“")
		r := []rune(w)
		if len(r) >= 3 && strings.ToUpper(w) == w && strings.ToLower(w) != w {
			p += 0.5 // shouted word
		}
		if strings.IndexFunc(w, unicode.IsDigit) >= 0 {
			p += 0.3 // numbers: "milion", "15 let"...
		}
	}
	if p > 3.5 {
		p = 3.5
	}
	return p
}

// makeHook builds a short two-line hook from a line of dialogue.
func makeHook(s string) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\n", " "))
	s = strings.ReplaceAll(s, "...", "…")
	// keep the first sentence when the line is long
	if len([]rune(s)) > 34 {
		cut := -1
		for i, r := range s {
			if (r == '!' || r == '?' || r == '.' || r == '…') && i > 6 {
				cut = i + len(string(r))
				break
			}
		}
		if cut > 0 && cut < len(s) {
			s = strings.TrimSpace(s[:cut])
		}
	}
	s = strings.TrimSuffix(s, ".")
	return wrap(strings.ToUpper(s), 16, 3)
}

// wrap breaks text into at most maxLines lines of about width characters.
func wrap(s string, width, maxLines int) string {
	ws := wordsOf(s)
	var lines []string
	cur := ""
	for _, w := range ws {
		if cur != "" && len([]rune(cur))+1+len([]rune(w)) > width {
			lines = append(lines, cur)
			cur = w
		} else if cur == "" {
			cur = w
		} else {
			cur += " " + w
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	if len(lines) > maxLines {
		lines = append(lines[:maxLines-1], strings.Join(lines[maxLines-1:], " "))
	}
	return strings.Join(lines, "\n")
}

// chunks splits a long subtitle into short pieces (max ~6 words) so captions stay big and fast.
func chunks(s string, maxWords int) []string {
	ws := wordsOf(strings.ReplaceAll(s, "\n", " "))
	if len(ws) <= maxWords {
		return []string{strings.Join(ws, " ")}
	}
	var out []string
	cur := []string{}
	for i, w := range ws {
		cur = append(cur, w)
		end := strings.HasSuffix(w, ",") || strings.HasSuffix(w, ".") || strings.HasSuffix(w, "!") || strings.HasSuffix(w, "?") || strings.HasSuffix(w, "…")
		left := len(ws) - i - 1
		if (len(cur) >= maxWords || (end && len(cur) >= 2)) && left >= 2 {
			out = append(out, strings.Join(cur, " "))
			cur = nil
		}
	}
	if len(cur) > 0 {
		out = append(out, strings.Join(cur, " "))
	}
	return out
}

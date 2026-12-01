package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// Cue is one subtitle line. Speaker is filled when the line looks like "MIREK: text".
type Cue struct {
	Start, End float64
	Speaker    string
	Text       string
}

var srtTime = regexp.MustCompile(`(\d+):(\d+):(\d+)[,.](\d+)\s*-->\s*(\d+):(\d+):(\d+)[,.](\d+)`)
var speakerRe = regexp.MustCompile(`^([\p{Lu}][\p{Lu}\p{Lt} .'-]{1,24}):\s*(.+)$`)

func parseSRT(path string) ([]Cue, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var cues []Cue
	var cur *Cue
	var lines []string
	flush := func() {
		if cur != nil {
			txt := strings.TrimSpace(strings.Join(lines, "\n"))
			txt = stripTags(txt)
			if txt != "" {
				if m := speakerRe.FindStringSubmatch(strings.SplitN(txt, "\n", 2)[0]); m != nil {
					cur.Speaker = strings.TrimSpace(m[1])
					rest := ""
					if i := strings.Index(txt, "\n"); i >= 0 {
						rest = "\n" + txt[i+1:]
					}
					txt = m[2] + rest
				}
				cur.Text = strings.TrimSpace(txt)
				cues = append(cues, *cur)
			}
		}
		cur = nil
		lines = nil
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		l := strings.TrimRight(sc.Text(), "\r")
		l = strings.TrimPrefix(l, "\ufeff")
		if m := srtTime.FindStringSubmatch(l); m != nil {
			flush()
			cur = &Cue{Start: hms(m[1:5]), End: hms(m[5:9])}
			continue
		}
		if cur == nil {
			continue
		}
		if strings.TrimSpace(l) == "" {
			flush()
			continue
		}
		lines = append(lines, l)
	}
	flush()
	sort.SliceStable(cues, func(i, j int) bool { return cues[i].Start < cues[j].Start })
	return cues, sc.Err()
}

var tagRe = regexp.MustCompile(`<[^>]+>|\{\\[^}]*\}`)

func stripTags(s string) string { return tagRe.ReplaceAllString(s, "") }

func hms(p []string) float64 {
	h, _ := strconv.Atoi(p[0])
	m, _ := strconv.Atoi(p[1])
	s, _ := strconv.Atoi(p[2])
	ms := p[3]
	for len(ms) < 3 {
		ms += "0"
	}
	f, _ := strconv.Atoi(ms[:3])
	return float64(h*3600+m*60+s) + float64(f)/1000
}

func srtStamp(t float64) string {
	if t < 0 {
		t = 0
	}
	ms := int(t*1000 + 0.5)
	return fmt.Sprintf("%02d:%02d:%02d,%03d", ms/3600000, ms/60000%60, ms/1000%60, ms%1000)
}

// writeSRT writes cues; the speaker is kept as "NAME: text" like the channel's subtitles.
func writeSRT(path string, cues []Cue) error {
	var b strings.Builder
	for i, c := range cues {
		txt := c.Text
		if c.Speaker != "" {
			txt = c.Speaker + ": " + txt
		}
		fmt.Fprintf(&b, "%d\r\n%s --> %s\r\n%s\r\n\r\n", i+1, srtStamp(c.Start), srtStamp(c.End), strings.ReplaceAll(txt, "\n", "\r\n"))
	}
	return os.WriteFile(path, []byte("\ufeff"+b.String()), 0o644)
}

// Languages the channel publishes subtitles in.
var langs = []string{"cs", "sk", "en", "hu"}

var langSuffix = regexp.MustCompile(`(?i)[._ -](cs|cz|sk|en|hu)$`)

// findSubtitles looks next to the video for .srt files belonging to it and
// returns them by language. "D4_titulky.srt" (no suffix) counts as Czech.
func findSubtitles(video string) map[string]string {
	dir := filepath.Dir(video)
	base := strings.TrimSuffix(filepath.Base(video), filepath.Ext(video))
	key := strings.ToLower(videoKey(base))
	ents, _ := os.ReadDir(dir)
	type cand struct {
		lang, path string
		score      int
	}
	best := map[string]cand{}
	for _, e := range ents {
		n := e.Name()
		if e.IsDir() || !strings.EqualFold(filepath.Ext(n), ".srt") {
			continue
		}
		stem := strings.TrimSuffix(n, filepath.Ext(n))
		lang := "cs"
		if m := langSuffix.FindStringSubmatch(stem); m != nil {
			lang = strings.ToLower(m[1])
			if lang == "cz" {
				lang = "cs"
			}
			stem = stem[:len(stem)-len(m[0])]
		}
		ls := strings.ToLower(stem)
		score := 0
		switch {
		case strings.EqualFold(stem, base):
			score = 3
		case key != "" && strings.HasPrefix(ls, key):
			score = 2
		case strings.Contains(ls, "titulk") || strings.Contains(ls, "subtit"):
			score = 1
		default:
			continue
		}
		if c, ok := best[lang]; !ok || score > c.score {
			best[lang] = cand{lang, filepath.Join(dir, n), score}
		}
	}
	out := map[string]string{}
	for l, c := range best {
		out[l] = c.path
	}
	return out
}

// videoKey: "D4_strih_v3" -> "D4", "Lokes_lokes_cely_klip_720p" -> "Lokes_lokes".
func videoKey(base string) string {
	parts := strings.FieldsFunc(base, func(r rune) bool { return r == '_' || r == ' ' || r == '-' })
	var keep []string
	for _, p := range parts {
		lp := strings.ToLower(p)
		if noiseWord(lp) {
			break
		}
		keep = append(keep, p)
	}
	if len(keep) == 0 && len(parts) > 0 {
		keep = parts[:1]
	}
	return strings.Join(keep, "_")
}

func noiseWord(lp string) bool {
	switch lp {
	case "strih", "střih", "final", "finalni", "cely", "celý", "klip", "video", "youtube", "yt", "hruby", "opraveny", "export", "render", "titulky", "nahled":
		return true
	}
	if regexp.MustCompile(`^(v\d+|\d{3,4}p|\d+k)$`).MatchString(lp) {
		return true
	}
	return false
}

// prettyName turns a file name into a readable title ("Lokes_lokes_cely_klip" -> "Lokes lokes").
func prettyName(base string) string {
	k := strings.ReplaceAll(videoKey(base), "_", " ")
	r := []rune(k)
	if len(r) > 0 {
		r[0] = unicode.ToUpper(r[0])
	}
	return string(r)
}

var episodeRe = regexp.MustCompile(`(?i)(?:^|[^a-z])(?:d|dil|díl|ep|episode)[ _-]?(\d{1,3})(?:[^0-9]|$)`)

func episodeNumber(path string) int {
	for _, s := range []string{filepath.Base(path), filepath.Base(filepath.Dir(path))} {
		if m := episodeRe.FindStringSubmatch(s); m != nil {
			n, _ := strconv.Atoi(m[1])
			return n
		}
	}
	return 0
}

// cuesBetween returns the cues overlapping [a,b], clipped to it.
func cuesBetween(cues []Cue, a, b float64) []Cue {
	var out []Cue
	for _, c := range cues {
		if c.End <= a+0.15 || c.Start >= b-0.15 {
			continue
		}
		c.Start = maxf(c.Start, a)
		c.End = minf(c.End, b)
		out = append(out, c)
	}
	return out
}

func maxf(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func minf(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

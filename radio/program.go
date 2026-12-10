package main

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// specialDirName is the subfolder of the jingle folder with special programs
// (e.g. New Year's Eve). Each program is one subfolder named
// "YYYY-MM-DD HHMM-HHMM …" (Prague time; the end may be after midnight).
// Inside it:
//   - styles.txt: style folders allowed during the program, one per line
//     (number or name, e.g. "2"); without it all styles play,
//   - "HHMM …" files: played at the first song change after that time,
//   - "PRESNE HHMMSS …" files: played at exactly that second, cutting the song,
//   - other audio files: the program's random jingles (they replace the usual ones).
//
// Hour announcements ("cele hodiny") and style intros are paused during a program.
const specialDirName = "specialni program"

type timedJingle struct {
	At   time.Time
	Path string
}

type Program struct {
	Name    string
	From    time.Time
	To      time.Time
	Styles  map[string]bool // introKey of allowed style folders; empty = all
	Jingles []string
	Timed   []timedJingle // sorted by time
	Exact   []timedJingle // sorted by time
}

func (pr *Program) active(t time.Time) bool { return !t.Before(pr.From) && t.Before(pr.To) }

func (pr *Program) allows(style string) bool {
	return len(pr.Styles) == 0 || pr.Styles[introKey(style)]
}

var (
	progDirRe = regexp.MustCompile(`^(\d{4})-(\d{2})-(\d{2})\s+(\d{2})(\d{2})\s*-\s*(\d{2})(\d{2})`)
	exactRe   = regexp.MustCompile(`(?i)^presne\s+(\d{2})(\d{2})(\d{2})`)
	timedRe   = regexp.MustCompile(`^(\d{2})(\d{2})(?:[^\d]|$)`)
)

func atoi2(s string) int { return int(s[0]-'0')*10 + int(s[1]-'0') }

// loadPrograms reads all special programs under jingleDir/specialDirName.
func loadPrograms(jingleDir string) []*Program {
	if jingleDir == "" {
		return nil
	}
	var root string
	top, _ := os.ReadDir(jingleDir)
	for _, d := range top {
		if d.IsDir() && strings.EqualFold(strings.TrimSpace(d.Name()), specialDirName) {
			root = filepath.Join(jingleDir, d.Name())
		}
	}
	if root == "" {
		return nil
	}
	ents, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	var out []*Program
	for _, d := range ents {
		if !d.IsDir() {
			continue
		}
		m := progDirRe.FindStringSubmatch(d.Name())
		if m == nil {
			continue
		}
		day, err := time.ParseInLocation("2006-01-02", m[1]+"-"+m[2]+"-"+m[3], pragueLoc)
		if err != nil {
			continue
		}
		clock := func(h, mi, s int) time.Time {
			return time.Date(day.Year(), day.Month(), day.Day(), h, mi, s, 0, pragueLoc)
		}
		pr := &Program{Name: d.Name(), From: clock(atoi2(m[4]), atoi2(m[5]), 0), Styles: map[string]bool{}}
		pr.To = clock(atoi2(m[6]), atoi2(m[7]), 0)
		if !pr.To.After(pr.From) {
			pr.To = pr.To.Add(24 * time.Hour)
		}
		// a clock time inside the program: on its first day, or the next one after midnight
		within := func(h, mi, s int) time.Time {
			t := clock(h, mi, s)
			if t.Before(pr.From) {
				t = t.Add(24 * time.Hour)
			}
			return t
		}
		dir := filepath.Join(root, d.Name())
		if b, err := os.ReadFile(filepath.Join(dir, "styles.txt")); err == nil {
			for _, l := range strings.Split(strings.ReplaceAll(string(b), "\r", ""), "\n") {
				if l = strings.TrimSpace(strings.TrimPrefix(l, "\ufeff")); l != "" && !strings.HasPrefix(l, "#") {
					pr.Styles[introKey(l)] = true
				}
			}
		}
		for _, f := range scanFiles(dir, audioExt) {
			base := filepath.Base(f)
			if m := exactRe.FindStringSubmatch(base); m != nil {
				pr.Exact = append(pr.Exact, timedJingle{within(atoi2(m[1]), atoi2(m[2]), atoi2(m[3])), f})
			} else if m := timedRe.FindStringSubmatch(base); m != nil {
				pr.Timed = append(pr.Timed, timedJingle{within(atoi2(m[1]), atoi2(m[2]), 0), f})
			} else {
				pr.Jingles = append(pr.Jingles, f)
			}
		}
		sort.Slice(pr.Timed, func(i, j int) bool { return pr.Timed[i].At.Before(pr.Timed[j].At) })
		sort.Slice(pr.Exact, func(i, j int) bool { return pr.Exact[i].At.Before(pr.Exact[j].At) })
		out = append(out, pr)
	}
	return out
}

// isCountdown tells whether an exact-time jingle is a New Year countdown
// (its name contains "odpocet"); the screen then shows the seconds left.
func isCountdown(path string) bool {
	return strings.Contains(strings.ToLower(filepath.Base(path)), "odpocet")
}

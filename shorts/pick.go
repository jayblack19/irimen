package main

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
)

// Seg is a piece of the source video [A,B] in seconds.
type Seg struct {
	A float64 `json:"a"`
	B float64 `json:"b"`
}

// Clip is one Short: where it comes from and what it says.
type Clip struct {
	Start  float64 `json:"start"`
	End    float64 `json:"end"`
	Segs   []Seg   `json:"segs"`
	Score  float64 `json:"score"`
	Hook   string  `json:"hook"`
	HookAt float64 `json:"hookAt"` // source time of the line the hook comes from
	Reason string  `json:"reason"`
}

func (c Clip) Dur() float64 {
	d := 0.0
	for _, s := range c.Segs {
		d += s.B - s.A
	}
	return d
}

// Material is everything the picker knows about the video.
type Material struct {
	Probe   Probe
	Subs    map[string][]Cue // by language
	Main    []Cue            // cues used for picking (burn language, else Czech, else any)
	DB      []float64
	Cuts    []float64
	IsSong  bool
	Boost   []string
	MinLen  float64
	MaxLen  float64
	CutGaps bool
}

// segments keeps the talking parts of [a,b] and shortens long pauses.
func segments(cues []Cue, a, b float64, cut bool) []Seg {
	if !cut {
		return []Seg{{a, b}}
	}
	in := cuesBetween(cues, a, b)
	if len(in) == 0 {
		return []Seg{{a, b}}
	}
	const maxGap, keepBefore, keepAfter = 0.9, 0.15, 0.25
	var segs []Seg
	cur := Seg{a, in[0].End}
	for _, c := range in[1:] {
		if c.Start-cur.B > maxGap {
			cur.B = minf(cur.B+keepAfter, c.Start)
			segs = append(segs, cur)
			cur = Seg{maxf(c.Start-keepBefore, cur.B), c.End}
		} else if c.End > cur.B {
			cur.B = c.End
		}
	}
	cur.B = b
	segs = append(segs, cur)
	return segs
}

func segDur(ss []Seg) float64 {
	d := 0.0
	for _, s := range ss {
		d += s.B - s.A
	}
	return d
}

type cand struct {
	Clip
	f    map[string]float64
	keys map[string]bool // normalized lines, for "same moment twice" checks
}

// pickClips finds the best non-overlapping moments.
func pickClips(m *Material, count int) (best []Clip, rest []Clip) {
	var cs []cand
	if m.IsSong {
		cs = songCandidates(m)
	} else {
		cs = episodeCandidates(m)
	}
	if len(cs) == 0 {
		cs = gridCandidates(m)
	}
	// z-score the measured features so they weigh the same in every video
	for _, k := range []string{"wps", "loud", "peak", "cuts"} {
		var xs []float64
		for _, c := range cs {
			xs = append(xs, c.f[k])
		}
		mu, sd := stats(xs)
		for i := range cs {
			cs[i].f[k+"_z"] = (cs[i].f[k] - mu) / sd
		}
	}
	for i := range cs {
		f := cs[i].f
		var s float64
		if m.IsSong {
			s = 1.0*f["loud_z"] + 0.4*f["peak_z"] + 0.5*f["cuts_z"] + 1.6*f["chorus"] + 0.5*f["firstChorus"] + 0.4*f["hookPunch"] - f["intro"]
		} else {
			s = 0.9*f["wps_z"] + 0.7*f["loud_z"] + 0.3*f["peak_z"] + 0.6*f["cuts_z"] + 0.8*f["avgPunch"] + 0.6*f["firstPunch"] +
				0.6*f["lastPunch"] + 0.35*f["speakers"] + 1.0*f["boost"]
		}
		s -= 0.025 * math.Abs(cs[i].Dur()-30)
		cs[i].Score = s
	}
	sort.SliceStable(cs, func(i, j int) bool { return cs[i].Score > cs[j].Score })

	var chosen []cand
	for _, c := range cs {
		if fits(c, chosen) {
			if len(chosen) < count {
				chosen = append(chosen, c)
			} else if len(rest) < 12 {
				rest = append(rest, c.Clip)
			}
		}
	}
	sort.Slice(chosen, func(i, j int) bool { return chosen[i].Start < chosen[j].Start })
	used := map[string]bool{}
	for _, c := range chosen {
		if m.IsSong && len(m.Main) > 0 {
			c.Hook, c.HookAt = songHook(m, c.Clip, used)
		}
		used[fold(c.Hook)] = true
		best = append(best, c.Clip)
	}
	return
}

var bracketRe = regexp.MustCompile(`\s*[(\[][^)\]]*[)\]]`)

// songHook picks a line for the top of the screen: a repeated (chorus) line
// first, but never the same hook twice in one batch of Shorts.
func songHook(m *Material, c Clip, used map[string]bool) (string, float64) {
	count := map[string]int{}
	for _, q := range m.Main {
		count[fold(bracketRe.ReplaceAllString(q.Text, ""))]++
	}
	bestS, bestH, bestT := -1.0, c.Hook, c.HookAt
	for _, q := range cuesBetween(m.Main, c.Start, c.End) {
		t := strings.TrimSpace(bracketRe.ReplaceAllString(q.Text, ""))
		if t == "" || hasBanned(t) {
			continue
		}
		h := makeHook(t)
		if used[fold(h)] {
			continue
		}
		sc := float64(minInt(count[fold(t)], 4)) + 0.5*punch(t)
		if sc > bestS {
			bestS, bestH, bestT = sc, h, q.Start
		}
	}
	return bestH, bestT
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func fits(c cand, chosen []cand) bool {
	for _, o := range chosen {
		if c.Start < o.End+2 && o.Start < c.End+2 {
			return false
		}
		if len(c.keys) > 0 {
			same := 0
			for k := range c.keys {
				if o.keys[k] {
					same++
				}
			}
			if float64(same) > 0.5*float64(len(c.keys)) {
				return false
			}
		}
	}
	return true
}

// clipBanned: never use a moment where any language says a banned phrase.
func clipBanned(m *Material, a, b float64) bool {
	for _, cues := range m.Subs {
		for _, c := range cuesBetween(cues, a, b) {
			if hasBanned(c.Text) {
				return true
			}
		}
	}
	return false
}

func boostCount(m *Material, txt string) float64 {
	f := fold(txt)
	n := 0.0
	for _, b := range m.Boost {
		if b = strings.TrimSpace(b); b != "" && strings.Contains(f, fold(b)) {
			n++
		}
	}
	return minf(n, 2)
}

func episodeCandidates(m *Material) []cand {
	cues := m.Main
	var out []cand
	dur := m.Probe.Duration
	for i := range cues {
		a := maxf(0, cues[i].Start-0.2)
		if i > 0 {
			a = maxf(a, cues[i-1].End+0.02)
		}
		for j := i; j < len(cues); j++ {
			b := minf(dur, cues[j].End+0.45)
			if j+1 < len(cues) {
				b = minf(b, cues[j+1].Start-0.03)
			}
			segs := segments(cues, a, b, m.CutGaps)
			d := segDur(segs)
			if d > m.MaxLen {
				break
			}
			if d < m.MinLen {
				continue
			}
			if b-a > maxf(d*1.5, d+10) {
				break // too much is cut out: the Short would jump around
			}
			if clipBanned(m, a, b) {
				break
			}
			in := cues[i : j+1]
			c := cand{Clip: Clip{Start: a, End: b, Segs: segs}, f: map[string]float64{}, keys: map[string]bool{}}
			words, punchSum, bestP, hookAt, hookTxt := 0, 0.0, -1.0, in[0].Start, in[0].Text
			spk := map[string]bool{}
			all := ""
			for k, q := range in {
				words += len(wordsOf(q.Text))
				p := punch(q.Text)
				punchSum += p
				if k <= int(float64(len(in))*0.7) && p > bestP && !hasBanned(q.Text) {
					bestP, hookAt, hookTxt = p, q.Start, q.Text
				}
				if q.Speaker != "" {
					spk[q.Speaker] = true
				}
				all += " " + q.Text
				c.keys[fold(q.Text)] = true
			}
			mean, peak := meanDB(m.DB, a, b)
			c.f["wps"] = float64(words) / d
			c.f["loud"] = mean
			c.f["peak"] = peak
			c.f["cuts"] = float64(countIn(m.Cuts, a, b)) / d
			c.f["avgPunch"] = punchSum / float64(len(in))
			c.f["firstPunch"] = punch(in[0].Text)
			c.f["lastPunch"] = punch(in[len(in)-1].Text)
			c.f["speakers"] = minf(float64(len(spk)), 3)
			c.f["boost"] = boostCount(m, all)
			c.Hook = makeHook(hookTxt)
			c.HookAt = hookAt
			var why []string
			why = append(why, fmt.Sprintf("%d replik", len(in)))
			if len(spk) > 1 {
				why = append(why, fmt.Sprintf("%d postavy", len(spk)))
			}
			if c.f["lastPunch"] >= 1.5 {
				why = append(why, "končí pointou")
			}
			if c.f["firstPunch"] >= 1.5 {
				why = append(why, "silný začátek")
			}
			if c.f["boost"] > 0 {
				why = append(why, "oblíbená hláška")
			}
			c.Reason = strings.Join(why, ", ")
			out = append(out, c)
		}
	}
	return out
}

func songCandidates(m *Material) []cand {
	cues := m.Main
	if len(cues) == 0 {
		return nil
	}
	count := map[string]int{}
	for _, q := range cues {
		count[fold(q.Text)]++
	}
	dur := m.Probe.Duration
	target := minf(m.MaxLen, maxf(m.MinLen, 30))
	var out []cand
	for i := range cues {
		a := maxf(0, cues[i].Start-0.35)
		// end on a line end as close to the target length as possible
		b := -1.0
		for j := i; j < len(cues); j++ {
			e := minf(dur, cues[j].End+0.6)
			if e-a > m.MaxLen {
				break
			}
			if e-a >= m.MinLen && (b < 0 || math.Abs(e-a-target) < math.Abs(b-a-target)) {
				b = e
			}
		}
		if b < 0 || clipBanned(m, a, b) {
			continue
		}
		c := cand{Clip: Clip{Start: a, End: b, Segs: []Seg{{a, b}}}, f: map[string]float64{}, keys: map[string]bool{}}
		in := cuesBetween(cues, a, b)
		rep, bestN, hook := 0, 0, in[0].Text
		for _, q := range in {
			k := fold(q.Text)
			c.keys[k] = true
			if count[k] > 1 {
				rep++
			}
			if count[k] > bestN && !hasBanned(q.Text) {
				bestN, hook = count[k], q.Text
			}
		}
		mean, peak := meanDB(m.DB, a, b)
		c.f["loud"], c.f["peak"] = mean, peak
		c.f["cuts"] = float64(countIn(m.Cuts, a, b)) / (b - a)
		c.f["wps"] = 0
		c.f["chorus"] = float64(rep) / float64(len(in))
		if count[fold(in[0].Text)] > 1 {
			c.f["firstChorus"] = 1
		}
		c.f["hookPunch"] = punch(in[0].Text) / 3.5
		if a < 5 {
			c.f["intro"] = 0.8
		}
		c.Hook = makeHook(hook)
		c.HookAt = in[0].Start
		if c.f["chorus"] > 0.4 {
			c.Reason = "refrén, nejhlasitější část"
		} else {
			c.Reason = "energická část písně"
		}
		out = append(out, c)
	}
	return out
}

// gridCandidates: no subtitles at all, go by sound and picture only.
func gridCandidates(m *Material) []cand {
	dur := m.Probe.Duration
	l := minf(m.MaxLen, maxf(m.MinLen, 28))
	if dur <= l {
		return []cand{{Clip: Clip{Start: 0, End: dur, Segs: []Seg{{0, dur}}, Reason: "celé video"}, f: map[string]float64{}}}
	}
	var out []cand
	for a := 0.0; a+l <= dur; a += 2 {
		c := cand{Clip: Clip{Start: a, End: a + l, Segs: []Seg{{a, a + l}}, Reason: "nejvíc energie ve zvuku a obrazu"}, f: map[string]float64{}}
		mean, peak := meanDB(m.DB, a, a+l)
		c.f["loud"], c.f["peak"] = mean, peak
		c.f["cuts"] = float64(countIn(m.Cuts, a, a+l)) / l
		if a < 5 {
			c.f["intro"] = 0.8
		}
		out = append(out, c)
	}
	return out
}

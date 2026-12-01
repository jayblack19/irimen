package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// ShortOut is one finished (or planned) Short shown in the app.
type ShortOut struct {
	N        int               `json:"n"`
	Clip     Clip              `json:"clip"`
	File     string            `json:"file"`
	Status   string            `json:"status"` // ceka | vyrabim | hotovo | chyba
	Progress float64           `json:"progress"`
	Error    string            `json:"error,omitempty"`
	Titles   map[string]string `json:"titles"`
	Descs    map[string]string `json:"descs"`
	Version  int               `json:"version"`
}

type JobState struct {
	Running  bool        `json:"running"`
	Video    string      `json:"video"`
	Step     string      `json:"step"`
	Progress float64     `json:"progress"`
	Log      []string    `json:"log"`
	Error    string      `json:"error,omitempty"`
	OutDir   string      `json:"outDir"`
	IsSong   bool        `json:"isSong"`
	Langs    []string    `json:"langs"`
	Shorts   []*ShortOut `json:"shorts"`
	Started  time.Time   `json:"started"`
	Finished time.Time   `json:"finished"`
}

type Maker struct {
	mu     sync.Mutex
	st     JobState
	cancel context.CancelFunc
	mat    *Material
	rest   []Clip
	set    Settings
	ep     int
	name   string
	key    string
}

func (m *Maker) Snapshot() JobState {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, _ := json.Marshal(m.st)
	var c JobState
	json.Unmarshal(b, &c)
	return c
}

func (m *Maker) logf(f string, a ...any) {
	m.mu.Lock()
	defer m.mu.Unlock()
	line := time.Now().Format("15:04:05") + "  " + fmt.Sprintf(f, a...)
	m.st.Log = append(m.st.Log, line)
	if len(m.st.Log) > 200 {
		m.st.Log = m.st.Log[len(m.st.Log)-200:]
	}
}

func (m *Maker) step(s string, p float64) {
	m.mu.Lock()
	m.st.Step, m.st.Progress = s, p
	m.mu.Unlock()
}

func (m *Maker) Cancel() {
	m.mu.Lock()
	c := m.cancel
	m.mu.Unlock()
	if c != nil {
		c()
	}
}

var videoExt = map[string]bool{".mp4": true, ".mov": true, ".mkv": true, ".webm": true, ".m4v": true, ".avi": true}

// Start analyses the video and makes all Shorts in the background.
func (m *Maker) Start(video string, set Settings) error {
	video = strings.Trim(strings.TrimSpace(video), `"`)
	if fi, err := os.Stat(video); err != nil || fi.IsDir() {
		return errors.New("Video nenalezeno: " + video)
	}
	if !videoExt[strings.ToLower(filepath.Ext(video))] {
		return errors.New("Tohle není video (mp4, mov, mkv, webm).")
	}
	m.mu.Lock()
	if m.st.Running {
		m.mu.Unlock()
		return errors.New("Už se vyrábí, počkej na dokončení nebo dej Zastavit.")
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	m.set = set
	m.st = JobState{Running: true, Video: video, Step: "Začínám…", Started: time.Now()}
	m.mu.Unlock()
	go m.run(ctx, video, set)
	return nil
}

func (m *Maker) finish(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.st.Running = false
	m.st.Finished = time.Now()
	if err != nil {
		if errors.Is(err, context.Canceled) {
			m.st.Error = "Zastaveno."
		} else {
			m.st.Error = err.Error()
		}
		m.st.Step = "Chyba"
	} else {
		m.st.Step = "Hotovo"
		m.st.Progress = 1
	}
	m.cancel = nil
}

func (m *Maker) run(ctx context.Context, video string, set Settings) {
	err := m.analyseAndPick(ctx, video, set)
	if err == nil {
		err = m.renderAll(ctx)
	}
	if err == nil {
		m.logf("Hotovo za %s. Shorts jsou ve složce %s", time.Since(m.st.Started).Round(time.Second), m.st.OutDir)
	} else {
		m.logf("Chyba: %v", err)
	}
	m.finish(err)
}

func (m *Maker) analyseAndPick(ctx context.Context, video string, set Settings) error {
	m.step("Čtu video", 0.01)
	pr, err := probe(ctx, video)
	if err != nil {
		return err
	}
	m.logf("Video: %s (%d×%d, %s)", filepath.Base(video), pr.W, pr.H, (time.Duration(pr.Duration) * time.Second).String())

	subs := map[string][]Cue{}
	var found []string
	for lang, p := range findSubtitles(video) {
		cues, err := parseSRT(p)
		if err != nil || len(cues) == 0 {
			continue
		}
		subs[lang] = cues
		found = append(found, lang+" ("+filepath.Base(p)+")")
	}
	if len(found) == 0 {
		m.logf("Titulky (.srt) vedle videa jsem nenašel, Shorts budou bez titulků a místa vyberu podle zvuku a obrazu.")
	} else {
		m.logf("Titulky: %s", strings.Join(found, ", "))
	}
	main := subs[set.BurnLang]
	if main == nil {
		main = subs["cs"]
	}
	if main == nil {
		for _, l := range langs {
			if subs[l] != nil {
				main = subs[l]
				break
			}
		}
	}
	isSong := false
	switch set.Mode {
	case "pisen":
		isSong = true
	case "dil":
		isSong = false
	default:
		withSpk := 0
		for _, c := range main {
			if c.Speaker != "" {
				withSpk++
			}
		}
		isSong = len(main) == 0 || withSpk*3 < len(main)
	}
	if isSong {
		m.logf("Druh: písnička / klip (hledám refrén a nejsilnější místa).")
	} else {
		m.logf("Druh: díl seriálu (hledám nejvtipnější a nejrychlejší scény).")
	}

	m.step("Poslouchám zvuk", 0.04)
	db, err := loudness(ctx, video)
	if err != nil {
		return fmt.Errorf("analýza zvuku selhala: %v", err)
	}
	m.step("Hledám střihy v obraze", 0.08)
	cuts, err := sceneCuts(ctx, video, func(t float64) { m.step("Hledám střihy v obraze", 0.08+0.12*minf(1, t/pr.Duration)) })
	if err != nil {
		return err
	}
	m.logf("Analýza: %d střihů v obraze.", len(cuts))

	mat := &Material{Probe: pr, Subs: subs, Main: main, DB: db, Cuts: cuts, IsSong: isSong,
		Boost: strings.Split(set.Boost, "\n"), MinLen: set.MinLen, MaxLen: set.MaxLen, CutGaps: set.CutPauses && !isSong}
	if pr.Duration < set.MinLen+2 {
		mat.MinLen = maxf(5, pr.Duration-1)
		mat.MaxLen = pr.Duration
	}
	best, rest := pickClips(mat, set.Count)
	if len(best) == 0 {
		return errors.New("Nenašel jsem žádné vhodné místo. Zkus kratší minimální délku.")
	}
	if len(best) < set.Count {
		m.logf("Video je krátké, vešlo se jen %d Shorts bez opakování.", len(best))
	}

	base := strings.TrimSuffix(filepath.Base(video), filepath.Ext(video))
	key := videoKey(base)
	outDir := filepath.Join(filepath.Dir(video), set.OutDirName, key)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("nejde vytvořit složku %s: %v", outDir, err)
	}
	ep := episodeNumber(video)
	if isSong {
		ep = 0
	}
	var ls []string
	for _, l := range langs {
		if subs[l] != nil {
			ls = append(ls, l)
		}
	}
	m.mu.Lock()
	m.mat, m.rest, m.ep, m.name, m.key = mat, rest, ep, prettyName(base), key
	m.st.OutDir, m.st.IsSong, m.st.Langs = outDir, isSong, ls
	for i, c := range best {
		so := &ShortOut{N: i + 1, Clip: c, Status: "ceka", File: filepath.Join(outDir, fmt.Sprintf("Short-%s-%d.mp4", key, i+1))}
		m.st.Shorts = append(m.st.Shorts, so)
	}
	m.mu.Unlock()
	for _, s := range m.st.Shorts {
		m.logf("Short %d: %s–%s (%.0f s) – %s", s.N, clock(s.Clip.Start), clock(s.Clip.End), s.Clip.Dur(), s.Clip.Reason)
	}
	return nil
}

func clock(t float64) string { return fmt.Sprintf("%d:%02d", int(t)/60, int(t)%60) }

func (m *Maker) renderAll(ctx context.Context) error {
	n := len(m.st.Shorts)
	for i := 0; i < n; i++ {
		if err := m.renderOne(ctx, i, func(p float64) {
			m.step(fmt.Sprintf("Vyrábím Short %d z %d", i+1, n), 0.2+0.8*(float64(i)+p)/float64(n))
		}); err != nil {
			return err
		}
	}
	return m.writeTexts()
}

func (m *Maker) renderOne(ctx context.Context, i int, prog func(float64)) error {
	m.mu.Lock()
	so := m.st.Shorts[i]
	so.Status, so.Progress, so.Error = "vyrabim", 0, ""
	clip := so.Clip
	set, mat, ep, name := m.set, m.mat, m.ep, m.name
	isSong, src := m.st.IsSong, m.st.Video
	m.mu.Unlock()

	work := filepath.Join(dataDir(), "prace")
	if err := prepareWork(work); err != nil {
		return err
	}
	burn := mat.Subs[set.BurnLang]
	if burn == nil {
		burn = mat.Main
	}
	kicker := strings.ToUpper(set.Series)
	if ep > 0 {
		kicker += fmt.Sprintf(" • DÍL %d", ep)
	}
	endBig, endSmall, endName := `POKRAČOVÁNÍ\N▶ CELÝ DÍL`, "Jak to dopadne?", set.Series
	if isSong {
		kicker = "GYPSI VIBE • " + strings.ToUpper(name)
		endBig, endSmall, endName = `▶ CELÁ\NPÍSNIČKA`, "Chceš slyšet celou?", "Gypsi Vibe"
	}
	crop := set.CropSubs == "ano" || (set.CropSubs == "auto" && !isSong && len(mat.Subs) > 0)
	j := RenderJob{Src: src, Probe: mat.Probe, Clip: clip, Cues: burn, Kicker: kicker,
		EndBig: endBig, EndSmall: endSmall, EndName: endName, IsSong: isSong, CropSubs: crop,
		Frame: set.Frame, EndCard: set.EndCard, Bar: set.ProgressBar, WorkDir: work,
		Name: fmt.Sprintf("short%d", i+1), Out: so.File}
	m.logf("Vyrábím Short %d…", i+1)
	err := render(ctx, j, func(p float64) {
		m.mu.Lock()
		so.Progress = p
		m.mu.Unlock()
		if prog != nil {
			prog(p)
		}
	})
	m.mu.Lock()
	defer m.mu.Unlock()
	if err != nil {
		so.Status, so.Error = "chyba", err.Error()
		return err
	}
	so.Status, so.Progress = "hotovo", 1
	so.Version++
	// subtitles for YouTube in every language we have
	for lang, cues := range mat.Subs {
		sc := shortCues(cues, clip.Segs)
		if len(sc) > 0 {
			writeSRT(strings.TrimSuffix(so.File, ".mp4")+"."+lang+".srt", sc)
		}
	}
	so.Titles, so.Descs = texts(mat, clip, ep, name, set.Series, isSong)
	if !set.KeepTempFile {
		os.Remove(filepath.Join(work, j.Name+".graph.txt"))
		os.Remove(filepath.Join(work, j.Name+".ass"))
	}
	return nil
}

// prepareWork copies the fonts next to the .ass files so ffmpeg finds them by a simple relative path.
func prepareWork(work string) error {
	dst := filepath.Join(work, "fonty")
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	src := filepath.Join(exeDir(), "assets", "fonty")
	ents, err := os.ReadDir(src)
	if err != nil {
		return fmt.Errorf("chybí písma v %s", src)
	}
	for _, e := range ents {
		if !strings.HasSuffix(strings.ToLower(e.Name()), ".ttf") {
			continue
		}
		t := filepath.Join(dst, e.Name())
		if _, err := os.Stat(t); err == nil {
			continue
		}
		in, err := os.Open(filepath.Join(src, e.Name()))
		if err != nil {
			return err
		}
		out, err := os.Create(t)
		if err != nil {
			in.Close()
			return err
		}
		io.Copy(out, in)
		in.Close()
		out.Close()
	}
	return nil
}

// Rerender makes one Short again after a change (hook text, start/end, or another moment).
func (m *Maker) Rerender(i int, hook *string, start, end *float64, swap bool) error {
	m.mu.Lock()
	if m.st.Running {
		m.mu.Unlock()
		return errors.New("Ještě se vyrábí, chvilku počkej.")
	}
	if m.mat == nil || i < 0 || i >= len(m.st.Shorts) {
		m.mu.Unlock()
		return errors.New("Nejdřív vyrob Shorts.")
	}
	so := m.st.Shorts[i]
	c := so.Clip
	if swap {
		if len(m.rest) == 0 {
			m.mu.Unlock()
			return errors.New("Další vhodné místo už v tomhle videu není.")
		}
		var others []Clip
		for k, o := range m.st.Shorts {
			if k != i {
				others = append(others, o.Clip)
			}
		}
		found := -1
		for k, r := range m.rest {
			ok := true
			for _, o := range others {
				if r.Start < o.End+2 && o.Start < r.End+2 {
					ok = false
				}
			}
			if ok {
				found = k
				break
			}
		}
		if found < 0 {
			m.mu.Unlock()
			return errors.New("Další vhodné místo, které se nepřekrývá s ostatními, už není.")
		}
		old := c
		c = m.rest[found]
		m.rest = append(m.rest[:found], m.rest[found+1:]...)
		m.rest = append(m.rest, old)
	}
	if start != nil || end != nil {
		a, b := c.Start, c.End
		if start != nil {
			a = *start
		}
		if end != nil {
			b = *end
		}
		a = maxf(0, a)
		b = minf(m.mat.Probe.Duration, b)
		if b-a < 3 || b-a > 60 {
			m.mu.Unlock()
			return errors.New("Short musí mít 3 až 60 sekund.")
		}
		if clipBanned(m.mat, a, b) {
			m.mu.Unlock()
			return errors.New("V tomhle úseku je zakázaná hláška, vyber jiný.")
		}
		c.Start, c.End = a, b
		c.Segs = segments(m.mat.Main, a, b, m.mat.CutGaps)
	}
	if hook != nil {
		h := strings.TrimSpace(*hook)
		if hasBanned(h) {
			m.mu.Unlock()
			return errors.New("Háček obsahuje zakázanou hlášku.")
		}
		c.Hook = h
	}
	so.Clip = c
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	m.st.Running = true
	m.st.Error = ""
	m.st.Step = fmt.Sprintf("Vyrábím znovu Short %d", i+1)
	m.st.Progress = 0
	m.mu.Unlock()
	go func() {
		err := m.renderOne(ctx, i, func(p float64) { m.step(fmt.Sprintf("Vyrábím znovu Short %d", i+1), p) })
		if err == nil {
			err = m.writeTexts()
			m.logf("Short %d je hotový znovu.", i+1)
		}
		m.finish(err)
	}()
	return nil
}

// writeTexts saves titles, descriptions and the plan for every Short.
func (m *Maker) writeTexts() error {
	st := m.Snapshot()
	var b strings.Builder
	fmt.Fprintf(&b, "Shorts z videa: %s\r\nVyrobeno: %s (Gypsi Vibe Shorts %s)\r\n\r\n", filepath.Base(st.Video), time.Now().Format("2. 1. 2006 15:04"), appVersion)
	for _, s := range st.Shorts {
		fmt.Fprintf(&b, "==== Short %d: %s ====\r\n", s.N, filepath.Base(s.File))
		fmt.Fprintf(&b, "Z videa: %s–%s, délka %.0f s (%s)\r\n", clock(s.Clip.Start), clock(s.Clip.End), s.Clip.Dur(), s.Clip.Reason)
		for _, l := range langs {
			if t, ok := s.Titles[l]; ok {
				fmt.Fprintf(&b, "[%s] Název: %s\r\n[%s] Popis: %s\r\n", l, t, l, strings.ReplaceAll(s.Descs[l], "\n", "\r\n       "))
			}
		}
		b.WriteString("\r\n")
	}
	if err := os.WriteFile(filepath.Join(st.OutDir, "popisky.txt"), []byte("\ufeff"+b.String()), 0o644); err != nil {
		return err
	}
	j, _ := json.MarshalIndent(st.Shorts, "", "  ")
	return os.WriteFile(filepath.Join(st.OutDir, "shorts.json"), j, 0o644)
}

package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	sampleRate = 44100
	bytesPerS  = sampleRate * 4 // s16le stereo
	chunkBytes = bytesPerS / 50 // 20 ms
	audioLead  = 500 * time.Millisecond
)

type chunk struct {
	data  []byte
	track *Track
	first bool
	gen   int64
}

type HistoryItem struct {
	At    string `json:"at"`
	Title string `json:"title"`
}

type Engine struct {
	st   *store
	chat *chatWatcher

	mu          sync.Mutex
	state       string // stopped | preparing | live | reconnecting | test
	mode        string
	detail      string
	now         Track
	nextTitle   string
	startedAt   time.Time
	liveSince   time.Time
	reconnects  int
	history     []HistoryItem
	logs        []string
	cancel      context.CancelFunc
	done        chan struct{}
	trackCount  int
	lastTestOut string

	rel     *relays
	liveCtx context.Context

	gen atomic.Int64 // bumped on skip; older chunks are dropped

	posBytes atomic.Int64 // audio sent of the current song
	curDurMs atomic.Int64 // length of the current song

	curPl       atomic.Pointer[Playlist]
	countdownTo atomic.Int64 // unix ns of the moment a running countdown counts to (0 = none)
}

func newEngine(st *store) *Engine {
	e := &Engine{st: st, state: "stopped"}
	e.rel = newRelays(e)
	return e
}

func (e *Engine) logf(format string, a ...any) {
	line := time.Now().Format("15:04:05") + "  " + fmt.Sprintf(format, a...)
	e.mu.Lock()
	e.logs = append(e.logs, line)
	if len(e.logs) > 300 {
		e.logs = e.logs[len(e.logs)-300:]
	}
	e.mu.Unlock()
	appendLog(line)
}

func appendLog(line string) {
	p := filepath.Join(dataDir(), "radio.log")
	if st, err := os.Stat(p); err == nil && st.Size() > 5<<20 {
		os.Rename(p, p+".old")
	}
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err == nil {
		f.WriteString(line + "\n")
		f.Close()
	}
}

func (e *Engine) setState(s, detail string) {
	e.mu.Lock()
	e.state, e.detail = s, detail
	e.mu.Unlock()
}

func (e *Engine) Running() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.cancel != nil
}

// Start begins streaming. mode is "live" (YouTube) or "test" (30 s video file).
func (e *Engine) Start(mode string) error {
	c := e.st.get()
	if c.MusicDir == "" {
		return errors.New("Nejdřív vyber složku s hudbou.")
	}
	if n := len(scanFiles(c.MusicDir, audioExt)); n == 0 {
		return errors.New("Ve složce s hudbou nejsou žádné písně (mp3, wav, m4a, flac…).")
	}
	key := ""
	if mode == "live" {
		key = e.st.streamKey()
		if key == "" {
			return errors.New("Chybí klíč streamu z YouTube Studia. Vlož ho do nastavení a ulož.")
		}
	}
	e.mu.Lock()
	if e.cancel != nil {
		e.mu.Unlock()
		return errors.New("Rádio už běží.")
	}
	ctx, cancel := context.WithCancel(context.Background())
	e.cancel = cancel
	e.done = make(chan struct{})
	e.mode = mode
	e.startedAt = time.Now()
	e.liveSince = time.Time{}
	e.reconnects = 0
	e.mu.Unlock()
	go e.run(ctx, c, mode, key)
	return nil
}

func (e *Engine) Stop() {
	e.mu.Lock()
	cancel, done := e.cancel, e.done
	e.mu.Unlock()
	if cancel == nil {
		return
	}
	cancel()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
	}
}

func (e *Engine) Skip() {
	if e.Running() {
		e.gen.Add(1)
		e.logf("Přeskakuji písničku.")
	}
}

func (e *Engine) run(ctx context.Context, c Config, mode, key string) {
	defer func() {
		e.mu.Lock()
		e.cancel = nil
		e.state = "stopped"
		e.detail = ""
		e.liveCtx = nil
		close(e.done)
		e.mu.Unlock()
		e.rel.stopAll()
		allowSleep()
	}()
	preventSleep()

	e.setState("preparing", "Připravuji pozadí…")
	e.logf("Start (%s, %s).", map[string]string{"live": "vysílání na YouTube", "test": "zkušební video 30 s"}[mode], c.Quality)
	if err := prepareOverlayFiles(c); err != nil {
		e.logf("CHYBA: %v", err)
		return
	}
	bg, err := prepareBackground(ctx, c, func(s string) { e.setState("preparing", s) })
	if err != nil {
		if ctx.Err() == nil {
			e.logf("CHYBA: %v", err)
		}
		return
	}

	pl := newPlaylist(c)
	e.curPl.Store(pl)
	e.mu.Lock()
	e.trackCount = pl.Count()
	e.mu.Unlock()
	e.logf("Ve složce je %d písní. Pořadí: %s.", e.trackCount, map[bool]string{true: "náhodně", false: "podle názvu"}[c.Shuffle]+map[bool]string{true: ", v blocích podle stylů (podsložek)", false: ""}[c.StyleBlocks])

	if mode == "live" {
		e.mu.Lock()
		e.liveCtx = ctx
		e.mu.Unlock()
		e.rel.sync(ctx)
	}

	chunks := make(chan chunk, 250) // ~5 s of audio
	go e.produce(ctx, c, pl, chunks)

	backoff := 3 * time.Second
	for ctx.Err() == nil {
		began := time.Now()
		err := e.session(ctx, c, mode, key, bg, chunks, pl)
		if ctx.Err() != nil {
			break
		}
		if mode == "test" {
			if err != nil {
				e.logf("CHYBA zkušebního videa: %v", err)
			} else {
				e.logf("Zkušební video je hotové: %s", e.lastTestOut)
				openPath(e.lastTestOut)
			}
			break
		}
		if time.Since(began) > 2*time.Minute {
			backoff = 3 * time.Second
		}
		e.mu.Lock()
		e.reconnects++
		e.mu.Unlock()
		e.setState("reconnecting", fmt.Sprintf("Spojení spadlo, zkouším znovu za %d s…", int(backoff.Seconds())))
		e.logf("Spojení s YouTube přerušeno (%v). Nový pokus za %d s.", err, int(backoff.Seconds()))
		select {
		case <-ctx.Done():
		case <-time.After(backoff):
		}
		backoff *= 2
		if backoff > time.Minute {
			backoff = time.Minute
		}
	}
	e.logf("Rádio zastaveno.")
}

// produce decodes songs one after another into raw PCM chunks.
func (e *Engine) produce(ctx context.Context, c Config, pl *Playlist, out chan<- chunk) {
	for ctx.Err() == nil {
		tr := pl.Next()
		if tr == nil {
			e.logf("Ve složce s hudbou nic není, zkusím to za 10 s.")
			select {
			case <-ctx.Done():
				return
			case <-time.After(10 * time.Second):
			}
			continue
		}
		e.decode(ctx, c, tr, out)
	}
}

func (e *Engine) decode(ctx context.Context, c Config, tr *Track, out chan<- chunk) {
	gen := e.gen.Load()
	dctx, cancel := context.WithCancel(ctx)
	defer cancel()
	args := []string{"-hide_banner", "-nostdin", "-v", "error", "-i", tr.Path, "-vn", "-sn"}
	if c.Normalize {
		args = append(args, "-af", "loudnorm=I=-14:TP=-1.5:LRA=11")
	}
	args = append(args, "-ac", "2", "-ar", fmt.Sprint(sampleRate), "-f", "s16le", "pipe:1")
	cmd := exec.CommandContext(dctx, ffmpegPath(), args...)
	hideWindow(cmd)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return
	}
	var errBuf strings.Builder
	cmd.Stderr = &limitedWriter{w: &errBuf, n: 2000}
	if err := cmd.Start(); err != nil {
		e.logf("Nejde spustit ffmpeg: %v", err)
		time.Sleep(3 * time.Second)
		return
	}
	first := true
	r := bufio.NewReaderSize(stdout, 64<<10)
	for {
		buf := make([]byte, chunkBytes)
		n, err := io.ReadFull(r, buf)
		if n > 0 {
			n -= n % 4
			select {
			case out <- chunk{data: buf[:n], track: tr, first: first, gen: gen}:
				first = false
			case <-ctx.Done():
				return
			}
			if e.gen.Load() != gen { // skipped
				cancel()
				break
			}
		}
		if err != nil {
			break
		}
	}
	cmd.Wait()
	if first && ctx.Err() == nil && e.gen.Load() == gen {
		e.logf("Písničku nejde přehrát, přeskakuji: %s (%s)", filepath.Base(tr.Path), strings.TrimSpace(errBuf.String()))
	}
}

type limitedWriter struct {
	w io.Writer
	n int
}

func (l *limitedWriter) Write(p []byte) (int, error) {
	if l.n > 0 {
		k := len(p)
		if k > l.n {
			k = l.n
		}
		l.w.Write(p[:k])
		l.n -= k
	}
	return len(p), nil
}

func (e *Engine) announce(c Config, tr *Track, pl *Playlist) {
	rd := runDir()
	if tr.Jingle {
		return // keep the song title on screen during a jingle
	}
	next := pl.PeekTitle()
	updateText(filepath.Join(rd, "np.txt"), clip(tr.Title, 34))
	label := "TEĎ HRAJE"
	if tr.Style != "" {
		label += "  •  " + strings.ToUpper(clip(tr.Style, 40))
	}
	updateText(filepath.Join(rd, "label.txt"), label)
	if tr.Note != "" {
		updateText(filepath.Join(rd, "next.txt"), clip(tr.Note, 70))
	} else if next != "" {
		updateText(filepath.Join(rd, "next.txt"), "Další: "+clip(next, 70))
	} else {
		updateText(filepath.Join(rd, "next.txt"), " ")
	}
	e.mu.Lock()
	e.now = *tr
	e.nextTitle = next
	e.history = append([]HistoryItem{{At: time.Now().Format("15:04"), Title: tr.Title}}, e.history...)
	if len(e.history) > 100 {
		e.history = e.history[:100]
	}
	e.mu.Unlock()
	if tr.Style != "" {
		e.logf("Hraje (%s): %s", tr.Style, tr.Title)
	} else {
		e.logf("Hraje: %s", tr.Title)
	}
	f, err := os.OpenFile(filepath.Join(dataDir(), "historie.txt"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err == nil {
		fmt.Fprintf(f, "%s\t%s\n", time.Now().Format("2006-01-02 15:04:05"), tr.Title)
		f.Close()
	}
}

// session runs one ffmpeg encoder and feeds it audio in real time.
// It returns when ffmpeg exits, stalls, or the radio is stopped.
func (e *Engine) session(ctx context.Context, c Config, mode, key, bg string, chunks <-chan chunk, pl *Playlist) error {
	e.mu.Lock()
	e.liveSince = time.Time{}
	e.mu.Unlock()
	args := []string{"-hide_banner", "-nostdin", "-loglevel", "warning",
		"-f", "s16le", "-ar", fmt.Sprint(sampleRate), "-ch_layout", "stereo", "-thread_queue_size", "1024", "-i", "pipe:0",
		"-stream_loop", "-1", "-thread_queue_size", "64", "-i", bg}
	args = append(args, shadeInput()...)
	args = append(args,
		"-filter_complex", filterGraph(c), "-map", "[v]", "-map", "[aout]",
		"-c:v", "libx264", "-preset", "veryfast", "-b:v", c.videoBitrate(), "-maxrate", c.videoBitrate(),
		"-bufsize", doubleRate(c.videoBitrate()), "-g", "60", "-keyint_min", "60", "-sc_threshold", "0",
		"-pix_fmt", "yuv420p", "-color_range", "tv", "-r", "30",
		"-c:a", "aac", "-b:a", "160k", "-ar", fmt.Sprint(sampleRate),
		"-progress", "pipe:2", "-stats_period", "2")
	target := ""
	if mode == "test" {
		e.lastTestOut = filepath.Join(dataDir(), "zkusebni-video.mp4")
		args = append(args, "-t", "30", "-movflags", "+faststart", "-y", e.lastTestOut)
		target = "soubor"
	} else {
		url := strings.TrimRight(c.RTMPURL, "/") + "/" + key
		// YouTube first; its failure ends the session (and we reconnect).
		// The local copies for other platforms can never stop YouTube.
		outs := append([]string{"[f=flv:flvflags=no_duration_filesize:onfail=abort]" + url}, teeTargets()...)
		args = append(args, "-flags", "+global_header", "-f", "tee", strings.Join(outs, "|"))
		target = "YouTube"
	}

	sctx, cancel := context.WithCancel(ctx)
	defer cancel()
	cmd := exec.CommandContext(sctx, ffmpegPath(), args...)
	cmd.Dir = runDir()
	hideWindow(cmd)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("nejde spustit ffmpeg: %v", err)
	}
	e.logf("Kodér spuštěn, posílám na %s.", target)

	var lastProgress atomic.Int64
	lastProgress.Store(time.Now().UnixNano())
	var errTail []string
	var tailMu sync.Mutex
	exited := make(chan error, 1)
	go func() {
		sc := bufio.NewScanner(stderr)
		for sc.Scan() {
			line := sc.Text()
			if strings.HasPrefix(line, "progress=") {
				lastProgress.Store(time.Now().UnixNano())
				if mode == "live" {
					e.mu.Lock()
					if e.liveSince.IsZero() {
						e.liveSince = time.Now()
					}
					e.mu.Unlock()
				}
				continue
			}
			if strings.HasPrefix(line, "speed=") || (strings.Contains(line, "=") && !strings.Contains(line, " ")) {
				continue // other -progress keys
			}
			if key != "" {
				line = strings.ReplaceAll(line, key, "••••")
			}
			tailMu.Lock()
			errTail = append(errTail, line)
			if len(errTail) > 8 {
				errTail = errTail[1:]
			}
			tailMu.Unlock()
			e.logf("ffmpeg: %s", line)
		}
		exited <- cmd.Wait()
	}()

	if mode == "test" {
		e.setState("test", "Natáčím zkušební video (30 s)…")
	} else {
		e.setState("live", "")
	}

	start := time.Now()
	var written int64
	go e.overlayLoop(sctx, c, start)
	if c.ChatOverlay && e.chat != nil {
		go e.chat.display(sctx, c)
		go e.chat.voteLoop(sctx)
	}

	// exact-time jingles (special programs): loaded a minute ahead, then they
	// start at the exact second, cutting whatever plays
	var (
		ex       *timedJingle
		exBuf    []byte
		exPos    int
		exOn     bool
		exLoad   = make(chan []byte, 1)
		exAsked  bool
		exDone   time.Time
		exPolled time.Time
	)
	silence := make([]byte, chunkBytes)
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	watch := time.NewTicker(5 * time.Second)
	defer watch.Stop()

	fail := func(err error) error {
		cancel()
		stdin.Close()
		select {
		case <-exited:
		case <-time.After(5 * time.Second):
		}
		return err
	}

	for {
		select {
		case <-ctx.Done():
			return fail(nil)
		case err := <-exited:
			tailMu.Lock()
			t := strings.Join(errTail, " | ")
			tailMu.Unlock()
			if err == nil && mode == "test" {
				return nil
			}
			if err == nil {
				return errors.New("kodér skončil")
			}
			return fmt.Errorf("%v %s", err, t)
		case <-watch.C:
			if time.Since(time.Unix(0, lastProgress.Load())) > 45*time.Second {
				return fail(errors.New("kodér 45 s neodpovídá"))
			}
		case <-tick.C:
			if !exOn && time.Since(exPolled) > time.Second {
				exPolled = time.Now()
				if nx := pl.NextExact(maxTime(exDone, time.Now().Add(-2*time.Second))); nx != nil && time.Until(nx.At) < time.Minute {
					if ex == nil || ex.At != nx.At || ex.Path != nx.Path {
						ex, exBuf, exAsked = nx, nil, false
					}
					if !exAsked {
						exAsked = true
						go func(path string) { exLoad <- e.decodeAll(sctx, c, path) }(nx.Path)
					}
				}
			}
			select {
			case b := <-exLoad:
				if ex != nil && len(b) > 0 {
					exBuf = b
				}
			default:
			}
			due := int64((time.Since(start) + audioLead).Seconds() * bytesPerS)
			for written < due {
				var data []byte
				playAt := start.Add(time.Duration(float64(written) / bytesPerS * float64(time.Second)))
				if !exOn && ex != nil && exBuf != nil && !playAt.Before(ex.At) {
					exOn, exPos = true, 0
					e.gen.Add(1) // drop the song that was playing
					e.posBytes.Store(0)
					e.curDurMs.Store(int64(len(exBuf)) * 1000 / bytesPerS)
					if isCountdown(ex.Path) {
						e.countdownTo.Store(ex.At.Truncate(time.Minute).Add(time.Minute).UnixNano())
					}
					e.logf("Přesný čas %s: %s", ex.At.In(pragueLoc).Format("15:04:05"), filepath.Base(ex.Path))
				}
				if exOn {
					end := exPos + chunkBytes
					if end > len(exBuf) {
						end = len(exBuf)
					}
					data = exBuf[exPos:end]
					exPos = end
					if exPos >= len(exBuf) {
						exOn, exDone, ex, exBuf = false, ex.At, nil, nil
						e.countdownTo.Store(0)
					}
					if _, err := stdin.Write(data); err != nil {
						return fail(fmt.Errorf("zápis do kodéru: %v", err))
					}
					written += int64(len(data))
					e.posBytes.Add(int64(len(data)))
					continue
				}
				select {
				case ch := <-chunks:
					if ch.gen != e.gen.Load() {
						continue
					}
					if ch.first {
						e.posBytes.Store(0)
						e.curDurMs.Store(int64(ch.track.Dur * 1000))
						if !ch.track.Jingle {
							e.announce(c, ch.track, pl)
						}
					}
					data = ch.data
				default:
					data = silence // keeps the stream alive between songs
				}
				if _, err := stdin.Write(data); err != nil {
					return fail(fmt.Errorf("zápis do kodéru: %v", err))
				}
				written += int64(len(data))
				e.posBytes.Add(int64(len(data)))
			}
		}
	}
}

// overlayLoop keeps the clock, the call-to-action card and the song
// progress bar on screen up to date.
func (e *Engine) overlayLoop(ctx context.Context, c Config, start time.Time) {
	rd := runDir()
	t := time.NewTicker(250 * time.Millisecond)
	defer t.Stop()
	lastClock, lastBar, lastTime, lastCount, lastPrem := "", "", "", "", ""
	premFile := filepath.Join(c.JingleDir, "premiery.txt")
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		if to := e.countdownTo.Load(); to != 0 {
			target := time.Unix(0, to)
			left := time.Until(target)
			np, label := "", "ODPOČET DO PŮLNOCI"
			if left > 0 {
				np = fmt.Sprintf("%d", int(left.Seconds()+0.999))
			} else {
				np = "BACHTALO NEVO BERŠ!"
				label = fmt.Sprintf("ŠŤASTNÝ NOVÝ ROK %d", target.In(pragueLoc).Year())
			}
			if np != lastCount {
				updateText(filepath.Join(rd, "np.txt"), np)
				updateText(filepath.Join(rd, "label.txt"), label)
				updateText(filepath.Join(rd, "next.txt"), " ")
				lastCount = np
			}
		} else {
			lastCount = ""
		}
		if pr := premiereLine(time.Now(), loadPremieres(premFile)); pr != lastPrem {
			updateText(filepath.Join(rd, "prem.txt"), pr)
			lastPrem = pr
		}
		if ck := time.Now().Format("15:04"); ck != lastClock {
			updateText(filepath.Join(rd, "clock.txt"), ck)
			lastClock = ck
		}
		pos := float64(e.posBytes.Load())/bytesPerS - audioLead.Seconds()
		dur := float64(e.curDurMs.Load()) / 1000
		if bar := progressBar(pos, dur); bar != lastBar {
			updateText(filepath.Join(rd, "barfg.txt"), bar)
			lastBar = bar
		}
		tm := mmss(pos)
		if dur > 0 {
			tm += " / " + mmss(dur)
		}
		if tm != lastTime {
			updateText(filepath.Join(rd, "time.txt"), tm)
			lastTime = tm
		}
	}
}

// SettingsChanged lets running relays follow the new platform settings.
func (e *Engine) SettingsChanged() {
	e.mu.Lock()
	ctx := e.liveCtx
	e.mu.Unlock()
	if ctx != nil {
		e.rel.sync(ctx)
	}
}

func doubleRate(r string) string {
	var n int
	fmt.Sscanf(r, "%dk", &n)
	return fmt.Sprintf("%dk", n*2)
}

type State struct {
	State      string        `json:"state"`
	Mode       string        `json:"mode"`
	Detail     string        `json:"detail"`
	Now        string        `json:"now"`
	Next       string        `json:"next"`
	Uptime     int64         `json:"uptime"`
	LiveFor    int64         `json:"liveFor"`
	Reconnects int           `json:"reconnects"`
	Tracks     int           `json:"tracks"`
	History    []HistoryItem `json:"history"`
	Logs       []string      `json:"logs"`
	Dests      []DestState   `json:"dests"`
	Chat       string        `json:"chat"`
	ChatShown  int           `json:"chatShown"`
}

func (e *Engine) Snapshot() State {
	e.mu.Lock()
	defer e.mu.Unlock()
	s := State{State: e.state, Mode: e.mode, Detail: e.detail, Now: e.now.Title, Next: e.nextTitle,
		Reconnects: e.reconnects, Tracks: e.trackCount}
	if e.cancel != nil {
		s.Uptime = int64(time.Since(e.startedAt).Seconds())
		if !e.liveSince.IsZero() && e.state == "live" {
			s.LiveFor = int64(time.Since(e.liveSince).Seconds())
		}
	}
	h := e.history
	if len(h) > 30 {
		h = h[:30]
	}
	s.History = append([]HistoryItem{}, h...)
	l := e.logs
	if len(l) > 80 {
		l = l[len(l)-80:]
	}
	s.Logs = append([]string{}, l...)
	s.Dests = e.rel.snapshot()
	if e.chat != nil {
		s.Chat, s.ChatShown = e.chat.snapshot()
	}
	return s
}

func maxTime(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

// decodeAll decodes a whole (short) file to PCM in memory.
func (e *Engine) decodeAll(ctx context.Context, c Config, path string) []byte {
	args := []string{"-hide_banner", "-nostdin", "-v", "error", "-i", path, "-vn", "-sn"}
	if c.Normalize {
		args = append(args, "-af", "loudnorm=I=-14:TP=-1.5:LRA=11")
	}
	args = append(args, "-ac", "2", "-ar", fmt.Sprint(sampleRate), "-f", "s16le", "pipe:1")
	cmd := exec.CommandContext(ctx, ffmpegPath(), args...)
	hideWindow(cmd)
	out, err := cmd.Output()
	if err != nil {
		e.logf("Nejde načíst %s: %v", filepath.Base(path), err)
		return nil
	}
	return out[:len(out)-len(out)%4]
}

// isLive reports whether a live (not test) broadcast is running.
func (e *Engine) isLive() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.mode == "live" && e.cancel != nil
}

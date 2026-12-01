package main

import (
	"bufio"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Extra platforms (Facebook, Instagram, TikTok…). The main encoder sends
// one finished copy of the stream to a local UDP port per slot. A small
// relay ffmpeg per platform copies it (no re-encoding, almost no CPU) to
// that platform. A relay can fail, restart or be switched on and off
// without touching the YouTube stream.

const (
	destSlots    = 3
	destBasePort = 47821
)

type Dest struct {
	Name         string  `json:"name"`
	URL          string  `json:"url"`
	KeyEnc       string  `json:"keyEnc,omitempty"`
	Enabled      bool    `json:"enabled"`
	RestartHours float64 `json:"restartHours"` // 0 = never
}

func defaultDests() []Dest {
	return []Dest{
		{Name: "Facebook", URL: "rtmps://live-api-s.facebook.com:443/rtmp/", RestartHours: 7.9},
		{Name: "Instagram", URL: ""},
		{Name: "TikTok", URL: ""},
	}
}

func fixDests(ds []Dest) []Dest {
	d := defaultDests()
	for i := range d {
		if i < len(ds) {
			d[i] = ds[i]
		}
		if d[i].Name == "" {
			d[i].Name = defaultDests()[i].Name
		}
		if d[i].RestartHours < 0 {
			d[i].RestartHours = 0
		}
		if d[i].RestartHours > 0 && d[i].RestartHours < 0.5 {
			d[i].RestartHours = 0.5
		}
		d[i].URL = strings.TrimSpace(d[i].URL)
	}
	return d
}

func destPort(i int) int { return destBasePort + i }

// teeTargets returns the extra tee outputs for the main encoder.
func teeTargets() []string {
	var t []string
	for i := 0; i < destSlots; i++ {
		t = append(t, fmt.Sprintf("[f=mpegts:onfail=ignore:bsfs/v=dump_extra]udp://127.0.0.1:%d?pkt_size=1316", destPort(i)))
	}
	return t
}

type DestState struct {
	Name     string `json:"name"`
	State    string `json:"state"` // off | connecting | live | waiting | nokey
	Detail   string `json:"detail"`
	LiveFor  int64  `json:"liveFor"`
	Restarts int    `json:"restarts"`
}

type relay struct {
	mu        sync.Mutex
	state     string
	detail    string
	liveSince time.Time
	restarts  int
	cancel    context.CancelFunc
	sig       string // what it was started with (to notice changes)
}

type relays struct {
	e     *Engine
	mu    sync.Mutex
	slots [destSlots]*relay
}

func newRelays(e *Engine) *relays {
	r := &relays{e: e}
	for i := range r.slots {
		r.slots[i] = &relay{state: "off"}
	}
	return r
}

// sync starts, stops or restarts relays to match the saved settings.
// Called when the radio goes live and whenever settings are saved.
func (r *relays) sync(ctx context.Context) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c := r.e.st.get()
	for i := 0; i < destSlots; i++ {
		d := c.Dests[i]
		rl := r.slots[i]
		want := ""
		key := ""
		if ctx != nil && ctx.Err() == nil && d.Enabled && d.URL != "" && d.KeyEnc != "" {
			key, _ = unprotect(d.KeyEnc)
			if key != "" {
				want = fmt.Sprintf("%s|%s|%s|%g", d.Name, d.URL, d.KeyEnc, d.RestartHours)
			}
		}
		rl.mu.Lock()
		same := rl.sig == want && (want == "" || rl.cancel != nil)
		rl.mu.Unlock()
		if !same {
			r.stopSlot(i)
		}
		if want == "" {
			rl.mu.Lock()
			rl.state, rl.detail = "off", ""
			if ctx != nil && ctx.Err() == nil && d.Enabled {
				rl.state, rl.detail = "nokey", "Chybí adresa serveru nebo klíč streamu."
			}
			rl.mu.Unlock()
			continue
		}
		if same {
			continue
		}
		rctx, cancel := context.WithCancel(ctx)
		rl.mu.Lock()
		rl.cancel, rl.sig, rl.restarts = cancel, want, 0
		rl.state, rl.detail, rl.liveSince = "connecting", "Připojuji…", time.Time{}
		rl.mu.Unlock()
		go r.loop(rctx, i, d, key)
	}
}

func (r *relays) stopSlot(i int) {
	rl := r.slots[i]
	rl.mu.Lock()
	if rl.cancel != nil {
		rl.cancel()
	}
	rl.cancel, rl.sig = nil, ""
	rl.state, rl.detail, rl.liveSince = "off", "", time.Time{}
	rl.mu.Unlock()
}

func (r *relays) stopAll() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.slots {
		r.stopSlot(i)
	}
}

func (r *relays) set(i int, state, detail string) {
	rl := r.slots[i]
	rl.mu.Lock()
	if rl.state != state {
		rl.liveSince = time.Time{}
		if state == "live" {
			rl.liveSince = time.Now()
		}
	}
	rl.state, rl.detail = state, detail
	rl.mu.Unlock()
}

func (r *relays) loop(ctx context.Context, i int, d Dest, key string) {
	backoff := 5 * time.Second
	first := true
	for ctx.Err() == nil {
		if !first {
			r.slots[i].mu.Lock()
			r.slots[i].restarts++
			r.slots[i].mu.Unlock()
		}
		first = false
		began := time.Now()
		planned, err := r.push(ctx, i, d, key)
		if ctx.Err() != nil {
			return
		}
		if planned {
			r.e.logf("%s: plánovaný restart vysílání (limit platformy).", d.Name)
			r.set(i, "connecting", "Plánovaný restart…")
			sleepCtx(ctx, 3*time.Second)
			backoff = 5 * time.Second
			continue
		}
		if time.Since(began) > 2*time.Minute {
			backoff = 5 * time.Second
		}
		r.e.logf("%s: spojení přerušeno (%v). Nový pokus za %d s. YouTube běží dál.", d.Name, err, int(backoff.Seconds()))
		r.set(i, "waiting", fmt.Sprintf("Spojení spadlo, zkouším znovu za %d s…", int(backoff.Seconds())))
		sleepCtx(ctx, backoff)
		backoff *= 2
		if backoff > 2*time.Minute {
			backoff = 2 * time.Minute
		}
	}
}

func sleepCtx(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

// push runs one relay ffmpeg. planned=true means it ended because of the
// scheduled restart.
func (r *relays) push(ctx context.Context, i int, d Dest, key string) (planned bool, err error) {
	in := fmt.Sprintf("udp://127.0.0.1:%d?fifo_size=100000&overrun_nonfatal=1&timeout=20000000", destPort(i))
	out := strings.TrimRight(d.URL, "/") + "/" + key
	args := []string{"-hide_banner", "-nostdin", "-loglevel", "warning",
		"-fflags", "+genpts+discardcorrupt", "-analyzeduration", "3000000", "-probesize", "5000000",
		"-i", in, "-map", "0:v:0", "-map", "0:a:0", "-c", "copy",
		"-progress", "pipe:2", "-stats_period", "2",
		"-f", "flv", "-flvflags", "no_duration_filesize", out}
	pctx, cancel := context.WithCancel(ctx)
	defer cancel()
	cmd := exec.CommandContext(pctx, ffmpegPath(), args...)
	cmd.Dir = runDir()
	hideWindow(cmd)
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return false, err
	}
	if err := cmd.Start(); err != nil {
		return false, fmt.Errorf("nejde spustit ffmpeg: %v", err)
	}
	r.set(i, "connecting", "Připojuji…")
	var lastProgress atomic.Int64
	lastProgress.Store(time.Now().UnixNano())
	var tail []string
	var tailMu sync.Mutex
	exited := make(chan error, 1)
	go func() {
		sc := bufio.NewScanner(stderr)
		announced := false
		for sc.Scan() {
			line := sc.Text()
			if strings.HasPrefix(line, "progress=") {
				lastProgress.Store(time.Now().UnixNano())
				if !announced {
					announced = true
					r.set(i, "live", "")
					r.e.logf("%s: vysílám.", d.Name)
				}
				continue
			}
			if strings.HasPrefix(line, "speed=") || (strings.Contains(line, "=") && !strings.Contains(line, " ")) {
				continue
			}
			line = strings.ReplaceAll(line, key, "••••")
			tailMu.Lock()
			tail = append(tail, line)
			if len(tail) > 4 {
				tail = tail[1:]
			}
			tailMu.Unlock()
		}
		exited <- cmd.Wait()
	}()
	var deadline <-chan time.Time
	if d.RestartHours > 0 {
		deadline = time.After(time.Duration(d.RestartHours * float64(time.Hour)))
	}
	watch := time.NewTicker(5 * time.Second)
	defer watch.Stop()
	stop := func() {
		cancel()
		select {
		case <-exited:
		case <-time.After(5 * time.Second):
		}
	}
	for {
		select {
		case <-ctx.Done():
			stop()
			return false, nil
		case <-deadline:
			stop()
			return true, nil
		case <-watch.C:
			if time.Since(time.Unix(0, lastProgress.Load())) > 45*time.Second {
				stop()
				return false, fmt.Errorf("45 s bez odezvy")
			}
		case err := <-exited:
			tailMu.Lock()
			t := strings.Join(tail, " | ")
			tailMu.Unlock()
			if err == nil {
				return false, fmt.Errorf("skončilo %s", t)
			}
			return false, fmt.Errorf("%v %s", err, t)
		}
	}
}

func (r *relays) snapshot() []DestState {
	c := r.e.st.get()
	out := make([]DestState, destSlots)
	for i := 0; i < destSlots; i++ {
		rl := r.slots[i]
		rl.mu.Lock()
		out[i] = DestState{Name: c.Dests[i].Name, State: rl.state, Detail: rl.detail, Restarts: rl.restarts}
		if !rl.liveSince.IsZero() {
			out[i].LiveFor = int64(time.Since(rl.liveSince).Seconds())
		}
		rl.mu.Unlock()
	}
	return out
}

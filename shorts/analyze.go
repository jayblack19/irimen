package main

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type Probe struct {
	Duration float64
	W, H     int
	HasAudio bool
}

func probe(ctx context.Context, path string) (Probe, error) {
	cmd := exec.CommandContext(ctx, ffprobePath(), "-v", "error", "-print_format", "json", "-show_streams", "-show_format", path)
	hideWindow(cmd)
	out, err := cmd.Output()
	if err != nil {
		return Probe{}, fmt.Errorf("video nejde přečíst (%v)", err)
	}
	var r struct {
		Streams []struct {
			Type string `json:"codec_type"`
			W    int    `json:"width"`
			H    int    `json:"height"`
		} `json:"streams"`
		Format struct {
			Duration string `json:"duration"`
		} `json:"format"`
	}
	if err := json.Unmarshal(out, &r); err != nil {
		return Probe{}, err
	}
	var p Probe
	p.Duration, _ = strconv.ParseFloat(r.Format.Duration, 64)
	for _, s := range r.Streams {
		if s.Type == "video" && p.W == 0 {
			p.W, p.H = s.W, s.H
		}
		if s.Type == "audio" {
			p.HasAudio = true
		}
	}
	if p.W == 0 || p.Duration <= 0 {
		return p, fmt.Errorf("v souboru není video")
	}
	return p, nil
}

const loudStep = 0.1 // seconds per loudness value

// loudness returns the audio level in dB for every 0.1 s.
func loudness(ctx context.Context, path string) ([]float64, error) {
	const sr = 8000
	cmd := exec.CommandContext(ctx, ffmpegPath(), "-v", "error", "-i", path, "-vn", "-ac", "1", "-ar", strconv.Itoa(sr), "-f", "s16le", "-")
	hideWindow(cmd)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	n := int(sr * loudStep)
	buf := make([]byte, n*2)
	var db []float64
	r := bufio.NewReaderSize(out, 1<<16)
	for {
		k, err := io.ReadFull(r, buf)
		if k > 1 {
			var sum float64
			cnt := k / 2
			for i := 0; i < cnt; i++ {
				v := float64(int16(binary.LittleEndian.Uint16(buf[2*i:]))) / 32768
				sum += v * v
			}
			rms := math.Sqrt(sum / float64(cnt))
			db = append(db, 20*math.Log10(rms+1e-6))
		}
		if err != nil {
			break
		}
	}
	if err := cmd.Wait(); err != nil && ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return db, nil
}

var ptsRe = regexp.MustCompile(`pts_time:([0-9.]+)`)

// sceneCuts returns times where the picture changes (camera cuts).
func sceneCuts(ctx context.Context, path string, onProgress func(t float64)) ([]float64, error) {
	cmd := exec.CommandContext(ctx, ffmpegPath(), "-hide_banner", "-nostats", "-i", path, "-an", "-sn",
		"-vf", "fps=10,scale=160:-2,select='gt(scene,0.30)',showinfo", "-f", "null", "-")
	hideWindow(cmd)
	errp, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	var cuts []float64
	sc := bufio.NewScanner(errp)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		l := sc.Text()
		if !strings.Contains(l, "Parsed_showinfo") {
			continue
		}
		if m := ptsRe.FindStringSubmatch(l); m != nil {
			t, _ := strconv.ParseFloat(m[1], 64)
			cuts = append(cuts, t)
			if onProgress != nil {
				onProgress(t)
			}
		}
	}
	if err := cmd.Wait(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("analýza obrazu selhala: %v", err)
	}
	sort.Float64s(cuts)
	return cuts, nil
}

// meanDB is the average level in [a,b].
func meanDB(db []float64, a, b float64) (mean, peak float64) {
	i0, i1 := int(a/loudStep), int(b/loudStep)
	if i0 < 0 {
		i0 = 0
	}
	if i1 > len(db) {
		i1 = len(db)
	}
	if i1 <= i0 {
		return -60, -60
	}
	peak = -120
	var s float64
	for _, v := range db[i0:i1] {
		if v < -60 {
			v = -60
		}
		s += v
		if v > peak {
			peak = v
		}
	}
	return s / float64(i1-i0), peak
}

func countIn(ts []float64, a, b float64) int {
	n := 0
	for _, t := range ts {
		if t >= a && t < b {
			n++
		}
	}
	return n
}

func stats(xs []float64) (mean, sd float64) {
	if len(xs) == 0 {
		return 0, 1
	}
	for _, x := range xs {
		mean += x
	}
	mean /= float64(len(xs))
	for _, x := range xs {
		sd += (x - mean) * (x - mean)
	}
	sd = math.Sqrt(sd / float64(len(xs)))
	if sd < 1e-6 {
		sd = 1
	}
	return
}

package main

import (
	"bufio"
	"context"
	"crypto/sha1"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func exeDir() string {
	p, err := os.Executable()
	if err != nil {
		return "."
	}
	p, _ = filepath.EvalSymlinks(p)
	return filepath.Dir(p)
}

func findTool(name string) string {
	exe := name
	if isWindows {
		exe += ".exe"
	}
	for _, c := range []string{filepath.Join(exeDir(), "ffmpeg", exe), filepath.Join(exeDir(), exe)} {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return exe // fall back to PATH
}

func ffmpegPath() string  { return findTool("ffmpeg") }
func ffprobePath() string { return findTool("ffprobe") }

func assetsDir() string {
	for _, c := range []string{filepath.Join(exeDir(), "assets"), "assets"} {
		if st, err := os.Stat(c); err == nil && st.IsDir() {
			if a, err := filepath.Abs(c); err == nil {
				return a
			}
			return c
		}
	}
	return filepath.Join(exeDir(), "assets")
}

func runDir() string {
	d := filepath.Join(dataDir(), "run")
	os.MkdirAll(d, 0o755)
	return d
}

func cacheDir() string {
	d := filepath.Join(dataDir(), "cache")
	os.MkdirAll(d, 0o755)
	return d
}

// writeText replaces a file atomically. drawtext re-reads it every frame,
// and on Windows the rename can briefly fail while ffmpeg has it open.
func writeText(path, text string) {
	tmp := path + ".new"
	if os.WriteFile(tmp, []byte(text), 0o644) != nil {
		return
	}
	for i := 0; i < 50; i++ {
		if os.Rename(tmp, path) == nil {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func clip(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= n {
		return string(r)
	}
	return strings.TrimSpace(string(r[:n-1])) + "…"
}

// prepareOverlayFiles copies fonts and writes the text files the
// filter graph reads (relative paths avoid Windows path escaping).
func prepareOverlayFiles(c Config) error {
	rd := runDir()
	for _, f := range []string{"Anton-Regular.ttf", "DejaVuSans-Bold.ttf"} {
		b, err := os.ReadFile(filepath.Join(assetsDir(), "fonty", f))
		if err != nil {
			return fmt.Errorf("chybí písmo %s: %v", f, err)
		}
		os.WriteFile(filepath.Join(rd, f), b, 0o644)
	}
	writeText(filepath.Join(rd, "station.txt"), clip(strings.ToUpper(c.StationName), 32))
	writeText(filepath.Join(rd, "tagline.txt"), clip(c.Tagline, 60))
	if _, err := os.Stat(filepath.Join(rd, "np.txt")); err != nil {
		writeText(filepath.Join(rd, "np.txt"), clip(c.StationName, 44))
	}
	writeText(filepath.Join(rd, "label.txt"), "TEĎ HRAJE")
	if _, err := os.Stat(filepath.Join(rd, "next.txt")); err != nil {
		writeText(filepath.Join(rd, "next.txt"), " ")
	}
	return nil
}

// filterGraph builds the live look: background, gold/pink waveform,
// station name, pulsing LIVE badge and now-playing / next lines.
// Input 0 = audio, input 1 = background video, input 2 = shade overlay (stin.png).
func filterGraph(c Config) string {
	W, H := c.size()
	s := float64(H) / 720.0
	px := func(v float64) int { return int(v*s + 0.5) }
	waveH := px(44)
	g := []string{
		fmt.Sprintf("[1:v]scale=%d:%d:force_original_aspect_ratio=increase,crop=%d:%d,setsar=1,fps=30,scale=out_range=tv,format=yuv420p[bg0]", W, H, W, H),
		"[0:a]asplit=2[aout][aviz]",
		fmt.Sprintf("[aviz]showwaves=s=%dx%d:mode=cline:rate=30:scale=sqrt:draw=full:colors=0xFFC83D|0xFF4FA3,format=rgba,colorchannelmixer=aa=0.7[wave]", W, waveH),
		fmt.Sprintf("[2:v]scale=%d:%d,format=rgba[shade]", W, H),
		"[bg0][shade]overlay=0:0:eof_action=repeat:format=auto[bg1]",
		fmt.Sprintf("[bg1][wave]overlay=x=0:y=H-h-%d:format=auto[bg2]", px(4)),
	}
	dt := func(font, file string, size int, color string, x, y string, extra string) string {
		return fmt.Sprintf("drawtext=fontfile=%s:textfile=%s:reload=1:expansion=none:fontsize=%d:fontcolor=%s:x=%s:y=%s:shadowcolor=black@0.7:shadowx=%d:shadowy=%d%s",
			font, file, size, color, x, y, px(2), px(2), extra)
	}
	texts := []string{
		dt("Anton-Regular.ttf", "station.txt", px(44), "0xFFC83D", strconv.Itoa(px(36)), strconv.Itoa(px(14)), ""),
		dt("DejaVuSans-Bold.ttf", "tagline.txt", px(19), "white", strconv.Itoa(px(38)), strconv.Itoa(px(66)), ""),
		// LIVE badge (static box) + pulsing dot
		fmt.Sprintf("drawbox=x=iw-%d:y=%d:w=%d:h=%d:color=0xE0192E@0.92:t=fill", px(170), px(26), px(134), px(44)),
		fmt.Sprintf("drawtext=fontfile=DejaVuSans-Bold.ttf:text='ŽIVĚ':fontsize=%d:fontcolor=white:x=w-%d:y=%d", px(24), px(122), px(34)),
		fmt.Sprintf("drawtext=fontfile=DejaVuSans-Bold.ttf:text='●':fontsize=%d:fontcolor=white:alpha='0.35+0.65*abs(sin(t*2.6))':x=w-%d:y=%d", px(24), px(156), px(33)),
		fmt.Sprintf("drawtext=fontfile=DejaVuSans-Bold.ttf:textfile=label.txt:reload=1:expansion=none:fontsize=%d:fontcolor=0xFFC83D:shadowcolor=black@0.8:shadowx=2:shadowy=2:x=%d:y=h-%d", px(20), px(38), px(170)),
		dt("Anton-Regular.ttf", "np.txt", px(54), "white", strconv.Itoa(px(36)), "h-"+strconv.Itoa(px(144)), ""),
		dt("DejaVuSans-Bold.ttf", "next.txt", px(18), "0xDDDDDD", strconv.Itoa(px(38)), "h-"+strconv.Itoa(px(70)), ""),
	}
	g = append(g, "[bg2]"+strings.Join(texts, ",")+",scale=out_range=tv,format=yuv420p[v]")
	return strings.Join(g, ";")
}

// ---------- background loop (slideshow with slow camera moves) ----------

var transitions = []string{"fade", "smoothleft", "circleopen", "dissolve", "slideup", "fadeblack", "smoothright", "radial"}

func backgroundImages(c Config) []string {
	imgs := scanFiles(c.ImagesDir, imageExt)
	if len(imgs) == 0 {
		imgs = scanFiles(filepath.Join(assetsDir(), "pozadi"), imageExt)
	}
	if len(imgs) > 40 {
		imgs = imgs[:40]
	}
	return imgs
}

func backgroundKey(c Config, imgs []string) string {
	h := sha1.New()
	W, H := c.size()
	fmt.Fprintf(h, "v4|%dx%d|%d|", W, H, c.SlideSeconds)
	for _, p := range imgs {
		st, _ := os.Stat(p)
		if st != nil {
			fmt.Fprintf(h, "%s|%d|%d|", p, st.Size(), st.ModTime().Unix())
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil))[:16]
}

// prepareBackground returns a video file that loops forever under the
// overlays. A chosen video is used directly; images are rendered once
// into a slideshow and cached.
func prepareBackground(ctx context.Context, c Config, progress func(string)) (string, error) {
	if c.BgVideo != "" {
		if _, err := os.Stat(c.BgVideo); err == nil {
			return c.BgVideo, nil
		}
	}
	imgs := backgroundImages(c)
	if len(imgs) == 0 {
		return "", fmt.Errorf("nenašel jsem žádné obrázky pro pozadí")
	}
	out := filepath.Join(cacheDir(), "pozadi_"+backgroundKey(c, imgs)+".mp4")
	if st, err := os.Stat(out); err == nil && st.Size() > 10000 {
		return out, nil
	}
	W, H := c.size()
	D := float64(c.SlideSeconds)
	if len(imgs) == 1 {
		D = 60
	}
	frames := int(D * 30)
	X := 1.0 // crossfade length
	var args []string
	args = append(args, "-hide_banner", "-nostdin", "-y")
	var fg []string
	for i, img := range imgs {
		args = append(args, "-i", img)
		// big canvas so the slow zoom/pan stays smooth after downscaling
		zin := i%2 == 0
		z := fmt.Sprintf("1+0.14*on/%d", frames)
		if !zin {
			z = fmt.Sprintf("1.14-0.14*on/%d", frames)
		}
		dirs := []string{"0.5", "0.35+0.3*on/%d", "0.65-0.3*on/%d"}
		xe := dirs[i%3]
		ye := dirs[(i+1)%3]
		if strings.Contains(xe, "%d") {
			xe = fmt.Sprintf(xe, frames)
		}
		if strings.Contains(ye, "%d") {
			ye = fmt.Sprintf(ye, frames)
		}
		fg = append(fg, fmt.Sprintf(
			"[%d:v]scale=%d:%d:force_original_aspect_ratio=increase,crop=%d:%d,setsar=1,zoompan=z='%s':x='(iw-iw/zoom)*(%s)':y='(ih-ih/zoom)*(%s)':d=%d:s=%dx%d:fps=30,scale=out_range=tv,format=yuv420p[s%d]",
			i, W*3, H*3, W*3, H*3, z, xe, ye, frames, W, H, i))
	}
	last := "s0"
	for i := 1; i < len(imgs); i++ {
		off := float64(i) * (D - X)
		lbl := fmt.Sprintf("x%d", i)
		fg = append(fg, fmt.Sprintf("[%s][s%d]xfade=transition=%s:duration=%.1f:offset=%.2f[%s]", last, i, transitions[(i-1)%len(transitions)], X, off, lbl))
		last = lbl
	}
	total := float64(len(imgs))*(D-X) + X
	tmp := out + ".part.mp4"
	args = append(args, "-filter_complex", strings.Join(fg, ";"), "-map", "["+last+"]",
		"-c:v", "libx264", "-preset", "veryfast", "-crf", "23", "-g", "60", "-pix_fmt", "yuv420p", "-color_range", "tv", "-an",
		"-progress", "pipe:2", "-stats_period", "1", tmp)
	cmd := exec.CommandContext(ctx, ffmpegPath(), args...)
	hideWindow(cmd)
	stderr, _ := cmd.StderrPipe()
	if err := cmd.Start(); err != nil {
		return "", err
	}
	var tail []string
	re := regexp.MustCompile(`out_time_us=(\d+)`)
	sc := bufio.NewScanner(stderr)
	for sc.Scan() {
		line := sc.Text()
		if m := re.FindStringSubmatch(line); m != nil {
			us, _ := strconv.ParseFloat(m[1], 64)
			pct := int(us / 1e6 / total * 100)
			if pct > 100 {
				pct = 100
			}
			progress(fmt.Sprintf("Připravuji pozadí z %d obrázků… %d %%", len(imgs), pct))
		} else if !strings.Contains(line, "=") {
			tail = append(tail, line)
			if len(tail) > 15 {
				tail = tail[1:]
			}
		}
	}
	io.Copy(io.Discard, stderr)
	if err := cmd.Wait(); err != nil {
		os.Remove(tmp)
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", fmt.Errorf("příprava pozadí selhala: %v\n%s", err, strings.Join(tail, "\n"))
	}
	if err := os.Rename(tmp, out); err != nil {
		return "", err
	}
	// drop older cached backgrounds
	old, _ := filepath.Glob(filepath.Join(cacheDir(), "pozadi_*.mp4"))
	for _, f := range old {
		if f != out {
			os.Remove(f)
		}
	}
	return out, nil
}

// renderPreview makes one still frame of the live look (with a test tone).
func renderPreview(c Config, outPng string) error {
	if err := prepareOverlayFiles(c); err != nil {
		return err
	}
	bg := c.BgVideo
	var bgArgs []string
	if bg != "" {
		bgArgs = []string{"-ss", "3", "-i", bg}
	} else {
		imgs := backgroundImages(c)
		if len(imgs) == 0 {
			return fmt.Errorf("žádné obrázky pro pozadí")
		}
		bgArgs = []string{"-loop", "1", "-i", imgs[0]}
	}
	args := []string{"-hide_banner", "-nostdin", "-y", "-v", "error",
		"-f", "lavfi", "-i", "aevalsrc=0.6*sin(2*PI*220*t)*sin(2*PI*1.3*t)|0.6*sin(2*PI*330*t)*cos(2*PI*0.9*t):s=44100:d=3"}
	args = append(args, bgArgs...)
	args = append(args, shadeInput()...)
	args = append(args, "-filter_complex", filterGraph(c)+";[aout]anullsink", "-map", "[v]", "-t", "1.5", "-update", "1", "-frames:v", "40", outPng)
	cmd := exec.Command(ffmpegPath(), args...)
	cmd.Dir = runDir()
	hideWindow(cmd)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func shadeInput() []string {
	return []string{"-i", filepath.Join(assetsDir(), "stin.png")}
}

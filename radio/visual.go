package main

import (
	"bufio"
	"context"
	"crypto/sha1"
	_ "embed"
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

// Text files that ffmpeg's drawtext re-reads every frame (reload=1).
// On Windows ffmpeg memory-maps the file for each read. Replacing it
// (rename) failed with "Permission denied", and rewriting it truncated it
// to zero bytes for a moment ("could not be read or is empty"); both
// stopped the encoder. So every such file has a fixed size: it is created
// once, before ffmpeg starts, padded with spaces, and later updates only
// overwrite its bytes in place. It is never emptied, shrunk or replaced.
var textSlots = map[string]int{
	"np.txt": 192, "label.txt": 160, "next.txt": 352,
	"barfg.txt": 128, "time.txt": 32, "clock.txt": 8,
	"chatn.txt": 128, "chatm.txt": 192, "supn.txt": 128, "supm.txt": 192,
	"supnh.txt": 128, "supmh.txt": 192, "supb.txt": 96, "supk.txt": 96, "supf.txt": 8,
	"support.txt": 160, "support2.txt": 160, "vote.txt": 160, "stats.txt": 128, "prem.txt": 160,
}

// nulPadded files are padded with NUL bytes instead of spaces: drawtext
// stops at the first NUL, so the text width (tw) is the real width and an
// empty file has tw=0, which the filter graph uses to hide the box.
func nulPadded(name string) bool {
	for _, p := range []string{"chat", "sup", "vote", "stats", "prem"} {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

func padText(name, text string) []byte {
	pad := byte(' ')
	if nulPadded(name) {
		pad = 0
	} else if text == "" {
		text = " "
	}
	n, ok := textSlots[name]
	if !ok {
		return []byte(text)
	}
	b := []byte(text)
	for len(b) > n { // cut on a rune boundary
		r := []rune(string(b))
		b = []byte(string(r[:len(r)-1]))
	}
	out := make([]byte, n)
	copy(out, b)
	for i := len(b); i < n; i++ {
		out[i] = pad
	}
	return out
}

// writeText creates or replaces a text file. Only call it while no
// encoder is running (prepareOverlayFiles).
func writeText(path, text string) {
	os.WriteFile(path, padText(filepath.Base(path), text), 0o644)
}

// updateText changes a fixed-size text file while ffmpeg reads it.
func updateText(path, text string) {
	b := padText(filepath.Base(path), text)
	for i := 0; i < 20; i++ {
		f, err := os.OpenFile(path, os.O_WRONLY, 0)
		if err == nil {
			_, err = f.WriteAt(b, 0)
			f.Close()
			if err == nil {
				return
			}
		}
		time.Sleep(25 * time.Millisecond)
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
	np := clip(c.StationName, 44)
	if b, err := os.ReadFile(filepath.Join(rd, "np.txt")); err == nil && strings.TrimSpace(string(b)) != "" {
		np = strings.TrimSpace(string(b))
	}
	writeText(filepath.Join(rd, "np.txt"), np)
	writeText(filepath.Join(rd, "label.txt"), "TEĎ HRAJE")
	writeText(filepath.Join(rd, "barfg.txt"), " ")
	writeText(filepath.Join(rd, "time.txt"), " ")
	writeText(filepath.Join(rd, "clock.txt"), time.Now().Format("15:04"))
	// calls to action are static files, one per line of the list;
	// the filter graph shows them in turn (no reloading)
	for i, p := range c.Promos {
		writeText(filepath.Join(rd, fmt.Sprintf("promo%d.txt", i)), clip(p, 60))
	}
	nx := " "
	if b, err := os.ReadFile(filepath.Join(rd, "next.txt")); err == nil && strings.TrimSpace(string(b)) != "" {
		nx = strings.TrimSpace(string(b))
	}
	writeText(filepath.Join(rd, "next.txt"), nx)
	for _, f := range append([]string{"chatn.txt", "chatm.txt", "vote.txt", "stats.txt", "prem.txt"}, superFiles...) {
		writeText(filepath.Join(rd, f), "")
	}
	writeText(filepath.Join(rd, "support.txt"), clip(c.SupportLine, 70))
	writeText(filepath.Join(rd, "support2.txt"), requestHint(c))
	os.WriteFile(filepath.Join(rd, "qr_prani.png"), qrPrani, 0o644)
	return nil
}

// filterGraph builds the live radio look: background slideshow, rotating
// vinyl, station name, pulsing LIVE badge with clock, sliding calls to
// action, now playing (style, title, next), song progress bar, waveform.
// Inputs: 0 audio, 1 background video, 2 shade (stin.png), 3 vinyl.png.
func filterGraph(c Config) string {
	W, H := c.size()
	s := float64(H) / 720.0
	px := func(v float64) int { return int(v*s + 0.5) }
	is := func(v float64) string { return strconv.Itoa(px(v)) }
	waveH := px(30)
	vin := px(200)
	P := c.PromoSeconds
	g := []string{
		fmt.Sprintf("[1:v]scale=%d:%d:force_original_aspect_ratio=increase,crop=%d:%d,setsar=1,fps=30,scale=out_range=tv,format=yuv420p[bg0]", W, H, W, H),
		"[0:a]asplit=2[aout][aviz]",
		fmt.Sprintf("[aviz]showwaves=s=%dx%d:mode=cline:rate=30:scale=sqrt:draw=full:colors=0xFFC83D|0xFFE9A8,format=rgba,colorchannelmixer=aa=0.7[wave]", W, waveH),
		fmt.Sprintf("[2:v]scale=%d:%d,format=rgba[shade]", W, H),
		fmt.Sprintf("[3:v]scale=%d:%d,format=rgba,rotate=a='t*0.9':c=none:ow=iw:oh=ih[vinyl]", vin, vin),
		"[bg0][shade]overlay=0:0:eof_action=repeat:format=auto[bg1]",
		fmt.Sprintf("[bg1][vinyl]overlay=x=W-w-%d:y=H-h-%d:format=auto[bg1b]", px(34), px(48)),
		fmt.Sprintf("[bg1b][wave]overlay=x=0:y=H-h:format=auto[bg2]"),
	}
	dt := func(font, file string, size int, color string, x, y string, extra string) string {
		return fmt.Sprintf("drawtext=fontfile=%s:textfile=%s:reload=1:expansion=none:fontsize=%d:fontcolor=%s:x=%s:y=%s:shadowcolor=black@0.7:shadowx=%d:shadowy=%d%s",
			font, file, size, color, x, y, px(2), px(2), extra)
	}
	// promo card slides in from the right at the start of every period
	slide := fmt.Sprintf("'%d-(tw+%d)*max(0,1-mod(t,%d)/0.45)'", px(52), px(90), P)
	fade := fmt.Sprintf("min(1,max(0,(%d-mod(t,%d))/0.4))", P, P)
	texts := []string{
		dt("Anton-Regular.ttf", "station.txt", px(44), "0xFFC83D", is(36), is(14), ""),
		dt("DejaVuSans-Bold.ttf", "tagline.txt", px(19), "white", is(38), is(66), ""),
		// LIVE badge + pulsing dot + clock
		fmt.Sprintf("drawbox=x=iw-%d:y=%d:w=%d:h=%d:color=0xE0192E@0.92:t=fill", px(250), px(26), px(124), px(44)),
		fmt.Sprintf("drawtext=fontfile=DejaVuSans-Bold.ttf:text='ŽIVĚ':fontsize=%d:fontcolor=white:x=w-%d:y=%d", px(24), px(206), px(34)),
		fmt.Sprintf("drawtext=fontfile=DejaVuSans-Bold.ttf:text='●':fontsize=%d:fontcolor=white:alpha='0.35+0.65*abs(sin(t*2.6))':x=w-%d:y=%d", px(24), px(240), px(33)),
		fmt.Sprintf("drawbox=x=iw-%d:y=%d:w=%d:h=%d:color=black@0.55:t=fill", px(126), px(26), px(90), px(44)),
		dt("DejaVuSans-Bold.ttf", "clock.txt", px(24), "white", "w-"+is(116), is(34), ""),
		// now playing
		dt("DejaVuSans-Bold.ttf", "label.txt", px(20), "0xFFC83D", is(38), "h-"+is(196), ""),
		dt("Anton-Regular.ttf", "np.txt", px(54), "white", is(36), "h-"+is(170), ""),
		dt("DejaVuSans-Bold.ttf", "next.txt", px(18), "0xDDDDDD", is(38), "h-"+is(98), ""),
		fmt.Sprintf("drawbox=x=%d:y=ih-%d:w=%d:h=%d:color=white@0.30:t=fill", px(40), px(71), px(barLen*12.3), px(4)),
		dt("DejaVuSans-Bold.ttf", "barfg.txt", px(16), "0xFFC83D", is(38), "h-"+is(70), ""),
		dt("DejaVuSans-Bold.ttf", "time.txt", px(16), "white", is(40+barLen*12.3+16), "h-"+is(70), ""),
	}
	hide := func(x string) string { return "'if(lt(tw,2),-4000," + x + ")'" }
	box := func(col string) string {
		return fmt.Sprintf(":box=1:boxcolor=%s:boxborderw=%d", col, px(9))
	}
	// support line and the song-request hint take turns under the LIVE badge
	if strings.TrimSpace(c.SupportLine) != "" {
		texts = append(texts, dt("DejaVuSans-Bold.ttf", "support.txt", px(17), "0xFFC83D", hide("w-tw-"+is(36)), is(86),
			fmt.Sprintf(":box=1:boxcolor=black@0.55:boxborderw=%d", px(6))+requestEnable(c, false)))
	}
	if c.ChatOverlay {
		texts = append(texts,
			dt("DejaVuSans-Bold.ttf", "support2.txt", px(17), "white", hide("w-tw-"+is(36)), is(86),
				fmt.Sprintf(":box=1:boxcolor=0x0B1A3A@0.85:boxborderw=%d", px(6))+requestEnable(c, true)),
			// left column: viewers/subscribers, premiere countdown, chat vote
			dt("DejaVuSans-Bold.ttf", "stats.txt", px(16), "white", hide(is(38)), is(100), fmt.Sprintf(":box=1:boxcolor=black@0.55:boxborderw=%d", px(6))),
			dt("DejaVuSans-Bold.ttf", "prem.txt", px(19), "0x1A1000", hide(is(44)), is(204), box("0xFFC83D@0.96")+":shadowx=0:shadowy=0"),
			dt("DejaVuSans-Bold.ttf", "vote.txt", px(20), "white", hide(is(44)), is(250), box("0xC8102E@0.92")),
			// chat messages
			dt("DejaVuSans-Bold.ttf", "chatn.txt", px(18), "0xFFC83D", hide("w-tw-"+is(36)), is(122), box("0x0B1A3A@0.90")),
			dt("DejaVuSans-Bold.ttf", "chatm.txt", px(22), "white", hide("w-tw-"+is(36)), is(156), box("0x0B1A3A@0.90")),
			// Super Chat: screen flash, pulsing banner, blinking gold/white box, twinkling stars
			fmt.Sprintf("drawtext=fontfile=DejaVuSans-Bold.ttf:textfile=supf.txt:reload=1:expansion=none:fontsize=%d:fontcolor=white@0:x=%s:y=(h-th)/2:box=1:boxcolor=0xFFE9A8@0.38:boxborderw=%d",
				px(20), hide("(w-tw)/2"), px(1400)),
			dt("DejaVuSans-Bold.ttf", "supb.txt", px(25), "0xFFC83D", hide("w-tw-"+is(36)), is(78),
				fmt.Sprintf(":alpha='0.45+0.55*abs(sin(t*4.5))':box=1:boxcolor=0x0B1A3A@0.85:boxborderw=%d", px(5))),
			dt("DejaVuSans-Bold.ttf", "supn.txt", px(20), "0x1A1000", hide("w-tw-"+is(36)), is(126), box("0xFFC83D@0.97")+":shadowx=0:shadowy=0"),
			dt("DejaVuSans-Bold.ttf", "supm.txt", px(22), "0x1A1000", hide("w-tw-"+is(36)), is(162), box("0xFFE9A8@0.97")+":shadowx=0:shadowy=0"),
			dt("DejaVuSans-Bold.ttf", "supnh.txt", px(20), "0xA0700A", hide("w-tw-"+is(36)), is(126), box("white@0.98")+":shadowx=0:shadowy=0"),
			dt("DejaVuSans-Bold.ttf", "supmh.txt", px(22), "0xA0700A", hide("w-tw-"+is(36)), is(162), box("white@0.98")+":shadowx=0:shadowy=0"),
			dt("DejaVuSans-Bold.ttf", "supk.txt", px(28), "0xFFE9A8", hide("w-tw-"+is(40)), is(198), ":alpha='abs(sin(t*6))'"),
			dt("DejaVuSans-Bold.ttf", "supk.txt", px(16), "0xFFC83D", hide("w-tw-"+is(58)), is(206), ":alpha='abs(cos(t*5))'"),
		)
	}
	// call to action: one static file per promo, each shown in its turn
	n := len(c.Promos)
	for i := 0; i < n; i++ {
		texts = append(texts, strings.Replace(dt("DejaVuSans-Bold.ttf", fmt.Sprintf("promo%d.txt", i), px(23), "white", slide, "h-"+is(262),
			fmt.Sprintf(":box=1:boxcolor=0x0B1A3A@0.90:boxborderw=%d:alpha='%s':enable='gte(mod(t,%d),%d)*lt(mod(t,%d),%d)'", px(14), fade, P*n, P*i, P*n, P*(i+1))),
			":reload=1", "", 1))
	}
	if c.ChatOverlay {
		// QR code for songs on request: 40 s every 5 minutes, right side
		qr := px(150)
		on := "enable='lt(mod(t,300),40)'"
		g = append(g,
			fmt.Sprintf("movie=qr_prani.png,scale=%d:%d:flags=neighbor,format=rgba,pad=%d:%d:%d:%d:color=white[qr]", qr, qr, qr+px(12), qr+px(12), px(6), px(6)),
			fmt.Sprintf("[bg2][qr]overlay=x=W-w-%d:y=%d:eof_action=repeat:%s[bg3]", px(36), px(276), on))
		texts = append(texts,
			fmt.Sprintf("drawtext=fontfile=DejaVuSans-Bold.ttf:text='SLOŽÍME VÁM VLASTNÍ PÍSEŇ':fontsize=%d:fontcolor=0x1A1000:x=w-tw-%d:y=%d:box=1:boxcolor=0xFFC83D@0.97:boxborderw=%d:%s",
				px(17), px(36), px(246), px(6), on),
			fmt.Sprintf("drawtext=fontfile=DejaVuSans-Bold.ttf:text='na objednávku – i jako dárek':fontsize=%d:fontcolor=white:x=w-tw-%d:y=%d:box=1:boxcolor=0x0B1A3A@0.90:boxborderw=%d:%s",
				px(15), px(36), px(448), px(5), on))
		g = append(g, "[bg3]"+strings.Join(texts, ",")+",scale=out_range=tv,format=yuv420p[v]")
	} else {
		g = append(g, "[bg2]"+strings.Join(texts, ",")+",scale=out_range=tv,format=yuv420p[v]")
	}
	return strings.Join(g, ";")
}

const barLen = 40

// progressBar returns the filled part of the song bar.
func progressBar(pos, dur float64) string {
	n := 0
	if dur > 0 {
		n = int(pos / dur * barLen)
	}
	if n < 0 {
		n = 0
	}
	if n > barLen {
		n = barLen
	}
	if n == 0 {
		return " "
	}
	return strings.Repeat("━", n)
}

func mmss(sec float64) string {
	if sec < 0 {
		sec = 0
	}
	t := int(sec)
	return fmt.Sprintf("%d:%02d", t/60, t%60)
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
	// name + size only, so reinstalling the app keeps the cached slideshow
	fmt.Fprintf(h, "v5|%dx%d|%d|", W, H, c.SlideSeconds)
	for _, p := range imgs {
		st, _ := os.Stat(p)
		if st != nil {
			fmt.Fprintf(h, "%s|%d|", filepath.Base(p), st.Size())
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
	if adoptOldBackground(c, imgs, out) {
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
	return renderPreviewNoPrep(c, outPng)
}

func renderPreviewNoPrep(c Config, outPng string) error {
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
	return []string{"-i", filepath.Join(assetsDir(), "stin.png"),
		"-loop", "1", "-framerate", "30", "-i", filepath.Join(assetsDir(), "vinyl.png")}
}

// adoptOldBackground reuses a slideshow rendered by an earlier version
// when it has the expected size and length (saves minutes after updates).
func adoptOldBackground(c Config, imgs []string, out string) bool {
	if c.ImagesDir != "" {
		return false
	}
	W, H := c.size()
	D := float64(c.SlideSeconds)
	want := float64(len(imgs))*(D-1) + 1
	old, _ := filepath.Glob(filepath.Join(cacheDir(), "pozadi_*.mp4"))
	for _, f := range old {
		if f == out || strings.HasSuffix(f, ".part.mp4") {
			continue
		}
		cmd := exec.Command(ffprobePath(), "-v", "error", "-select_streams", "v:0",
			"-show_entries", "stream=width,height:format=duration", "-of", "default=nw=1", f)
		hideWindow(cmd)
		b, err := cmd.Output()
		if err != nil {
			continue
		}
		var w, h int
		var d float64
		for _, l := range strings.Split(string(b), "\n") {
			l = strings.TrimSpace(l)
			switch {
			case strings.HasPrefix(l, "width="):
				w, _ = strconv.Atoi(l[6:])
			case strings.HasPrefix(l, "height="):
				h, _ = strconv.Atoi(l[7:])
			case strings.HasPrefix(l, "duration="):
				d, _ = strconv.ParseFloat(l[9:], 64)
			}
		}
		if w == W && h == H && d > want-1 && d < want+1 {
			return os.Rename(f, out) == nil
		}
	}
	return false
}

//go:embed qr_prani.png
var qrPrani []byte

// requestEnable alternates the support line and the request hint (20 s each).
func requestEnable(c Config, hint bool) string {
	if !c.ChatOverlay {
		return ""
	}
	if hint {
		return ":enable='gte(mod(t,40),20)'"
	}
	return ":enable='lt(mod(t,40),20)'"
}

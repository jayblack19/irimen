package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	W, H, FPS = 1080, 1920, 30
	endLen    = 2.2 // end card
)

// RenderJob is everything needed to make one Short.
type RenderJob struct {
	Src      string
	Probe    Probe
	Clip     Clip
	Cues     []Cue // captions burned into the picture
	Kicker   string
	EndBig   string
	EndSmall string
	EndName  string
	IsSong   bool
	CropSubs bool
	Frame    string
	EndCard  bool
	Bar      bool
	WorkDir  string // ffmpeg runs here (fonts + .ass), avoids Windows path escaping in filters
	Name     string
	Out      string
}

func assTime(t float64) string {
	if t < 0 {
		t = 0
	}
	cs := int(t*100 + 0.5)
	return fmt.Sprintf("%d:%02d:%02d.%02d", cs/360000, cs/6000%60, cs/100%60, cs%100)
}

func assEsc(s string) string {
	s = strings.ReplaceAll(s, "{", "(")
	s = strings.ReplaceAll(s, "}", ")")
	return strings.ReplaceAll(s, "\n", `\N`)
}

const pop = `{\fscx40\fscy40\t(0,110,\fscx112\fscy112)\t(110,210,\fscx100\fscy100)}`

// speaker colours (ASS is &HBBGGRR)
var spkColors = []string{"&H0000D7FF&", "&H00FFD24A&", "&H007BFF6A&", "&H00B48CFF&", "&H004FA5FF&", "&H00FF8CF0&"}

// mapTime turns a source time into the Short's time (pauses are cut out).
func mapTime(segs []Seg, t float64) (float64, bool) {
	off := 0.0
	for _, s := range segs {
		if t >= s.A && t <= s.B {
			return off + t - s.A, true
		}
		off += s.B - s.A
	}
	return 0, false
}

// shortCues maps subtitles to the Short's timeline (for the .srt files and the burned captions).
func shortCues(cues []Cue, segs []Seg) []Cue {
	var out []Cue
	off := 0.0
	for _, s := range segs {
		for _, c := range cuesBetween(cues, s.A, s.B) {
			a, b := off+c.Start-s.A, off+c.End-s.A
			if b-a < 0.2 {
				continue
			}
			// the same line split by a pause cut: join it back
			if n := len(out); n > 0 && out[n-1].Text == c.Text && a-out[n-1].End < 0.6 {
				out[n-1].End = b
				continue
			}
			c.Start, c.End = a, b
			out = append(out, c)
		}
		off += s.B - s.A
	}
	return out
}

func buildASS(j RenderJob, total float64) string {
	var b strings.Builder
	fmt.Fprintf(&b, `[Script Info]
ScriptType: v4.00+
PlayResX: %d
PlayResY: %d
WrapStyle: 0
ScaledBorderAndShadow: yes

[V4+ Styles]
Format: Name, Fontname, Fontsize, PrimaryColour, SecondaryColour, OutlineColour, BackColour, Bold, Italic, Underline, StrikeOut, ScaleX, ScaleY, Spacing, Angle, BorderStyle, Outline, Shadow, Alignment, MarginL, MarginR, MarginV, Encoding
Style: Kick,Montserrat ExtraBold,40,&H0000D7FF,&H00FFFFFF,&H00000000,&H00000000,0,0,0,0,100,100,2,0,1,4,0,8,60,60,170,1
Style: Hook,Anton,118,&H00FFFFFF,&H00FFFFFF,&H00000000,&H64000000,0,0,0,0,100,100,1,0,1,8,4,8,40,40,228,1
Style: Spk,Montserrat ExtraBold,40,&H0000D7FF,&H00FFFFFF,&H00000000,&H00000000,0,0,0,0,100,100,2,0,1,4,0,8,70,70,%d,1
Style: Sub,Montserrat ExtraBold,68,&H0000D7FF,&H00FFFFFF,&H00000000,&H00000000,0,0,0,0,100,100,0,0,1,6,2,8,60,60,%d,1
Style: End1,Anton,132,&H0000D7FF,&H00FFFFFF,&H00000000,&H64000000,0,0,0,0,100,100,1,0,1,9,4,5,50,50,0,1
Style: End2,Montserrat ExtraBold,56,&H00FFFFFF,&H00FFFFFF,&H00000000,&H00000000,0,0,0,0,100,100,0,0,1,6,0,5,60,60,0,1
Style: End3,Montserrat ExtraBold,46,&H00000000,&H00FFFFFF,&H0000D7FF,&H0000D7FF,0,0,0,0,100,100,0,0,3,22,0,5,60,60,0,1

[Events]
Format: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text
`, W, H, subY(j)-50, subY(j))
	body := total
	if j.EndCard {
		body = total - endLen
	}
	ev := func(layer int, a, e float64, style, text string) {
		fmt.Fprintf(&b, "Dialogue: %d,%s,%s,%s,,0,0,0,,%s\n", layer, assTime(a), assTime(e), style, text)
	}
	if j.Kicker != "" {
		ev(0, 0, body, "Kick", assEsc(j.Kicker))
	}
	if h := strings.TrimSpace(j.Clip.Hook); h != "" {
		lines := strings.Split(h, "\n")
		size := ""
		if len(lines) >= 3 {
			size = `{\fs92}`
		}
		txt := assEsc(lines[0])
		if len(lines) > 1 {
			txt += `\N{\c&H00D7FF&}` + assEsc(strings.Join(lines[1:], "\n"))
		}
		ev(1, 0, body, "Hook", pop+size+txt)
	}
	// captions: short chunks, pop-in, words light up yellow as they are spoken
	colors := map[string]string{}
	for _, c := range shortCues(j.Cues, j.Clip.Segs) {
		if c.End > body {
			c.End = body
		}
		if c.End-c.Start < 0.15 {
			continue
		}
		parts := chunks(c.Text, 6)
		totalChars := 0
		for _, p := range parts {
			totalChars += len([]rune(p)) + 2
		}
		t := c.Start
		for _, p := range parts {
			d := (c.End - c.Start) * float64(len([]rune(p))+2) / float64(totalChars)
			if c.Speaker != "" {
				col, ok := colors[c.Speaker]
				if !ok {
					col = spkColors[len(colors)%len(spkColors)]
					colors[c.Speaker] = col
				}
				ev(2, t, t+d, "Spk", `{\c`+col+`}`+assEsc(c.Speaker))
			}
			ev(2, t, t+d, "Sub", pop+karaoke(p, d))
			t += d
		}
	}
	if j.EndCard {
		e0 := total - endLen
		ev(3, e0, total, "End2", `{\pos(540,600)\fad(150,0)}`+assEsc(j.EndSmall))
		ev(3, e0+0.2, total, "End1", `{\pos(540,900)}`+pop+assEsc(j.EndBig))
		ev(3, e0+0.45, total, "End3", `{\pos(540,1240)}`+pop+"KLIKNI NA VIDEO DOLE")
		ev(3, e0+0.45, total, "End2", `{\pos(540,1420)}`+assEsc(j.EndName))
	}
	return b.String()
}

// karaoke: words switch from white to yellow in time with speech (\kf in centiseconds).
func karaoke(text string, dur float64) string {
	ws := wordsOf(text)
	chars := 0
	for _, w := range ws {
		chars += len([]rune(w)) + 1
	}
	speak := dur * 0.85
	var b strings.Builder
	for i, w := range ws {
		cs := int(speak*100*float64(len([]rune(w))+1)/float64(chars) + 0.5)
		if i > 0 {
			b.WriteString(" ")
		}
		fmt.Fprintf(&b, `{\kf%d}%s`, cs, assEsc(w))
	}
	return b.String()
}

func subY(j RenderJob) int {
	if j.vertical() {
		return 1380
	}
	if j.Frame == "cely" {
		return 1420
	}
	return 1590
}

func (j RenderJob) vertical() bool { return j.Probe.H > j.Probe.W }

// filterGraph builds the ffmpeg graph: blurred background, moving picture,
// captions, progress bar and end card.
func (j RenderJob) filterGraph(assFile string, total float64) string {
	var fc []string
	n := len(j.Clip.Segs)
	const fgH, fgY = 960, 560
	for i, s := range j.Clip.Segs {
		d := s.B - s.A
		base := fmt.Sprintf("[%d:v]", i)
		if j.CropSubs && !j.vertical() {
			// cut the burned-in subtitles off the bottom (900 of 1080 rows stay)
			base += "crop=iw:trunc(ih*0.8333/2)*2:0:0,"
		}
		if j.vertical() {
			z := 0.04
			zin := fmt.Sprintf("(1+%.3f*t/%.3f)", z, d)
			fc = append(fc, fmt.Sprintf("%sscale=%d:%d:force_original_aspect_ratio=increase,crop=%d:%d,setsar=1,fps=%d,"+
				"scale=w='2*trunc(%d*%s/2)':h='2*trunc(%d*%s/2)':eval=frame,crop=%d:%d,trim=duration=%.3f,setpts=PTS-STARTPTS[v%d]",
				base, W, H, W, H, FPS, W, zin, H, zin, W, H, d, i))
		} else {
			fc = append(fc, fmt.Sprintf("%sscale=1920:1080:force_original_aspect_ratio=increase,crop=1920:1080,setsar=1,fps=%d,split[s%da][s%db]", base, FPS, i, i))
			fc = append(fc, fmt.Sprintf("[s%da]scale=270:480:force_original_aspect_ratio=increase,crop=270:480,gblur=sigma=12,eq=brightness=-0.28:saturation=1.25,scale=%d:%d[bg%d]", i, W, H, i))
			// jump cuts alternate a slow push-in and pull-out so the picture never stands still
			z := 0.06
			zin := fmt.Sprintf("(1+%.3f*t/%.3f)", z, d)
			if i%2 == 1 {
				zin = fmt.Sprintf("(1.09-%.3f*t/%.3f)", z, d)
			}
			var fg string
			y := fgY
			if j.Frame == "cely" {
				fg = fmt.Sprintf("[s%db]scale=w='2*trunc(1080*%s/2)':h='2*trunc(608*%s/2)':eval=frame,crop=1080:608:x='(iw-ow)/2':y='(ih-oh)/2'[fg%d]", i, zin, zin, i)
				y = 690
			} else {
				fg = fmt.Sprintf("[s%db]scale=w='2*trunc(%d*%s/2)':h='2*trunc(%d*%s/2)':eval=frame,crop=1080:%d:x='(iw-ow)/2':y='(ih-oh)/2'[fg%d]", i, fgH*16/9, zin, fgH, zin, fgH, i)
			}
			fc = append(fc, fg)
			flash := ""
			if i == 0 {
				flash = "fade=t=in:st=0:d=0.12:color=white,"
			}
			fc = append(fc, fmt.Sprintf("[bg%d][fg%d]overlay=0:%d,%strim=duration=%.3f,setpts=PTS-STARTPTS[v%d]", i, i, y, flash, d, i))
		}
		ain := fmt.Sprintf("[%d:a]", i)
		if !j.Probe.HasAudio {
			ain = fmt.Sprintf("[%d:a]", n)
		}
		fc = append(fc, fmt.Sprintf("%saresample=48000,aformat=channel_layouts=stereo,atrim=duration=%.3f,asetpts=PTS-STARTPTS,afade=t=in:d=0.03,afade=t=out:st=%.3f:d=0.05[a%d]", ain, d, maxf(0, d-0.05), i))
	}
	var cat strings.Builder
	for i := 0; i < n; i++ {
		fmt.Fprintf(&cat, "[v%d][a%d]", i, i)
	}
	fc = append(fc, fmt.Sprintf("%sconcat=n=%d:v=1:a=1[vc][ac]", cat.String(), n))
	body := total
	v := "[vc]"
	a := "[ac]"
	if j.EndCard {
		body = total - endLen
		fc = append(fc, fmt.Sprintf("[vc]tpad=stop_mode=clone:stop_duration=%.3f,eq=brightness='if(gte(t,%.3f),-0.38,0)':eval=frame[vp]", endLen, body))
		fc = append(fc, fmt.Sprintf("[ac]apad=pad_dur=%.3f,afade=t=out:st=%.3f:d=1.8[ap]", endLen, maxf(0, body-0.2)))
		v, a = "[vp]", "[ap]"
	}
	fc = append(fc, fmt.Sprintf("%sass=%s:fontsdir=fonty[vs]", v, assFile))
	v = "[vs]"
	if j.Bar {
		fc = append(fc, fmt.Sprintf("color=c=0xFFD700:s=%dx10:r=%d:d=%.3f[bar]", W, FPS, total))
		fc = append(fc, fmt.Sprintf("%s[bar]overlay=x='-w+w*min(t/%.3f\\,1)':y=%d:shortest=1[vb]", v, body, H-12))
		v = "[vb]"
	}
	fc = append(fc, v+"format=yuv420p[v]")
	fc = append(fc, fmt.Sprintf("%sloudnorm=I=-14:TP=-1.5:LRA=11,aresample=48000,atrim=duration=%.3f[a]", a, total))
	return strings.Join(fc, ";\n")
}

// render makes the Short. onProgress gets 0..1.
func render(ctx context.Context, j RenderJob, onProgress func(float64)) error {
	total := j.Clip.Dur()
	if j.EndCard {
		total += endLen
	}
	assName := j.Name + ".ass"
	if err := os.WriteFile(filepath.Join(j.WorkDir, assName), []byte(buildASS(j, total)), 0o644); err != nil {
		return err
	}
	graph := j.filterGraph(assName, total)
	gName := j.Name + ".graph.txt"
	if err := os.WriteFile(filepath.Join(j.WorkDir, gName), []byte(graph), 0o644); err != nil {
		return err
	}
	args := []string{"-hide_banner", "-v", "error", "-y", "-progress", "pipe:1", "-nostats"}
	for _, s := range j.Clip.Segs {
		args = append(args, "-ss", strconv.FormatFloat(s.A, 'f', 3, 64), "-t", strconv.FormatFloat(s.B-s.A+0.1, 'f', 3, 64), "-i", j.Src)
	}
	if !j.Probe.HasAudio {
		args = append(args, "-f", "lavfi", "-t", strconv.FormatFloat(total+1, 'f', 3, 64), "-i", "anullsrc=r=48000:cl=stereo")
	}
	tmp := j.Out + ".part.mp4"
	args = append(args, "-filter_complex_script", gName, "-map", "[v]", "-map", "[a]",
		"-c:v", "libx264", "-preset", "medium", "-crf", "20", "-maxrate", "6M", "-bufsize", "12M", "-profile:v", "high",
		"-r", strconv.Itoa(FPS), "-c:a", "aac", "-b:a", "160k", "-ar", "48000", "-movflags", "+faststart", tmp)
	cmd := exec.CommandContext(ctx, ffmpegPath(), args...)
	cmd.Dir = j.WorkDir
	hideWindow(cmd)
	var errBuf strings.Builder
	cmd.Stderr = &errBuf
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("nejde spustit ffmpeg: %v", err)
	}
	sc := bufio.NewScanner(out)
	for sc.Scan() {
		l := sc.Text()
		if strings.HasPrefix(l, "out_time_us=") || strings.HasPrefix(l, "out_time_ms=") {
			us, _ := strconv.ParseFloat(strings.SplitN(l, "=", 2)[1], 64)
			if onProgress != nil && total > 0 {
				onProgress(minf(1, us/1e6/total))
			}
		}
	}
	if err := cmd.Wait(); err != nil {
		os.Remove(tmp)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		msg := strings.TrimSpace(errBuf.String())
		if len(msg) > 600 {
			msg = msg[len(msg)-600:]
		}
		return fmt.Errorf("ffmpeg selhal: %v %s", err, msg)
	}
	os.Remove(j.Out)
	return os.Rename(tmp, j.Out)
}

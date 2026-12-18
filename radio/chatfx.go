package main

// Extras driven by the live chat: song requests (!píseň název), the chat
// vote for the next block, viewer/subscriber counts with the next
// milestone, and premiere countdowns read from premiery.txt.

import (
	"bufio"
	"context"
	"fmt"
	"math/rand"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const requestCooldown = time.Hour

// requestHint is the permanent line that tells viewers how to wish a song.
func requestHint(c Config) string {
	if !c.ChatOverlay {
		return ""
	}
	return "♪ Přej si písničku v rádiu: napiš do chatu !píseň a název – hrajeme jen vlastní písně Gypsi Vibe"
}

var requestWords = []string{"pisen", "pisnicka", "pisnicku", "song", "prani", "hraj"}

// parseRequest returns the wished title from "!píseň Název" (ok=false: no command).
func parseRequest(text string) (string, bool) {
	t := strings.TrimSpace(text)
	if !strings.HasPrefix(t, "!") {
		return "", false
	}
	t = strings.TrimSpace(t[1:])
	sp := strings.IndexFunc(t, func(r rune) bool { return r == ' ' || r == ':' })
	word, rest := t, ""
	if sp >= 0 {
		word, rest = t[:sp], strings.TrimSpace(strings.TrimLeft(t[sp:], " :"))
	}
	w := fold(word)
	for _, k := range requestWords {
		if w == k {
			return rest, true
		}
	}
	return "", false
}

// command handles chat commands and votes. true = the message is used up
// (not shown as a normal chat message).
func (w *chatWatcher) command(m liveMsg) bool {
	sn := m.Snippet
	super := false
	var text string
	switch sn.Type {
	case "textMessageEvent":
		text = sn.TextMessageDetails.MessageText
		if text == "" {
			text = sn.DisplayMessage
		}
	case "superChatEvent":
		text, super = sn.SuperChatDetails.UserComment, true
	default:
		return false
	}
	if m.Author.IsOwner && !super {
		return false
	}
	who := m.Author.ChannelID
	if who == "" {
		who = m.Author.Name
	}
	if !super && w.castVote(who, strings.TrimSpace(text)) {
		return true
	}
	q, ok := parseRequest(text)
	if !ok {
		return false
	}
	name := cleanName(m.Author.Name)
	var pl *Playlist
	if w.pl != nil {
		pl = w.pl()
	}
	if pl == nil || rude(q) {
		return !super
	}
	w.mu.Lock()
	if w.lastReq == nil {
		w.lastReq = map[string]time.Time{}
	}
	last := w.lastReq[who]
	w.mu.Unlock()
	if q == "" {
		w.push(chatItem{false, name + ", napiš i název:", "!píseň Lokes lokes – hrajeme jen naše vlastní písně", ""})
		return !super
	}
	if !super && time.Since(last) < requestCooldown {
		w.push(chatItem{false, "Přání od " + name + ":", "Další přání můžeš poslat za hodinu – děkujeme!", ""})
		return true
	}
	title, found, queued, suggest := pl.Request(q, super)
	switch {
	case !found:
		msg := "Tuhle nemáme – hrajeme jen vlastní písně Gypsi Vibe."
		if suggest != "" {
			msg = clip("Tu nemáme, hrajeme jen naše písně. Zkus: "+suggest, 52)
		}
		w.push(chatItem{false, "Přání od " + name + ":", msg, ""})
	case !queued:
		w.push(chatItem{false, "Přání od " + name + ":", clip("„"+title+"“ už čeká ve frontě přání", 52), ""})
	default:
		w.mu.Lock()
		w.lastReq[who] = time.Now()
		w.mu.Unlock()
		w.push(chatItem{false, "♪ Přání od " + name + ":", clip("„"+title+"“ – zahrajeme brzy!", 52), ""})
	}
	return !super
}

// ---------- vote for the next block ----------

type voteState struct {
	open    bool
	opts    [2]string // style folders
	cur     string    // style playing when the vote opened
	votes   map[string]int
	last    time.Time
	shownAt time.Time
}

func (w *chatWatcher) castVote(who, text string) bool {
	t := strings.Trim(text, " .!")
	if t != "1" && t != "2" {
		return false
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.vote.open {
		return false
	}
	w.vote.votes[who] = int(t[0] - '0')
	return true
}

func (w *chatWatcher) tally() (a, b int) {
	for _, v := range w.vote.votes {
		if v == 1 {
			a++
		} else {
			b++
		}
	}
	return
}

// voteLoop opens a vote while the last song of a block plays (at most
// about once an hour), steers the next block to the leader and shows the
// result. Needs the chat to be read (API key), otherwise nobody can vote.
func (w *chatWatcher) voteLoop(ctx context.Context) {
	rd := runDir()
	set := func(t string) { updateText(filepath.Join(rd, "vote.txt"), t) }
	set("")
	tk := time.NewTicker(5 * time.Second)
	defer tk.Stop()
	label := func(f string) string { return strings.ToUpper(styleLabel(f)) }
	for {
		select {
		case <-ctx.Done():
			return
		case <-tk.C:
		}
		if w.pl == nil {
			continue
		}
		pl := w.pl()
		if pl == nil {
			continue
		}
		status, _ := w.snapshot()
		ending, cur := pl.VoteInfo()
		w.mu.Lock()
		v := &w.vote
		switch {
		case v.open && cur != v.cur:
			// the new block started: show who won
			a, b := w.tally()
			win := v.opts[0]
			if b > a {
				win = v.opts[1]
			}
			v.open = false
			v.shownAt = time.Now()
			w.mu.Unlock()
			set(fmt.Sprintf("VYHRÁLO HLASOVÁNÍ: %s (%d : %d) – díky za hlasy!", label(win), a, b))
			continue
		case v.open:
			a, b := w.tally()
			lead := v.opts[0]
			if b > a {
				lead = v.opts[1]
			}
			opts := v.opts
			w.mu.Unlock()
			pl.SetForceStyle(lead)
			set(fmt.Sprintf("HLASUJ V CHATU – další blok: 1 = %s (%d) • 2 = %s (%d)", label(opts[0]), a, label(opts[1]), b))
			continue
		case !v.shownAt.IsZero() && time.Since(v.shownAt) > 25*time.Second:
			v.shownAt = time.Time{}
			w.mu.Unlock()
			set("")
			continue
		case ending && cur != "" && strings.HasPrefix(status, "běží") && time.Since(v.last) > 55*time.Minute:
			var cand []string
			for _, s := range pl.Styles() {
				if s != cur {
					cand = append(cand, s)
				}
			}
			if len(cand) < 2 {
				w.mu.Unlock()
				continue
			}
			rand.Shuffle(len(cand), func(i, j int) { cand[i], cand[j] = cand[j], cand[i] })
			*v = voteState{open: true, opts: [2]string{cand[0], cand[1]}, cur: cur, votes: map[string]int{}, last: time.Now()}
			opts := v.opts
			w.mu.Unlock()
			pl.SetForceStyle(opts[0])
			set(fmt.Sprintf("HLASUJ V CHATU – další blok: 1 = %s • 2 = %s", label(opts[0]), label(opts[1])))
			continue
		}
		w.mu.Unlock()
	}
}

// ---------- viewers and subscribers ----------

type statsState struct {
	viewersAt, subsAt time.Time
	viewers, subs     int
	subsHidden        bool
}

var milestones = []int{1000, 2000, 3000, 5000, 10000, 15000, 20000, 25000, 50000, 75000, 100000, 250000, 500000, 1000000}

func nextMilestone(subs int) int {
	for _, m := range milestones {
		if subs < m {
			return m
		}
	}
	return (subs/1000000 + 1) * 1000000
}

// thousands writes 5000 as "5 000".
func thousands(n int) string {
	s := strconv.Itoa(n)
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteRune(' ')
		}
		b.WriteRune(r)
	}
	return b.String()
}

func statsLine(viewers, subs int, subsKnown bool) string {
	var parts []string
	if viewers > 0 {
		parts = append(parts, fmt.Sprintf("Posloucháte nás: %s", thousands(viewers)))
	}
	if subsKnown && subs > 0 {
		m := nextMilestone(subs)
		if left := m - subs; left <= 300 {
			// last stretch before a milestone: turn the counter into a call to help
			parts = append(parts, fmt.Sprintf("Pomozte nám k %s! Chybí jen %s – odebírej rodinu Gypsi Vibe", thousands(m), thousands(left)))
		} else {
			parts = append(parts, fmt.Sprintf("do %s odběratelů chybí %s", thousands(m), thousands(left)))
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return "▶ " + strings.Join(parts, " • ")
}

func (w *chatWatcher) updateStats(ctx context.Context, c Config, key string) {
	w.mu.Lock()
	vid := w.videoID
	s := w.stats
	w.mu.Unlock()
	changed := false
	if vid != "" && time.Since(s.viewersAt) > 5*time.Minute {
		var v struct {
			Items []struct {
				Live struct {
					Viewers string `json:"concurrentViewers"`
				} `json:"liveStreamingDetails"`
			} `json:"items"`
		}
		s.viewersAt = time.Now()
		if _, _, err := getJSON(ctx, "https://www.googleapis.com/youtube/v3/videos?part=liveStreamingDetails&id="+vid+"&key="+url.QueryEscape(key), &v); err == nil && len(v.Items) > 0 {
			n, _ := strconv.Atoi(v.Items[0].Live.Viewers)
			s.viewers = n
			changed = true
		}
	}
	if time.Since(s.subsAt) > 10*time.Minute && c.ChatChannel != "" {
		var r struct {
			Items []struct {
				Stats struct {
					Subs   string `json:"subscriberCount"`
					Hidden bool   `json:"hiddenSubscriberCount"`
				} `json:"statistics"`
			} `json:"items"`
		}
		s.subsAt = time.Now()
		h := "@" + strings.TrimPrefix(c.ChatChannel, "@")
		if _, _, err := getJSON(ctx, "https://www.googleapis.com/youtube/v3/channels?part=statistics&forHandle="+url.QueryEscape(h)+"&key="+url.QueryEscape(key), &r); err == nil && len(r.Items) > 0 {
			n, _ := strconv.Atoi(r.Items[0].Stats.Subs)
			s.subs, s.subsHidden = n, r.Items[0].Stats.Hidden
			changed = true
		}
	}
	w.mu.Lock()
	w.stats = s
	w.mu.Unlock()
	if changed {
		updateText(filepath.Join(runDir(), "stats.txt"), statsLine(s.viewers, s.subs, !s.subsHidden))
	}
}

// ---------- premiere countdown ----------

type premiere struct {
	At   time.Time
	Text string
}

var premCache struct {
	sync.Mutex
	path string
	mod  time.Time
	list []premiere
}

// loadPremieres reads "<jingles>/premiery.txt": one line per premiere,
// "2026-12-19 18:00 | Báro Fero – Lokes lokes". Lines with # are notes.
func loadPremieres(path string) []premiere {
	premCache.Lock()
	defer premCache.Unlock()
	fi, err := os.Stat(path)
	if err != nil {
		return nil
	}
	if path == premCache.path && fi.ModTime().Equal(premCache.mod) {
		return premCache.list
	}
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []premiere
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(strings.TrimPrefix(sc.Text(), "\ufeff"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "|", 2)
		if len(parts) != 2 {
			continue
		}
		at, err := time.ParseInLocation("2006-01-02 15:04", strings.TrimSpace(parts[0]), pragueLoc)
		if err != nil {
			continue
		}
		out = append(out, premiere{at, strings.TrimSpace(parts[1])})
	}
	premCache.path, premCache.mod, premCache.list = path, fi.ModTime(), out
	return out
}

// premiereLine is shown from 12 h before a premiere until 1 h after it.
func premiereLine(now time.Time, list []premiere) string {
	best := -1
	for i, p := range list {
		d := p.At.Sub(now)
		if d <= 12*time.Hour && d > -time.Hour && (best < 0 || p.At.Before(list[best].At)) {
			best = i
		}
	}
	if best < 0 {
		return ""
	}
	p := list[best]
	d := p.At.Sub(now)
	if d <= 0 {
		return clip("★ PRÁVĚ VYŠLO na YouTube: "+p.Text+" – pusťte si to!", 80)
	}
	sec := int(d.Seconds())
	day := "DNES"
	if p.At.In(pragueLoc).YearDay() != now.In(pragueLoc).YearDay() {
		day = "ZÍTRA"
	}
	return clip(fmt.Sprintf("★ PREMIÉRA %s V %s: %s • za %d:%02d:%02d", day, p.At.In(pragueLoc).Format("15:04"), p.Text, sec/3600, sec/60%60, sec%60), 80)
}

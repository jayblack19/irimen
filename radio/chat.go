package main

// Live chat on screen: reads the YouTube live chat of the running
// broadcast (official YouTube Data API v3, free API key) and shows new
// messages, Super Chats, Super Stickers and memberships in the video.
//
// Quota: liveChatMessages.list costs 5 units, the free daily quota is
// 10 000 units, so the chat is polled at most every 55 s (≈ 7 900 units
// per 24 h, the rest is left for viewer and subscriber counts). The broadcast is found from the channel's /live page, which
// costs nothing.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"
)

const chatPollMin = 55 * time.Second

type chatItem struct {
	Super bool
	Head  string // first line (name / thanks)
	Body  string // second line (message)
	// Banner is the flashing title above a Super item ("SUPERCHAT" …)
	Banner string
}

type chatWatcher struct {
	mu      sync.Mutex
	status  string
	queue   []chatItem
	shown   int
	videoID string

	pl      func() *Playlist // the playlist now on air (requests, votes)
	lastReq map[string]time.Time
	vote    voteState
	stats   statsState
}

func (w *chatWatcher) setStatus(s string) {
	w.mu.Lock()
	w.status = s
	w.mu.Unlock()
}

func (w *chatWatcher) snapshot() (string, int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.status, w.shown
}

func (w *chatWatcher) push(it chatItem) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !it.Super {
		// keep the screen current: at most a few plain messages waiting
		n := 0
		for _, q := range w.queue {
			if !q.Super {
				n++
			}
		}
		if n >= 4 {
			for i, q := range w.queue {
				if !q.Super {
					w.queue = append(w.queue[:i], w.queue[i+1:]...)
					break
				}
			}
		}
	}
	w.queue = append(w.queue, it)
}

func (w *chatWatcher) pop() (chatItem, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	// Super Chats first
	for i, q := range w.queue {
		if q.Super {
			w.queue = append(w.queue[:i], w.queue[i+1:]...)
			w.shown++
			return q, true
		}
	}
	if len(w.queue) == 0 {
		return chatItem{}, false
	}
	q := w.queue[0]
	w.queue = w.queue[1:]
	w.shown++
	return q, true
}

// display shows queued items one after another while the encoder runs.
// Super items get a flashing entrance (screen flash, gold/white blinking
// box, pulsing banner and twinkling stars).
func (w *chatWatcher) display(ctx context.Context, c Config) {
	rd := runDir()
	set := func(f, t string) { updateText(filepath.Join(rd, f), t) }
	clear := func() {
		for _, f := range superFiles {
			set(f, "")
		}
		set("chatn.txt", "")
		set("chatm.txt", "")
		set("support.txt", clip(c.SupportLine, 70))
		set("support2.txt", requestHint(c))
	}
	sleep := func(d time.Duration) bool {
		select {
		case <-ctx.Done():
			return false
		case <-time.After(d):
			return true
		}
	}
	clear()
	for {
		it, ok := w.pop()
		if !ok {
			if !sleep(time.Second) {
				return
			}
			continue
		}
		hold := 12 * time.Second
		if it.Super {
			set("support.txt", "")
			set("support2.txt", "")
			set("supb.txt", "✦ ★ "+it.Banner+" ★ ✦")
			set("supk.txt", "✦   ✧   ★   ✧   ✦   ✧   ★   ✧   ✦")
			for i := 0; i < 14; i++ {
				hot := i%2 == 0
				h, m, hh, hm := it.Head, it.Body, "", ""
				if hot {
					h, m, hh, hm = "", "", it.Head, it.Body
				}
				set("supnh.txt", hh)
				set("supmh.txt", hm)
				set("supn.txt", h)
				set("supm.txt", m)
				if i == 0 || i == 2 {
					set("supf.txt", " ")
				} else {
					set("supf.txt", "")
				}
				if !sleep(170 * time.Millisecond) {
					clear()
					return
				}
			}
			set("supnh.txt", "")
			set("supmh.txt", "")
			set("supn.txt", it.Head)
			set("supm.txt", it.Body)
			hold = 18 * time.Second
		} else {
			set("chatn.txt", it.Head)
			set("chatm.txt", it.Body)
		}
		ok = sleep(hold)
		clear()
		if !ok || !sleep(1500*time.Millisecond) {
			return
		}
	}
}

// files of the Super Chat animation
var superFiles = []string{"supn.txt", "supm.txt", "supnh.txt", "supmh.txt", "supb.txt", "supk.txt", "supf.txt"}

var (
	reCanonical = regexp.MustCompile(`<link rel="canonical" href="https://www\.youtube\.com/watch\?v=([\w-]{11})"`)
	reLink      = regexp.MustCompile(`(?i)(https?://\S+|www\.\S+|\S+\.(cz|sk|com|net|org|eu|hu|de|ly|be|me|io)(/\S*)?)`)
	reSpaces    = regexp.MustCompile(`\s+`)
)

// rude words are never shown (lower case, without diacritics)
var chatBlock = []string{"kurv", "pica", "pici", "pico", "picu", "kokot", "debil", "zmrd", "curak", "cura", "jeb", "prdel", "hovno", "buzna", "kunda", "mrdat", "sracka", "fuck", "shit", "bitch", "negr", "cigan", "cikan", "degen", "idiot", "kreten", "piča"}

func fold(s string) string {
	r := strings.NewReplacer("á", "a", "č", "c", "ď", "d", "é", "e", "ě", "e", "í", "i", "ň", "n", "ó", "o", "ř", "r", "š", "s", "ť", "t", "ú", "u", "ů", "u", "ý", "y", "ž", "z", "ľ", "l", "ĺ", "l", "ŕ", "r", "ä", "a", "ô", "o")
	return r.Replace(strings.ToLower(s))
}

func rude(s string) bool {
	f := " " + fold(s) + " "
	for _, w := range chatBlock {
		if strings.HasPrefix(w, "pic") || w == "cura" || w == "jeb" {
			// short stems only as word starts
			if strings.Contains(f, " "+w) {
				return true
			}
			continue
		}
		if strings.Contains(f, fold(w)) {
			return true
		}
	}
	return false
}

// cleanChat removes links, emoji and anything the overlay font can't draw.
func cleanChat(s string) string {
	s = reLink.ReplaceAllString(s, "")
	var b strings.Builder
	for _, r := range s {
		switch {
		case r > 0xFFFF, r >= 0x2190 && r <= 0x2BFF, r >= 0xFE00 && r <= 0xFE0F, r == 0x200D, r >= 0xE000 && r <= 0xF8FF:
			continue
		case unicode.IsControl(r):
			b.WriteRune(' ')
		default:
			b.WriteRune(r)
		}
	}
	s = reSpaces.ReplaceAllString(b.String(), " ")
	s = strings.Trim(s, " :-–")
	// a lone "@" left from a removed mention looks odd
	if strings.Trim(s, "@ ") == "" {
		return ""
	}
	return strings.TrimSpace(s)
}

func cleanName(s string) string {
	s = strings.TrimPrefix(strings.TrimSpace(s), "@")
	s = cleanChat(s)
	if s == "" {
		s = "posluchač"
	}
	return clip(s, 28)
}

type ytErr struct {
	Error struct {
		Code   int    `json:"code"`
		Status string `json:"status"`
		Errors []struct {
			Reason string `json:"reason"`
		} `json:"errors"`
	} `json:"error"`
}

func (e ytErr) reason() string {
	if len(e.Error.Errors) > 0 {
		return e.Error.Errors[0].Reason
	}
	return e.Error.Status
}

var chatHTTP = &http.Client{Timeout: 25 * time.Second}

func getJSON(ctx context.Context, u string, out any) (int, string, error) {
	req, _ := http.NewRequestWithContext(ctx, "GET", u, nil)
	resp, err := chatHTTP.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode != 200 {
		var e ytErr
		json.Unmarshal(b, &e)
		return resp.StatusCode, e.reason(), fmt.Errorf("HTTP %d %s", resp.StatusCode, e.reason())
	}
	return 200, "", json.Unmarshal(b, out)
}

// currentLiveVideo finds the running broadcast from the channel's /live
// page (no API quota).
func currentLiveVideo(ctx context.Context, channel string) (string, error) {
	ch := strings.TrimSpace(channel)
	if ch == "" {
		ch = "@GypsiVibe"
	}
	var u string
	switch {
	case strings.HasPrefix(ch, "UC") && len(ch) == 24:
		u = "https://www.youtube.com/channel/" + ch + "/live"
	default:
		if !strings.HasPrefix(ch, "@") {
			ch = "@" + ch
		}
		u = "https://www.youtube.com/" + url.PathEscape(ch) + "/live"
	}
	req, _ := http.NewRequestWithContext(ctx, "GET", u, nil)
	req.Header.Set("Accept-Language", "cs")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64)")
	req.AddCookie(&http.Cookie{Name: "CONSENT", Value: "YES+1"})
	resp, err := chatHTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	m := reCanonical.FindSubmatch(b)
	if m == nil {
		return "", fmt.Errorf("na stránce kanálu není živé vysílání")
	}
	return string(m[1]), nil
}

type liveMsg struct {
	Snippet struct {
		Type               string `json:"type"`
		DisplayMessage     string `json:"displayMessage"`
		TextMessageDetails struct {
			MessageText string `json:"messageText"`
		} `json:"textMessageDetails"`
		SuperChatDetails struct {
			Amount      string `json:"amountDisplayString"`
			UserComment string `json:"userComment"`
		} `json:"superChatDetails"`
		SuperStickerDetails struct {
			Amount string `json:"amountDisplayString"`
		} `json:"superStickerDetails"`
		MemberMilestone struct {
			Months      int    `json:"memberMonth"`
			UserComment string `json:"userComment"`
		} `json:"memberMilestoneChatDetails"`
		Gifting struct {
			Count int `json:"giftMembershipsCount"`
		} `json:"membershipGiftingDetails"`
	} `json:"snippet"`
	Author struct {
		ChannelID string `json:"channelId"`
		Name      string `json:"displayName"`
		IsOwner   bool   `json:"isChatOwner"`
	} `json:"authorDetails"`
}

// toItem turns an API message into what goes on screen (ok=false: skip).
func toItem(m liveMsg) (chatItem, bool) {
	name := cleanName(m.Author.Name)
	sn := m.Snippet
	switch sn.Type {
	case "superChatEvent":
		body := cleanChat(sn.SuperChatDetails.UserComment)
		if rude(body) {
			body = ""
		}
		if body == "" {
			body = "Moc děkujeme za podporu!"
		}
		return chatItem{true, clip(fmt.Sprintf("★ %s – Superchat %s", name, sn.SuperChatDetails.Amount), 46), clip(body, 52), "SUPERCHAT"}, true
	case "superStickerEvent":
		return chatItem{true, clip(fmt.Sprintf("★ %s – Super nálepka %s", name, sn.SuperStickerDetails.Amount), 46), "Moc děkujeme za podporu!", "SUPER NÁLEPKA"}, true
	case "newSponsorEvent":
		return chatItem{true, clip("★ "+name+" je nový člen kanálu!", 46), "Vítej v rodině Gypsi Vibe!", "NOVÝ ČLEN"}, true
	case "memberMilestoneChatEvent":
		body := cleanChat(sn.MemberMilestone.UserComment)
		if rude(body) || body == "" {
			body = "Děkujeme za věrnost!"
		}
		return chatItem{true, clip(fmt.Sprintf("★ %s – člen už %d měsíců", name, sn.MemberMilestone.Months), 46), clip(body, 52), "VĚRNÝ ČLEN"}, true
	case "membershipGiftingEvent":
		return chatItem{true, clip(fmt.Sprintf("★ %s daroval %d členství!", name, sn.Gifting.Count), 46), "Moc děkujeme za podporu!", "DÁREK"}, true
	case "textMessageEvent":
		if m.Author.IsOwner {
			return chatItem{}, false // our own replies are already in the chat
		}
		txt := sn.TextMessageDetails.MessageText
		if txt == "" {
			txt = sn.DisplayMessage
		}
		body := cleanChat(txt)
		if body == "" || rude(body) || rude(name) {
			return chatItem{}, false
		}
		return chatItem{false, name + " píše:", clip(body, 52), ""}, true
	}
	return chatItem{}, false
}

// run polls the chat until ctx ends. apiKey is read on every round so a
// newly saved key is used without a restart.
func (w *chatWatcher) run(ctx context.Context, st *store, live func() bool, logf func(string, ...any)) {
	var chatID, page string
	first := true
	wait := func(d time.Duration) bool {
		select {
		case <-ctx.Done():
			return false
		case <-time.After(d):
			return true
		}
	}
	for ctx.Err() == nil {
		c := st.get()
		key := st.apiKey()
		if !live() {
			w.setStatus("čeká na vysílání")
			if !wait(20 * time.Second) {
				return
			}
			continue
		}
		if !c.ChatOverlay {
			w.setStatus("vypnuto")
			chatID = ""
			if !wait(15 * time.Second) {
				return
			}
			continue
		}
		if key == "" {
			w.setStatus("chybí klíč API")
			if !wait(15 * time.Second) {
				return
			}
			continue
		}
		if chatID == "" {
			vid, err := currentLiveVideo(ctx, c.ChatChannel)
			if err != nil {
				w.setStatus("hledám vysílání: " + err.Error())
				if !wait(2 * time.Minute) {
					return
				}
				continue
			}
			var v struct {
				Items []struct {
					Live struct {
						ChatID string `json:"activeLiveChatId"`
					} `json:"liveStreamingDetails"`
				} `json:"items"`
			}
			_, reason, err := getJSON(ctx, "https://www.googleapis.com/youtube/v3/videos?part=liveStreamingDetails&id="+vid+"&key="+url.QueryEscape(key), &v)
			if err != nil || len(v.Items) == 0 || v.Items[0].Live.ChatID == "" {
				msg := "vysílání nemá aktivní chat"
				if err != nil {
					msg = "chyba API: " + err.Error()
				}
				w.setStatus(msg)
				d := 2 * time.Minute
				if reason == "quotaExceeded" || reason == "dailyLimitExceeded" {
					d = time.Hour
				}
				if !wait(d) {
					return
				}
				continue
			}
			chatID, page, first = v.Items[0].Live.ChatID, "", true
			w.mu.Lock()
			w.videoID = vid
			w.mu.Unlock()
			logf("Chat na obrazovce: sleduji chat vysílání %s.", vid)
		}
		u := "https://www.googleapis.com/youtube/v3/liveChat/messages?part=snippet,authorDetails&maxResults=200&liveChatId=" +
			url.QueryEscape(chatID) + "&key=" + url.QueryEscape(key)
		if page != "" {
			u += "&pageToken=" + url.QueryEscape(page)
		}
		var r struct {
			Next    string    `json:"nextPageToken"`
			PollMs  int       `json:"pollingIntervalMillis"`
			Items   []liveMsg `json:"items"`
			Offline string    `json:"offlineAt"`
		}
		code, reason, err := getJSON(ctx, u, &r)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			w.setStatus("chyba chatu: " + err.Error())
			d := chatPollMin
			switch {
			case reason == "quotaExceeded" || reason == "dailyLimitExceeded":
				d = time.Hour
			case code == 403 || code == 404 || reason == "liveChatEnded" || reason == "liveChatNotFound" || reason == "liveChatDisabled":
				chatID = "" // broadcast changed or ended: look for the new one
				d = 2 * time.Minute
			}
			if !wait(d) {
				return
			}
			continue
		}
		page = r.Next
		if r.Offline != "" {
			chatID = ""
		}
		n := 0
		if !first { // don't replay old messages after a start
			for _, m := range r.Items {
				if w.command(m) {
					continue
				}
				if it, ok := toItem(m); ok {
					w.push(it)
					n++
					if it.Super && w.pl != nil {
						if pl := w.pl(); pl != nil {
							pl.Thank()
						}
					}
				}
			}
		}
		first = false
		w.setStatus(fmt.Sprintf("běží (%s)", time.Now().Format("15:04")))
		w.updateStats(ctx, c, key)
		d := time.Duration(r.PollMs) * time.Millisecond
		if d < chatPollMin {
			d = chatPollMin
		}
		if !wait(d) {
			return
		}
	}
}

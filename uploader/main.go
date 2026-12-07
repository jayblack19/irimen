// Gypsi Vibe Uploader – nahraje velké video do YouTube Studia bez ručního
// výběru souboru. Používá vlastní profil Chromu (nezasahuje do běžného Chromu).
//
//	gv-upload login                 otevře okno, kde se jednou přihlásíš do YouTube
//	gv-upload check                 ověří, že je profil přihlášený ke kanálu
//	gv-upload upload <soubor.mp4> [--title "Název"]
//	                                nahraje video jako koncept a vypíše odkaz
//	gv-upload thumb <videoId>=<obrazek.jpg> [...]
//	                                nastaví vlastní miniaturu existujícím videím
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
)

const channelID = "UCQs6Xc7jHWMZqpz6b2mZP0w" // Gypsi Vibe

var (
	studioURL = "https://studio.youtube.com/channel/" + channelID
	uploadURL = studioURL + "/videos/upload?d=ud"
	studioHit = "studio.youtube.com/channel/" + channelID
)

func init() {
	// only for local testing against a mock page
	if u := os.Getenv("GV_TEST_URL"); u != "" {
		studioURL, uploadURL, studioHit = u, u, u
	}
}

func main() {
	if len(os.Args) < 2 {
		// double-click from Explorer = one-time sign-in
		if err := login(); err != nil {
			fmt.Fprintln(os.Stderr, "CHYBA:", err)
		}
		fmt.Println("\nTohle okno se za 20 s zavře samo.")
		time.Sleep(20 * time.Second)
		return
	}
	var err error
	switch os.Args[1] {
	case "login":
		err = login()
	case "check":
		err = withBrowser(15*time.Minute, func(ctx context.Context) error {
			if err := openStudio(ctx, studioURL); err != nil {
				return err
			}
			fmt.Println("OK: profil je přihlášený ke kanálu Gypsi Vibe")
			return nil
		})
	case "upload":
		err = upload(os.Args[2:])
	case "thumb":
		err = thumbs(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "CHYBA:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "použití: gv-upload login | check | upload <soubor> [--title \"Název\"] [--timeout 180m]")
}

func dataDir() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base, _ = os.UserConfigDir()
	}
	return filepath.Join(base, "GypsiVibeUploader")
}

func profileDir() string { return filepath.Join(dataDir(), "profil") }

func findChrome() (string, error) {
	if p := os.Getenv("GV_CHROME"); p != "" {
		return p, nil
	}
	var cands []string
	for _, env := range []string{"PROGRAMFILES", "PROGRAMFILES(X86)", "LOCALAPPDATA"} {
		if b := os.Getenv(env); b != "" {
			cands = append(cands,
				filepath.Join(b, `Google\Chrome\Application\chrome.exe`),
				filepath.Join(b, `Microsoft\Edge\Application\msedge.exe`))
		}
	}
	cands = append(cands, "/usr/bin/google-chrome", "/usr/bin/chromium", "/opt/pw-browsers/chromium")
	for _, c := range cands {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c, nil
		}
	}
	return "", errors.New("nenašel jsem Chrome ani Edge (nastav GV_CHROME)")
}

// login opens a plain browser window (no automation) so that Google sign-in
// isn't blocked. Cookies stay in the dedicated profile.
func login() error {
	exe, err := findChrome()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(profileDir(), 0o700); err != nil {
		return err
	}
	cmd := exec.Command(exe, "--user-data-dir="+profileDir(), "--no-first-run",
		"--no-default-browser-check", "--new-window", studioURL)
	if err := cmd.Start(); err != nil {
		return err
	}
	fmt.Println("Otevřel jsem okno prohlížeče. Přihlas se účtem kanálu Gypsi Vibe,")
	fmt.Println("počkej, až se ukáže YouTube Studio, a okno zavři.")
	return nil
}

func withBrowser(timeout time.Duration, fn func(ctx context.Context) error) error {
	exe, err := findChrome()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(profileDir(), 0o700); err != nil {
		return err
	}
	opts := []chromedp.ExecAllocatorOption{
		chromedp.ExecPath(exe),
		chromedp.UserDataDir(profileDir()),
		chromedp.NoFirstRun,
		chromedp.NoDefaultBrowserCheck,
		chromedp.Flag("disable-blink-features", "AutomationControlled"),
		chromedp.Flag("disable-background-timer-throttling", true),
		chromedp.Flag("disable-backgrounding-occluded-windows", true),
		chromedp.Flag("disable-renderer-backgrounding", true),
		chromedp.WindowSize(1280, 900),
	}
	if os.Getenv("GV_HEADLESS") == "1" {
		opts = append(opts, chromedp.Headless)
	}
	actx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()
	ctx, cancel2 := chromedp.NewContext(actx)
	defer cancel2()
	ctx, cancel3 := context.WithTimeout(ctx, timeout)
	defer cancel3()
	if err := chromedp.Run(ctx); err != nil {
		return fmt.Errorf("prohlížeč se nespustil (není profil otevřený v jiném okně?): %w", err)
	}
	return fn(ctx)
}

func openStudio(ctx context.Context, url string) error {
	if err := chromedp.Run(ctx, chromedp.Navigate(url)); err != nil {
		return err
	}
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		var loc string
		if err := chromedp.Run(ctx, chromedp.Location(&loc)); err != nil {
			return err
		}
		if strings.Contains(loc, "accounts.google.com") || strings.Contains(loc, "ServiceLogin") {
			return errors.New("LOGIN_REQUIRED: profil není přihlášený, spusť `gv-upload login`")
		}
		if strings.Contains(loc, studioHit) {
			var ok bool
			_ = chromedp.Run(ctx, chromedp.Evaluate(`!!document.querySelector('ytcp-app, ytcp-entity-page')`, &ok))
			if ok {
				return nil
			}
		}
		time.Sleep(time.Second)
	}
	var loc string
	_ = chromedp.Run(ctx, chromedp.Location(&loc))
	return fmt.Errorf("YouTube Studio kanálu Gypsi Vibe se nenačetlo (adresa: %s) – je profil přihlášený správným účtem?", loc)
}

var pctRe = regexp.MustCompile(`(\d{1,3})\s?%`)

type result struct {
	VideoID string `json:"videoId"`
	URL     string `json:"url"`
	File    string `json:"file"`
	Status  string `json:"status"`
}

func upload(args []string) error {
	fs := flag.NewFlagSet("upload", flag.ContinueOnError)
	title := fs.String("title", "", "název videa (jinak zůstane název souboru)")
	timeout := fs.Duration("timeout", 180*time.Minute, "nejdelší doba nahrávání")
	var file string
	// allow the file before or after flags
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		file, args = args[0], args[1:]
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if file == "" && fs.NArg() > 0 {
		file = fs.Arg(0)
	}
	if file == "" {
		return errors.New("chybí cesta k souboru")
	}
	abs, err := filepath.Abs(file)
	if err != nil {
		return err
	}
	st, err := os.Stat(abs)
	if err != nil {
		return fmt.Errorf("soubor nenalezen: %w", err)
	}
	fmt.Printf("Soubor: %s (%.1f MB)\n", abs, float64(st.Size())/1e6)

	return withBrowser(*timeout, func(ctx context.Context) error {
		if err := openStudio(ctx, uploadURL); err != nil {
			return err
		}
		// the upload dialog's file input
		sel := `ytcp-uploads-file-picker input[type="file"]`
		wctx, c := context.WithTimeout(ctx, 60*time.Second)
		err := chromedp.Run(wctx, chromedp.WaitReady(sel, chromedp.ByQuery))
		c()
		if err != nil {
			// fallback: open the dialog via the Create button
			_ = chromedp.Run(ctx, chromedp.Evaluate(`(()=>{const b=document.querySelector('#create-icon, ytcp-button#create-icon');b&&b.click();setTimeout(()=>{const u=document.querySelector('#text-item-0, tp-yt-paper-item[test-attribute="upload-beta"]');u&&u.click()},800)})()`, nil))
			wctx, c = context.WithTimeout(ctx, 30*time.Second)
			err = chromedp.Run(wctx, chromedp.WaitReady(sel, chromedp.ByQuery))
			c()
			if err != nil {
				return errors.New("nenašel jsem okno pro nahrání v YouTube Studiu")
			}
		}
		if err := chromedp.Run(ctx, chromedp.SetUploadFiles(sel, []string{abs}, chromedp.ByQuery)); err != nil {
			return fmt.Errorf("vložení souboru selhalo: %w", err)
		}
		fmt.Println("Soubor vložen, nahrávám…")

		// details form appears
		tsel := `ytcp-uploads-dialog #title-textarea #textbox`
		wctx, c = context.WithTimeout(ctx, 120*time.Second)
		err = chromedp.Run(wctx, chromedp.WaitVisible(tsel, chromedp.ByQuery))
		c()
		if err != nil {
			return errors.New("po vložení souboru se neukázal formulář s detaily (limit nahrávání? zkontroluj Studio)")
		}
		if *title != "" {
			err = chromedp.Run(ctx,
				chromedp.Click(tsel, chromedp.ByQuery),
				chromedp.KeyEvent("a", chromedp.KeyModifiers(input.ModifierCtrl)),
				chromedp.KeyEvent("\b"),
				chromedp.ActionFunc(func(ctx context.Context) error { return input.InsertText(*title).Do(ctx) }),
			)
			if err != nil {
				fmt.Println("Upozornění: název se nepodařilo nastavit:", err)
			} else {
				fmt.Println("Název nastaven.")
			}
		}

		res := result{File: abs}
		last := -1
		seenUploading := false
		for {
			var label, link string
			err := chromedp.Run(ctx,
				chromedp.Evaluate(`(document.querySelector('ytcp-uploads-dialog ytcp-video-upload-progress .progress-label')||{}).textContent||''`, &label),
				chromedp.Evaluate(`(()=>{const a=document.querySelector('ytcp-uploads-dialog a[href*="youtu.be/"], ytcp-uploads-dialog a[href*="/shorts/"], ytcp-uploads-dialog a[href*="watch?v="]');return a?a.href:''})()`, &link),
			)
			if err != nil {
				return fmt.Errorf("nahrávání přerušeno: %w (video může být ve Studiu jako neúplný koncept)", err)
			}
			label = strings.TrimSpace(label)
			if os.Getenv("GV_DEBUG") != "" {
				fmt.Printf("[debug] %q\n", label)
			}
			if link != "" && res.URL == "" {
				res.URL = link
				res.VideoID = videoID(link)
				fmt.Println("Odkaz:", link)
			}
			low := strings.ToLower(label)
			if m := pctRe.FindStringSubmatch(label); m != nil && (strings.Contains(low, "nahráv") || strings.Contains(low, "upload")) {
				seenUploading = true
				var p int
				fmt.Sscan(m[1], &p)
				if p/5 != last/5 {
					fmt.Printf("Nahráno %d %%\n", p)
					last = p
				}
			} else if label != "" && (seenUploading || containsAny(low, "dokončen", "complete", "zpracov", "process", "kontrol", "check")) {
				// upload finished (processing / checks / complete)
				if res.URL != "" {
					res.Status = label
					break
				}
			}
			time.Sleep(3 * time.Second)
		}
		// close the dialog – Studio keeps the video as a private draft
		_ = chromedp.Run(ctx, chromedp.Evaluate(`(()=>{const b=document.querySelector('ytcp-uploads-dialog #close-button');b&&b.click();})()`, nil))
		time.Sleep(3 * time.Second)
		out, _ := json.Marshal(res)
		fmt.Println("HOTOVO " + string(out))
		_ = os.MkdirAll(dataDir(), 0o700)
		if f, err := os.OpenFile(filepath.Join(dataDir(), "nahrano.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600); err == nil {
			fmt.Fprintf(f, "%s %s\n", time.Now().Format(time.RFC3339), out)
			f.Close()
		}
		return nil
	})
}

func containsAny(s string, subs ...string) bool {
	for _, x := range subs {
		if strings.Contains(s, x) {
			return true
		}
	}
	return false
}

func videoID(u string) string {
	for _, p := range []string{"youtu.be/", "/shorts/", "watch?v="} {
		if i := strings.Index(u, p); i >= 0 {
			id := u[i+len(p):]
			if j := strings.IndexAny(id, "?&/"); j >= 0 {
				id = id[:j]
			}
			return id
		}
	}
	return ""
}

// thumbs sets a custom thumbnail on existing videos: args are videoId=path pairs.
func thumbs(args []string) error {
	type job struct{ id, path string }
	var jobs []job
	for _, a := range args {
		i := strings.Index(a, "=")
		if i < 1 {
			return fmt.Errorf("špatný argument %q (čekám videoId=cesta)", a)
		}
		abs, err := filepath.Abs(a[i+1:])
		if err != nil {
			return err
		}
		if _, err := os.Stat(abs); err != nil {
			return fmt.Errorf("obrázek nenalezen: %w", err)
		}
		jobs = append(jobs, job{a[:i], abs})
	}
	if len(jobs) == 0 {
		return errors.New("chybí videoId=cesta")
	}
	failed := 0
	err := withBrowser(time.Duration(len(jobs))*3*time.Minute+5*time.Minute, func(ctx context.Context) error {
		if err := openStudio(ctx, studioURL); err != nil {
			return err
		}
		for _, j := range jobs {
			if err := setThumb(ctx, j.id, j.path); err != nil {
				failed++
				fmt.Printf("CHYBA %s: %v\n", j.id, err)
			} else {
				fmt.Printf("OK %s\n", j.id)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if failed > 0 {
		return fmt.Errorf("%d z %d miniatur se nepodařilo nastavit", failed, len(jobs))
	}
	fmt.Println("HOTOVO všechny miniatury nastaveny")
	return nil
}

func setThumb(ctx context.Context, id, path string) error {
	if err := chromedp.Run(ctx, chromedp.Navigate("https://studio.youtube.com/video/"+id+"/edit")); err != nil {
		return err
	}
	sel := `input[type="file"][accept*="image"]`
	wctx, c := context.WithTimeout(ctx, 60*time.Second)
	err := chromedp.Run(wctx, chromedp.WaitReady(sel, chromedp.ByQuery))
	c()
	if err != nil {
		return errors.New("nenašel jsem pole pro miniaturu")
	}
	time.Sleep(2 * time.Second)
	if err := chromedp.Run(ctx, chromedp.SetUploadFiles(sel, []string{path}, chromedp.ByQuery)); err != nil {
		return fmt.Errorf("vložení obrázku selhalo: %w", err)
	}
	// wait for the Save button to become enabled, then click it
	saveJS := `(()=>{const b=document.querySelector('ytcp-button#save');if(!b)return 'none';if(b.hasAttribute('disabled')||b.getAttribute('aria-disabled')==='true')return 'disabled';b.click();return 'clicked'})()`
	var st string
	for i := 0; i < 60; i++ {
		time.Sleep(time.Second)
		if err := chromedp.Run(ctx, chromedp.Evaluate(saveJS, &st)); err != nil {
			return err
		}
		if st == "clicked" {
			break
		}
	}
	if st != "clicked" {
		return fmt.Errorf("tlačítko Uložit se neaktivovalo (%s)", st)
	}
	// wait until saved (button disabled again)
	doneJS := `(()=>{const b=document.querySelector('ytcp-button#save');return !b||b.hasAttribute('disabled')||b.getAttribute('aria-disabled')==='true'})()`
	for i := 0; i < 60; i++ {
		time.Sleep(time.Second)
		var done bool
		if err := chromedp.Run(ctx, chromedp.Evaluate(doneJS, &done)); err != nil {
			return err
		}
		if done {
			time.Sleep(2 * time.Second)
			return nil
		}
	}
	return errors.New("uložení se nedokončilo")
}

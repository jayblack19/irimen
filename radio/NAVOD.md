# Gypsi Vibe Radio – návod

Aplikace pustí písničky z jedné složky jako nonstop rádio na YouTube (a volitelně i na Facebook a další platformy).
Obraz: prolínající se obrázky z klipu Lokes lokes (Báro Fero a lowrider), zvuková vlna,
název rádia, červené „ŽIVĚ“, název písně, která právě hraje, a která půjde jako další.
OBS ani nic dalšího není potřeba, ffmpeg je přibalený.

## Instalace

1. Spusť `GypsiVibeRadio-Setup-1.2.0.exe`.
2. Když Windows ukáže modré okno „Systém Windows ochránil váš počítač“, klikni na
   **Další informace** a potom **Přesto spustit**. (Aplikace nemá placený podpis od Microsoftu.)
3. Klikni na Další, Instalovat, Dokončit. Instalace nepotřebuje heslo správce.

## První spuštění

Otevře se ovládací panel v prohlížeči (adresa `http://127.0.0.1:47811`, běží jen na tomhle počítači).

1. **Složka s písničkami**: klikni na Vybrat… a vyber složku s mp3/wav. Dávej tam jen vlastní
   písně Gypsi Vibe. Nové písně, které do složky přidáš, se samy zařadí do dalšího kola.
2. Klikni na **🖼 Náhled obrazu**, ať vidíš, jak bude stream vypadat.
3. Klikni na **🎬 Zkušební video (30 s)**. Aplikace natočí 30 s a samo se to otevře. Nic se nevysílá.
4. **Klíč streamu**: YouTube Studio → Vytvořit → Spustit živé vysílání → záložka Stream →
   zkopíruj **Klíč streamu** a vlož ho do aplikace. Klíč se uloží šifrovaně jen v tomhle počítači.
   Nikomu ho neposílej, kdo ho má, může vysílat na tvůj kanál.
5. V YouTube Studiu u streamu nastav název, popis, miniaturu a **vypni Automatické ukončení**
   (Auto-stop), aby se vysílání po výpadku internetu samo navázalo.
6. Klikni na **▶ Spustit vysílání na YouTube**. Za 10–30 s se obraz objeví v YouTube Studiu.

## Co aplikace umí

- Hraje dokola, náhodně (shuffle) nebo podle názvu, a vyrovnává hlasitost písní.
- **Bloky podle stylů**: každá podsložka ve složce s hudbou je jeden styl (např. `1 Balady`, `2 Čardáš`, `3 Party`).
  Styly se střídají po blocích (výchozí 4 písně) a na obrazovce je vidět „TEĎ HRAJE • ČARDÁŠ“.
- Název písně bere z ID3 tagu (umělec – název), jinak z názvu souboru.
- Když spadne internet, sama se znovu připojí (3 s, 6 s, 12 s … max. 1 min).
- Dokud vysílá, nenechá počítač usnout.
- **Další písnička** přeskočí aktuální písničku.
- Rádiový vzhled: točící se gramofonová deska, hodiny, ukazatel průběhu písně (0:45 / 3:20)
  a růžový pruh s výzvami (odběr, členství, seriál, TikTok…). Výzvy se upravují v aplikaci
  v části „Výzvy na obrazovce“, každá na samostatném řádku.
- Volitelně: vlastní obrázky nebo video na pozadí, jingly („Posloucháte Gypsi Vibe Radio“) po každých N písních.

### Speciální složky v jinglech
- **uvody stylu** – úvod bloku; název souboru začíná číslem stylu („2 - Cardas.mp3“).
- **cele hodiny** – hlášení času; název začíná hodinou 0–23, hraje po první celé hodině.
- **specialni program** – mimořádné vysílání (např. Silvestr). Každá podsložka se jmenuje
  „RRRR-MM-DD HHMM-HHMM název“ (např. „2026-12-31 2000-0030 Silvestr“). Uvnitř:
  - styles.txt – čísla stylů, které v programu hrají (jedno na řádek, např. 2),
  - „HHMM …mp3“ – hláška ve zvolený čas (při další změně písně),
  - „PRESNE HHMMSS …mp3“ – pustí se přesně na sekundu a utne písničku
    (je-li v názvu „odpocet“, na obrazovce běží odpočet do celé minuty),
  - ostatní mp3 – jingly programu místo běžných.
- Volitelně: po zapnutí počítače začne vysílat sama (zaškrtni „Spouštět s Windows“ při instalaci
  a v aplikaci „Po zapnutí počítače začít vysílat samo“).
- Seznam odehraných písní: `%APPDATA%\GypsiVibeRadio\historie.txt`, záznam: `radio.log`.

## Další platformy (Facebook, Instagram, TikTok) – od verze 1.2.0

V nastavení rozbal **Další platformy**. Jsou tam 3 místa (Facebook, Instagram, TikTok, názvy jde přepsat).
U každého: zaškrtni „vysílat i sem“, vlož **adresu serveru** a **klíč streamu**, ulož. Zapnutí a vypnutí
se projeví hned, YouTube se kvůli tomu nepřeruší.

- Obraz se kóduje jen jednou, na další platformy jde kopie. Procesor to skoro nezatíží,
  ale každá platforma navíc potřebuje **asi 3 Mbit/s uploadu** (YouTube + Facebook = asi 6 Mbit/s).
- YouTube má vždy přednost. Když jiná platforma spadne, aplikace ji sama znovu připojí
  (5 s, 10 s … max. 2 min) a YouTube běží dál.
- **Restart každých N hodin**: Facebook ukončí živé video po 8 hodinách, proto je u něj výchozí 7,9 h.
- **Facebook stránka**: Meta Business Suite → Živé video → Streamovací software, zapni **Trvalý klíč streamu**.
  Server je `rtmps://live-api-s.facebook.com:443/rtmp/` (už je předvyplněný). Stránka musí mít aspoň
  100 sledujících a být starší než 60 dní.
- **Instagram**: klíč se mění při každém vysílání, živé vysílání je krátké a musí se ručně spustit
  v Live Produceru na instagram.com. Na 24/7 to není.
- **TikTok**: jen pokud má účet přístup k LIVE Studiu / klíči streamu (zhruba od 1 000 sledujících, 18+).
  TikTok nemá rád předtočené vysílání bez moderátora, hrozí omezení LIVE.

## Důležité

- Počítač musí běžet, dokud má rádio vysílat. Doporučený upload aspoň 5 Mbit/s (720p).
- První start vysílání si připraví pozadí (1–3 minuty), další starty jsou hned.
- Písně, které jsou na DistroKidu se zapnutým YouTube Content ID, může YouTube označit i ve tvém
  vlastním streamu. Kanál Gypsi Vibe přidej v DistroKidu na whitelist (allowlist), ať stream nikdo neblokuje.
- Živé vysílání delší než 12 hodin YouTube neukládá jako celý záznam, to je normální.
- Odinstalace: Nabídka Start → Gypsi Vibe Radio → Odinstalovat.

## Chat a Superchaty na obrazovce (od verze 1.5.0)

Rádio samo čte živý chat vysílání a ukazuje v obraze nové komentáře (modrý rámeček vpravo nahoře, 12 s) a Superchaty, Super nálepky a členství (zlatý rámeček, 20 s). Potřebuje **klíč API** pro YouTube Data API v3 (Google Cloud, zdarma). Vkládá se v Nastavení → „Chat a Superchaty na obrazovce“ a ukládá se šifrovaně jen v tomto PC.

- Chat se kontroluje nejvýš jednou za 50 s (denní limit API zdarma je 10 000 jednotek, jedno načtení stojí 5).
- Živé vysílání se hledá na stránce kanálu (`@GypsiVibe/live`), to limit nespotřebuje.
- Odkazy, emoji, sprostá slova a vlastní zprávy kanálu se nezobrazují.
- Trvalý řádek s výzvou k podpoře („★ Podpořte naše rádio…“) se nastavuje tamtéž; prázdný = nezobrazovat.

# Gypsi Vibe Radio – návod

Aplikace pustí písničky z jedné složky jako nonstop rádio na YouTube.
Obraz: prolínající se obrázky z klipu Lokes lokes (Báro Fero a lowrider), zvuková vlna,
název rádia, červené „ŽIVĚ“, název písně, která právě hraje, a která půjde jako další.
OBS ani nic dalšího není potřeba, ffmpeg je přibalený.

## Instalace

1. Spusť `GypsiVibeRadio-Setup-1.1.0.exe`.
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
- Volitelně: po zapnutí počítače začne vysílat sama (zaškrtni „Spouštět s Windows“ při instalaci
  a v aplikaci „Po zapnutí počítače začít vysílat samo“).
- Seznam odehraných písní: `%APPDATA%\GypsiVibeRadio\historie.txt`, záznam: `radio.log`.

## Důležité

- Počítač musí běžet, dokud má rádio vysílat. Doporučený upload aspoň 5 Mbit/s (720p).
- První start vysílání si připraví pozadí (1–3 minuty), další starty jsou hned.
- Písně, které jsou na DistroKidu se zapnutým YouTube Content ID, může YouTube označit i ve tvém
  vlastním streamu. Kanál Gypsi Vibe přidej v DistroKidu na whitelist (allowlist), ať stream nikdo neblokuje.
- Živé vysílání delší než 12 hodin YouTube neukládá jako celý záznam, to je normální.
- Odinstalace: Nabídka Start → Gypsi Vibe Radio → Odinstalovat.

# PrintMarket – tržiště 3D modelů pro tisk

Web podobný Cults3D:
- Designéři si založí účet, nahrají 3D modely (STL, 3MF, OBJ, STEP, ZIP…) s fotkami a nastaví cenu.
- Kupující z celého světa si model koupí kartou, hned ho stáhnou a vytisknou.
- **Ty jako provozovatel dostáváš procenta z každého prodeje** (výchozí 20 %, nastavitelné).

## Co web umí

| Pro koho | Funkce |
|---|---|
| Návštěvník | úvodní stránka, hledání, kategorie, řazení, filtr „zdarma“, detail modelu s galerií a **interaktivním 3D náhledem**, profily designérů |
| Kupující | registrace a přihlášení, nákup, knihovna zakoupených modelů, stahování, recenze s hvězdičkami (jen po nákupu) |
| Designér | panel s prodeji a výdělky, nahrávání, úpravy a mazání modelů, nastavení licence, výplaty přes Stripe Connect nebo ručně (PayPal/IBAN) |
| Ty (admin) | celkové tržby, tvoje provize, kolik dlužíš kterému designérovi, zápis ručních výplat, skrývání modelů |

Další vlastnosti:
- **Jazyky:** angličtina a čeština. Jazyk se vybere podle prohlížeče a jde přepnout v patičce. Další jazyk přidáš v `src/i18n.js`.
- **Měna:** všechny ceny jsou v jedné měně (výchozí EUR). Kupující platí kartou z jakékoli země a převod měny udělá banka nebo Stripe.
- **Zabezpečení:** soubory modelů nejsou veřejné, stáhne je jen ten, kdo zaplatil. Dál je tu ochrana formulářů (CSRF), hesla uložená přes bcrypt, omezení pokusů o přihlášení a kontrola typů nahrávaných souborů.
- Kdo se zaregistruje **první**, stane se administrátorem (nebo ten, jehož e-mail je v `ADMIN_EMAIL`).

## Spuštění

Potřebuješ Node.js 22.13 nebo novější.

```bash
cd modelarna
npm install
cp .env.example .env      # a uprav hodnoty
npm start                 # web běží na http://localhost:3000
npm test                  # automatický test celého nákupu
```

Bez klíče Stripe běží web v **demo režimu**: celé to vyzkoušíš, ale platba se jen nasimuluje.

## Jak se dělí peníze

Příklad pro model za 10 € a provizi 20 %:

- Kupující zaplatí 10 €.
- **Ty dostaneš 2 €.** Z toho se ještě odečte poplatek Stripe, zhruba 1,5 % + 0,25 € u evropských karet.
- Designér dostane 8 €.

Designér může dostat peníze dvěma způsoby:

1. **Automaticky přes Stripe Connect** (doporučeno). Designér v sekci *Panel designéra → Výplaty* klikne na „Připojit Stripe“ a vyplní údaje. Od té doby Stripe při každém prodeji pošle jeho podíl rovnou jemu a tvoje provize zůstane tobě. Funguje to ve 40+ zemích.
2. **Ručně.** Pro designéry ze zemí, kde Stripe není, se podíl vede jako zůstatek. V administraci vidíš, kolik komu dlužíš. Pošleš mu peníze například přes PayPal a výplatu zapíšeš.

## Nastavení Stripe (skutečné platby)

1. Založ si účet na [stripe.com](https://stripe.com) a ověř firmu nebo živnost.
2. V nastavení zapni **Connect** a zvol typ účtů *Express*.
3. Do `.env` dej `STRIPE_SECRET_KEY` (začíná `sk_live_…`, pro testování `sk_test_…`).
4. V části *Developers → Webhooks* přidej endpoint `https://tvoje-domena.com/webhooks/stripe` s událostmi:
   - `checkout.session.completed`
   - `checkout.session.async_payment_succeeded`
   - `account.updated`

   Do `STRIPE_WEBHOOK_SECRET` vlož podpisový klíč (`whsec_…`).
5. Nastav `BASE_URL` na adresu svého webu (s https).
6. Volitelně zapni `STRIPE_AUTOMATIC_TAX=true`. Stripe Tax pak spočítá DPH podle země kupujícího, což se v EU u digitálního zboží platí podle země zákazníka (režim OSS).

## Nasazení na internet

Aplikace ukládá data do SQLite (`data/`) a soubory do `uploads/`. Proto potřebuje server s **trvalým diskem**, třeba:
- VPS (Hetzner, DigitalOcean): `npm start` za Nginx s HTTPS,
- Railway nebo Render s připojeným diskem.

Nastav `NODE_ENV=production` a dlouhý náhodný `SESSION_SECRET`. Data i nahrané soubory pravidelně zálohuj.

## Než to pustíš do světa (právní minimum)

- **Obchodní podmínky a zásady ochrany osobních údajů (GDPR).** Musí obsahovat výši provize, licence modelů a pravidla vracení peněz u digitálního obsahu.
- **Autorská práva.** Musí existovat postup, jak nahlásit ukradený model a jak ho stáhnout (vyžaduje evropské nařízení DSA i americký DMCA). Prozatím model skryješ v administraci.
- **Daně.** Provize je tvůj příjem. DPH u prodejů koncovým zákazníkům v EU řeš s účetním, Stripe Tax ji umí spočítat.

## Struktura

```
src/
  server.js        – spuštění aplikace
  config.js        – nastavení z .env
  db.js            – databáze (SQLite)
  i18n.js          – překlady EN / CS
  payments.js      – Stripe, demo platby, rozdělení provize
  uploads.js       – nahrávání souborů
  routes/          – stránky (veřejné, účty, nákup, panel designéra, admin)
views/             – šablony stránek (EJS)
public/            – CSS a 3D prohlížeč (three.js)
test/              – automatický test
```

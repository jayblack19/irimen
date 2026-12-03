# Uklízeč Claude karet (rozšíření pro Chrome)

Claude při práci otevírá karty ve skupinách „Claude“ a starší práce je už neumí zavřít.
Toto rozšíření je zavírá samo.

## Co dělá
- Každých 5 minut projde karty ve skupinách, jejichž název obsahuje „Claude“.
- Kartu, která se 45 minut nehnula (nezměnila adresu, název ani stav), zavře. Limit jde změnit.
- Karty v YouTube Studiu mají delší limit (3 hodiny).
- Tlačítko „Uklidit Claude karty teď“ zavře hned všechny Claude karty, které nejsou chráněné.
- Na ikoně ukazuje, kolik Claude karet je právě otevřených.

## Co nikdy nezavře
- karty mimo skupinu „Claude“ (tvoje vlastní),
- připnuté karty, kartu, kterou máš právě otevřenou, a kartu, která hraje zvuk,
- karty, které se zrovna načítají,
- živé vysílání (YouTube Studio livestreaming, live_dashboard), localhost,
- YouTube Studio, když v názvu karty běží nahrávání (procenta).

## Instalace (jednou)
1. V Chromu otevři `chrome://extensions`.
2. Vpravo nahoře zapni **Režim pro vývojáře**.
3. Klikni **Načíst rozbalené** a vyber složku `uklizec-claude-karet`.

Pak si ikonu připni přes dílek puzzle vedle adresního řádku.

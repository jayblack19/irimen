# Baro Drom

Běžecká 3D hra ze světa seriálu „Šéfové z Gypsi Vibe“ (Jiří 3. 12. vybral tento styl místo volného města). Zdarma, s reklamami za odměnu.

- Návrh hry: https://claude.ai/artifact/3wmxEnvtgb3gAdQRdzMY4K
- Engine: three.js r149 (`www/three.min.js`), čistý JavaScript bez sestavování (`www/runner.js`).
- Cíl: prohlížeč na PC i mobilu, později Android přes Capacitor (složka `www/` = webDir).

## Hratelná ukázka (v2)

Báro Fero utíká ulicemi Bachtalo Foros před gorilou z MegaBeatu: 3 pruhy, skok, skluz, sbírá zlaté desky Gypsi Vibe, uhýbá plotkům, prádlu, autům a vlakům (některé jedou proti němu). Vylepšení: Ferova kára (nezranitelnost), Mirkovy housle (magnet na desky), Ricův mobil (2× desky).
v2: kloubové postavy s plynulými pózami (běh, skok, skluz), pružný přesun mezi pruhy, jiskry a prach, čáry rychlosti, podrobnější domy (okenice, markýzy, balkony, lavičky, lampy), západ slunce s mraky, otřesy a vibrace na mobilu, pauza. Během běhů se sbírá 9 Ferových dětí a Gejzova zlatá kazeta (napojení na seriál). Odemykání postav za zlaté desky (Bengory, Rico, Mirek), rekord a postup v localStorage, pokračování za reklamu (zatím jen ukázka), rádio se 4 vlastními skladbami.

Spuštění lokálně:

```
cd hra/baro-drom/www
python3 -m http.server 8000
# otevři http://localhost:8000
```

Ovládání: PC šipky/WASD (nahoru skok, dolů skluz, mezerník skok, P/Esc pauza). Mobil: velká tlačítka dole (vlevo ◀ ▶, vpravo skok a skluz) nebo swipe; při startu se hra přepne na celou obrazovku a při odchodu z aplikace se sama pozastaví.

Hudba v `www/assets/` jsou jen vlastní skladby Gypsi Vibe (žádné covery).

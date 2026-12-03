# Baro Drom

Běžecká 3D hra ze světa seriálu „Šéfové z Gypsi Vibe“ (Jiří 3. 12. vybral tento styl místo volného města). Zdarma, s reklamami za odměnu.

- Návrh hry: https://claude.ai/artifact/3wmxEnvtgb3gAdQRdzMY4K
- Engine: three.js r149 (`www/three.min.js`), čistý JavaScript bez sestavování (`www/runner.js`).
- Cíl: prohlížeč na PC i mobilu, později Android přes Capacitor (složka `www/` = webDir).

## Hratelná ukázka

Báro Fero utíká ulicemi Bachtalo Foros před gorilou z MegaBeatu: 3 pruhy, skok, skluz, zlaťáky, překážky (plotky, prádlo, auta, vagony). Vylepšení: Ferova kára (nezranitelnost), Mirkovy housle (magnet), Ricův mobil (2× zlaťáky). Během běhů se sbírá 9 Ferových dětí a Gejzova zlatá kazeta (napojení na seriál). Odemykání postav za zlaťáky (Bengory, Rico, Mirek), rekord a postup v localStorage, pokračování za reklamu (zatím jen ukázka), rádio se 4 vlastními skladbami.

Spuštění lokálně:

```
cd hra/baro-drom/www
python3 -m http.server 8000
# otevři http://localhost:8000
```

Ovládání: PC šipky/WASD (nahoru skok, dolů skluz, mezerník skok). Mobil: swipe doleva/doprava/nahoru/dolů, ťuknutí = skok.

Hudba v `www/assets/` jsou jen vlastní skladby Gypsi Vibe (žádné covery).

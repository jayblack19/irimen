# Baro Drom

Hra ze světa seriálu „Šéfové z Gypsi Vibe“. Volné město shora (chůze, auta, rádio s hudbou Gypsi Vibe), příběhové mise a minihry. Zdarma, s reklamami za odměnu.

- Návrh hry: https://claude.ai/artifact/3wmxEnvtgb3gAdQRdzMY4K
- Engine: Phaser 3.80.1 (`www/phaser.min.js`), čistý JavaScript bez sestavování.
- Cíl: prohlížeč na PC i mobilu, později Android přes Capacitor (složka `www/` = webDir).

## Hratelná ukázka

Kapitola 2, mise „Kde jsou děti?“: Báro Fero hledá ve městě svých 9 dětí. Obsahuje úvodní dialog, chůzi, Ferovu káru, provoz, minimapu, rádio se 4 vlastními skladbami, lajky, Gejzovu zlatou kazetu (napojení na seriál), ukázku reklamy za nápovědu a výsledkovou obrazovku.

Spuštění lokálně:

```
cd hra/baro-drom/www
python3 -m http.server 8000
# otevři http://localhost:8000
```

Ovládání: PC šipky/WASD, E auto, R rádio, H nápověda. Mobil: palcem vlevo pohyb, tlačítka vpravo.

Hudba v `www/assets/` jsou jen vlastní skladby Gypsi Vibe (žádné covery).

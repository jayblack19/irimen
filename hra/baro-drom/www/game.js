// Baro Drom – hratelná ukázka (kapitola 2: Báro Fero a devět dětí)
// Phaser 3, jeden kód pro prohlížeč i Android (Capacitor).
{
const T = 64;                 // velikost dlaždice
const MW = 50, MH = 40;       // mapa v dlaždicích
const WW = MW * T, WH = MH * T;
const ROADS_X = [8, 22, 36];  // středy svislých silnic (dlaždice)
const ROADS_Y = [8, 20, 32];  // středy vodorovných silnic
const BX = [[0, 7], [10, 21], [24, 35], [38, 50]];
const BY = [[0, 7], [10, 19], [22, 31], [34, 40]];
const FONT = 'Rubik, system-ui, sans-serif';
const C = { gold: 0xf4c54a, wine: 0x7a1530, night: 0x140d16, ink: '#2a1a12' };

const TRACKS = [
  { key: 'lokes', name: 'BARO FERO – Lokes, lokes' },
  { key: 'chandzali', name: 'Gypsi Vibe – Chandžaľi' },
  { key: 'kamiben', name: 'Gypsi Vibe – Kamiben' },
  { key: 'karacona', name: 'BARO FERO – Bachtale Karačoňa' },
];

// sdílený vstup z virtuálního joysticku
const PAD = { x: 0, y: 0, mag: 0 };
const tc = (x) => x * T + T / 2;
let seed = 7;
const rnd = () => (seed = seed * 16807 % 2147483647) / 2147483647;

// ---------- Textury kreslené kódem ----------
function person(scene, key, o) {
  const g = scene.make.graphics({ add: false });
  const s = o.size || 1, cx = 32, cy = 32;
  g.fillStyle(0x000000, 0.25); g.fillEllipse(cx + 3, cy + 4, 34 * s, 46 * s);
  g.fillStyle(o.shirt); g.fillEllipse(cx, cy, 26 * s, 42 * s);
  if (o.vest) { g.fillStyle(o.vest); g.fillEllipse(cx - 2 * s, cy, 14 * s, 38 * s); }
  g.fillStyle(o.skin || 0xb9784a);
  g.fillCircle(cx + 8 * s, cy - 18 * s, 5 * s); g.fillCircle(cx + 8 * s, cy + 18 * s, 5 * s);
  g.fillCircle(cx + 2 * s, cy, 11 * s);
  if (o.hat) { g.fillStyle(0x111111); g.fillCircle(cx + 1 * s, cy, 15 * s); g.fillStyle(0x2b2b2b); g.fillCircle(cx + 1 * s, cy, 10 * s); }
  else { g.fillStyle(o.hair || 0x1b1410); g.fillCircle(cx - 1 * s, cy, 9.5 * s); }
  if (o.glasses) { g.fillStyle(0x000000); g.fillRect(cx + 9 * s, cy - 6 * s, 3 * s, 12 * s); }
  if (o.extra) o.extra(g, cx, cy, s);
  g.generateTexture(key, 64, 64); g.destroy();
}

function car(scene, key, body, trim, long) {
  const g = scene.make.graphics({ add: false });
  const L = long ? 104 : 84, W = 46, x0 = (112 - L) / 2, y0 = (56 - W) / 2;
  g.fillStyle(0x000000, 0.3); g.fillRoundedRect(x0 + 4, y0 + 5, L, W, 12);
  g.fillStyle(0x151515); [[x0 + 14, y0 - 3], [x0 + L - 28, y0 - 3], [x0 + 14, y0 + W - 5], [x0 + L - 28, y0 + W - 5]].forEach(([x, y]) => g.fillRoundedRect(x, y, 16, 8, 3));
  g.fillStyle(body); g.fillRoundedRect(x0, y0, L, W, 13);
  if (trim) { g.fillStyle(trim); g.fillRect(x0 + 8, y0 + 4, L - 16, 3); g.fillRect(x0 + 8, y0 + W - 7, L - 16, 3); }
  g.fillStyle(0x9fd3ff, 0.85); g.fillRoundedRect(x0 + L * 0.58, y0 + 7, L * 0.16, W - 14, 5);
  g.fillStyle(0x6aa4cc, 0.85); g.fillRoundedRect(x0 + L * 0.16, y0 + 8, L * 0.1, W - 16, 4);
  g.fillStyle(0xffffff, 0.18); g.fillRoundedRect(x0 + L * 0.3, y0 + 9, L * 0.26, W - 18, 5);
  g.fillStyle(0xfff3b0); g.fillCircle(x0 + L - 4, y0 + 9, 4); g.fillCircle(x0 + L - 4, y0 + W - 9, 4);
  g.fillStyle(0xd0302f); g.fillRect(x0, y0 + 6, 3, 8); g.fillRect(x0, y0 + W - 14, 3, 8);
  g.generateTexture(key, 112, 56); g.destroy();
}

function icons(scene) {
  let g = scene.make.graphics({ add: false });
  g.fillStyle(0xe0245e); g.fillCircle(11, 11, 8); g.fillCircle(25, 11, 8); g.fillTriangle(4, 15, 32, 15, 18, 31);
  g.fillStyle(0xffffff, 0.5); g.fillCircle(9, 9, 3);
  g.generateTexture('lajk', 36, 34); g.destroy();
  g = scene.make.graphics({ add: false });
  g.fillStyle(C.gold); g.fillRoundedRect(2, 6, 44, 28, 4); g.fillStyle(0x3a2a10); g.fillRoundedRect(8, 10, 32, 12, 3);
  g.fillStyle(C.gold); g.fillCircle(16, 16, 4); g.fillCircle(32, 16, 4); g.fillStyle(0x7a5a10); g.fillRect(12, 26, 24, 5);
  g.generateTexture('kazeta', 48, 40); g.destroy();
  g = scene.make.graphics({ add: false });
  g.fillStyle(0x000000, 0.25); g.fillCircle(52, 54, 44);
  g.fillStyle(0x24562d); g.fillCircle(48, 48, 44); g.fillStyle(0x2f6e39); g.fillCircle(42, 42, 34); g.fillStyle(0x3d8a48); g.fillCircle(36, 36, 20);
  g.generateTexture('strom', 100, 100); g.destroy();
  g = scene.make.graphics({ add: false });
  g.fillStyle(0xffffff); g.fillTriangle(0, 0, 36, 18, 0, 36); g.fillStyle(C.gold); g.fillTriangle(4, 6, 28, 18, 4, 30);
  g.generateTexture('sipka', 36, 36); g.destroy();
  g = scene.make.graphics({ add: false });
  g.fillStyle(0x3b8f3f); g.fillCircle(20, 20, 18); g.fillStyle(0x4fae52); g.fillCircle(15, 15, 10);
  g.generateTexture('ker', 40, 40); g.destroy();
}

const KIDS = [
  { name: 'Ferko', shirt: 0x2e86de, tx: 13, ty: 12, mode: 'stay', line: 'Tati, já se neschovával. Já jen kontroloval slepice.' },
  { name: 'Bibi', shirt: 0xff6fa8, tx: 18, ty: 16, mode: 'stay', line: 'Dykh, tati! Našel jsi mě za pár minut. Minule ti to trvalo dva dny.' },
  { name: 'Džoni', shirt: 0xf39c12, tx: 29, ty: 17, mode: 'stay', line: 'Chtěl jsem nahrát album. Mirek říkal, že nejdřív se musím naučit mluvit.' },
  { name: 'Lili', shirt: 0x9b59b6, tx: 17, ty: 27, mode: 'stay', line: 'Prodala jsem tvůj starý klobouk. Dala jsem slevu, byl fakt starý.' },
  { name: 'Roman', shirt: 0x27ae60, tx: 30, ty: 26, mode: 'run', area: [25, 23, 34, 30], line: 'Nechytíš mě, jsi moc velkej! … Dobře, chytíš.' },
  { name: 'Esmeralda', shirt: 0xe74c3c, tx: 26, ty: 29, mode: 'stay', line: 'Rico mě natáčel, prý budu virální. Mám tři views a dvě jsou od něj.' },
  { name: 'Kevin', shirt: 0x1abc9c, tx: 22, ty: 21, mode: 'scooter', line: 'Tati, tvoje kára je pomalejší než moje koloběžka… Aha, není.' },
  { name: 'Mária', shirt: 0xf1c40f, tx: 46, ty: 27, mode: 'stay', line: 'Chtěla jsem jet za babičkou Růžou. Vlak jel, já ne.' },
  { name: 'Malý Fero', shirt: 0x34495e, tx: 47, ty: 11, mode: 'stay', line: 'Hledal jsem tě, tati. To ty ses ztratil, ne já.' },
];

// ---------- Úvodní obrazovka ----------
class Menu extends Phaser.Scene {
  constructor() { super('Menu'); }
  preload() {
    const st = document.getElementById('stav');
    this.load.on('progress', (p) => { if (st) st.textContent = 'Načítám hru… ' + Math.round(p * 100) + ' %'; });
    ['fero', 'mirek', 'jirka', 'rico', 'gejza'].forEach((k) => this.load.image('p_' + k, 'assets/p_' + k + '.png'));
    TRACKS.forEach((t) => this.load.audio(t.key, 'assets/' + t.key + '.mp3'));
  }
  create() {
    const n = document.getElementById('nacitam'); if (n) n.remove();
    person(this, 'fero', { shirt: 0x2a1f1a, vest: 0xc9a227, hat: true, size: 1.35 });
    person(this, 'mirek', { shirt: 0x1f2f5c });
    person(this, 'jirka', { shirt: 0x1a1a1a, glasses: true });
    person(this, 'rico', { shirt: 0x111111, glasses: true });
    KIDS.forEach((k, i) => person(this, 'kid' + i, { shirt: k.shirt, size: 0.68 }));
    person(this, 'kid9', { shirt: 0xffffff, size: 0.68 });
    car(this, 'kara', 0x6d1027, C.gold, true);
    [0x3d6fb6, 0xd9d9d9, 0x2f8f6b, 0xc96a1b, 0x4b4b55].forEach((c, i) => car(this, 'auto' + i, c, null, false));
    icons(this);

    const { width: W, height: H } = this.scale;
    this.add.rectangle(W / 2, H / 2, W, H, C.night);
    const g = this.add.graphics();
    for (let i = 0; i < 40; i++) { g.fillStyle(C.gold, 0.08 + rnd() * 0.2); g.fillCircle(rnd() * W, rnd() * H * 0.6, 1 + rnd() * 2); }
    g.fillStyle(C.wine); g.fillRect(0, H * 0.72, W, H * 0.28);
    g.fillStyle(0x4e0b1d); for (let x = 0; x < W; x += 90) g.fillRect(x, H * 0.66 - (x % 270) / 6, 70, H * 0.1 + (x % 270) / 6);
    this.add.image(W * 0.74, H * 0.62, 'p_fero').setScale(1.45);
    this.add.text(70, 130, 'BARO DROM', { fontFamily: FONT, fontStyle: '800', fontSize: '92px', color: '#f4c54a' }).setShadow(4, 6, '#000', 0, true, true);
    this.add.text(74, 238, 'Hra ze světa Šéfové z Gypsi Vibe', { fontFamily: FONT, fontSize: '28px', color: '#f7e9d4' });
    this.add.text(74, 300, 'Kapitola 2: Báro Fero a devět dětí', { fontFamily: FONT, fontStyle: '800', fontSize: '30px', color: '#ffffff' });
    this.add.text(74, 346, 'Hratelná ukázka', { fontFamily: FONT, fontSize: '20px', color: '#e9b8c4' });
    const b = this.add.rectangle(240, 470, 330, 84, C.gold).setInteractive({ useHandCursor: true });
    this.add.text(240, 470, 'HRÁT', { fontFamily: FONT, fontStyle: '800', fontSize: '40px', color: C.ink }).setOrigin(0.5);
    this.add.text(74, 540, 'PC: šipky nebo WASD, E auto, R rádio, H nápověda\nMobil: palcem vlevo pohyb, tlačítka vpravo', { fontFamily: FONT, fontSize: '18px', color: '#f7e9d4', lineSpacing: 6 });
    const go = () => { this.scene.start('City'); this.scene.launch('UI'); };
    b.on('pointerdown', go);
    this.input.keyboard.once('keydown-ENTER', go);
    this.input.keyboard.once('keydown-SPACE', go);
  }
}

// ---------- Město ----------
class City extends Phaser.Scene {
  constructor() { super('City'); }
  create() {
    seed = 11;
    this.ui = this.scene.get('UI');
    this.state = { kids: 0, lajky: 0, kazeta: false, start: this.time.now, inCar: false, busy: true, done: false, track: 0, hintUntil: 0 };
    this.physics.world.setBounds(0, 0, WW, WH);
    this.walls = this.physics.add.staticGroup();
    this.mini = [];
    this.drawWorld();

    // auto (Ferova kára)
    this.kara = this.physics.add.image(tc(14), tc(20) - 40, 'kara').setDepth(5);
    this.kara.body.setCircle(26, 30, 2); this.kara.setCollideWorldBounds(true);
    this.kara.heading = 0; this.kara.speed = 0; this.kara.setDrag(0);
    // hráč
    this.hrac = this.physics.add.image(tc(15), tc(18), 'fero').setDepth(6);
    this.hrac.body.setCircle(18, 14, 14); this.hrac.setCollideWorldBounds(true);
    this.physics.add.collider(this.hrac, this.walls);
    this.physics.add.collider(this.kara, this.walls, () => { this.kara.speed *= 0.35; });

    // NPC
    this.npc = [
      { spr: this.add.image(tc(27), tc(17) + 10, 'mirek').setDepth(6).setAngle(90), name: 'Mirek', bubble: 'Fero, focení je za hodinu!' },
      { spr: this.add.image(tc(28), tc(17) + 10, 'jirka').setDepth(6).setAngle(90), name: 'Jirka', bubble: 'Moje appka by je našla rychlejc.' },
      { spr: this.add.image(tc(27), tc(29), 'rico').setDepth(6).setAngle(180), name: 'Rico', bubble: 'Kamera jede! 3 views… 4!' },
    ];
    this.npc.forEach((n) => {
      n.label = this.add.text(n.spr.x, n.spr.y - 44, n.name, { fontFamily: FONT, fontStyle: '800', fontSize: '16px', color: '#fff' }).setOrigin(0.5).setDepth(20).setStroke('#000', 4);
      n.text = this.add.text(n.spr.x, n.spr.y - 74, n.bubble, { fontFamily: FONT, fontSize: '16px', color: C.ink, backgroundColor: '#fff8e6', padding: { x: 8, y: 5 } }).setOrigin(0.5).setDepth(21).setVisible(false);
      const z = this.add.zone(n.spr.x, n.spr.y, 40, 40); this.physics.add.existing(z, true); this.walls.add(z);
    });

    // děti
    this.kids = KIDS.map((k, i) => {
      const s = this.physics.add.image(tc(k.tx), tc(k.ty), 'kid' + i).setDepth(4);
      s.body.setCircle(14, 18, 18); s.kid = k; s.idx = i; s.setCollideWorldBounds(true);
      if (k.mode === 'run') this.physics.add.collider(s, this.walls);
      if (k.mode === 'scooter') { s.loop = 0; s.setDepth(5); }
      return s;
    });
    this.kids.forEach((s) => {
      this.physics.add.overlap(this.hrac, s, () => this.catchKid(s));
      this.physics.add.overlap(this.kara, s, () => { if (this.state.inCar) this.catchKid(s); });
    });

    // lajky
    this.lajky = this.physics.add.staticGroup();
    let n = 0;
    while (n < 40) {
      const onX = rnd() < 0.5;
      const x = onX ? tc(ROADS_X[Math.floor(rnd() * 3)] + (rnd() < 0.5 ? -2 : 2)) : 40 + rnd() * (WW - 80);
      const y = onX ? 40 + rnd() * (WH - 80) : tc(ROADS_Y[Math.floor(rnd() * 3)] + (rnd() < 0.5 ? -2 : 2));
      const l = this.lajky.create(x, y, 'lajk').setDepth(3); l.refreshBody();
      this.tweens.add({ targets: l, scale: 1.15, yoyo: true, repeat: -1, duration: 600 + rnd() * 300 });
      n++;
    }
    this.physics.add.overlap(this.hrac, this.lajky, (h, l) => this.takeLajk(l));
    this.physics.add.overlap(this.kara, this.lajky, (h, l) => { if (this.state.inCar) this.takeLajk(l); });

    // Gejzova kazeta
    this.kazeta = this.physics.add.staticImage(tc(3), tc(4), 'kazeta').setDepth(3);
    this.tweens.add({ targets: this.kazeta, angle: 8, yoyo: true, repeat: -1, duration: 500 });
    this.physics.add.overlap(this.hrac, this.kazeta, () => this.takeKazeta());

    // provoz
    this.traffic = [];
    const loops = [
      [[8, 8], [36, 8], [36, 32], [8, 32]],
      [[22, 20], [36, 20], [36, 32], [22, 32]],
      [[8, 20], [22, 20], [22, 8], [8, 8]],
      [[36, 8], [36, 20], [8, 20], [8, 8]],
      [[22, 32], [36, 32], [36, 20], [22, 20]],
    ];
    loops.forEach((lp, i) => {
      const a = this.physics.add.image(tc(lp[0][0]), tc(lp[0][1]), 'auto' + i).setDepth(5).setImmovable(true);
      a.body.setCircle(22, 34, 6); a.path = lp; a.next = 1; a.v = 150 + i * 12;
      this.physics.add.collider(this.hrac, a); this.physics.add.collider(this.kara, a, () => { this.kara.speed *= 0.3; });
      this.traffic.push(a);
    });

    // šipka nápovědy
    this.sipka = this.add.image(0, 0, 'sipka').setDepth(30).setVisible(false);

    // kamery
    const cam = this.cameras.main;
    cam.setBounds(0, 0, WW, WH); cam.startFollow(this.hrac, true, 0.12, 0.12); cam.setBackgroundColor(0x2f5b33);
    this.mm = this.cameras.add(1280 - 214, 14, 200, 160).setZoom(200 / WW).setBounds(0, 0, WW, WH).setBackgroundColor(0x183a1d);
    this.mm.centerOn(WW / 2, WH / 2);
    this.mmDot = this.add.circle(0, 0, 70, 0xffe14d).setDepth(40).setStrokeStyle(16, 0x000000);
    this.mmCar = this.add.circle(0, 0, 50, 0xd0302f).setDepth(39);
    cam.ignore([this.mmDot, this.mmCar]);
    this.mm.ignore([...this.kids, ...this.lajky.getChildren(), this.sipka, this.kazeta, ...this.npc.map((n) => n.text), ...this.npc.map((n) => n.label), ...this.mini]);

    // ovládání
    this.keys = this.input.keyboard.addKeys('W,A,S,D,UP,DOWN,LEFT,RIGHT,E,R,H');
    this.keys.E.on('down', () => this.toggleCar());
    this.keys.R.on('down', () => this.nextTrack());
    this.keys.H.on('down', () => this.askHint());

    // hudba
    this.music = null; this.playTrack(0, 0.22);

    this.time.delayedCall(300, () => this.ui.dialog([
      ['mirek', 'Mirek', 'Fero, za hodinu je focení na festival Zlatý mikrofon. Celá rodina. Kde máš děti?'],
      ['fero', 'Báro Fero', 'Doma, brácho. … Asi.'],
      ['jirka', 'Jirka', 'Napsal jsem ti appku na hledání dětí.'],
      ['fero', 'Báro Fero', 'A kde ju mám?'],
      ['jirka', 'Jirka', 'V telefonu.'],
      ['fero', 'Báro Fero', 'A kde mám telefon?'],
      ['mirek', 'Mirek', 'Dykh! Najdi všech devět. Vezmi káru, ať to stihneš. Je zaparkovaná před domem.'],
    ], () => { this.state.busy = false; this.state.start = this.time.now; this.ui.toast('Najdi všech 9 dětí. Kára stojí u domu (E nebo tlačítko Auto).'); }));
    this.syncUI();
  }

  // ---- svět ----
  drawWorld() {
    const g = this.add.graphics().setDepth(0);
    g.fillStyle(0x35663a); g.fillRect(0, 0, WW, WH);
    for (let i = 0; i < 500; i++) { g.fillStyle(0x2c5a31, 0.6); g.fillCircle(rnd() * WW, rnd() * WH, 3 + rnd() * 6); }
    // chodníky a silnice
    const road = (x, y, w, h) => { g.fillStyle(0xb9b2a6); g.fillRect(x - 24, y - 24, w + 48, h + 48); };
    ROADS_X.forEach((rx) => road((rx - 1) * T, 0, 3 * T, WH));
    ROADS_Y.forEach((ry) => road(0, (ry - 1) * T, WW, 3 * T));
    g.fillStyle(0x3a3a40);
    ROADS_X.forEach((rx) => g.fillRect((rx - 1) * T, 0, 3 * T, WH));
    ROADS_Y.forEach((ry) => g.fillRect(0, (ry - 1) * T, WW, 3 * T));
    g.fillStyle(0xf2d64b);
    ROADS_X.forEach((rx) => { for (let y = 0; y < WH; y += 64) g.fillRect(rx * T + 29, y, 6, 34); });
    ROADS_Y.forEach((ry) => { for (let x = 0; x < WW; x += 64) g.fillRect(x, ry * T + 29, 34, 6); });
    g.fillStyle(0x3a3a40);
    ROADS_X.forEach((rx) => ROADS_Y.forEach((ry) => g.fillRect((rx - 1) * T, (ry - 1) * T, 3 * T, 3 * T)));
    g.fillStyle(0xffffff, 0.8);
    ROADS_X.forEach((rx) => ROADS_Y.forEach((ry) => { for (let k = 0; k < 6; k++) { g.fillRect((rx - 1) * T + 6 + k * 32, (ry - 1) * T - 22, 18, 18); g.fillRect((rx - 1) * T + 6 + k * 32, (ry + 2) * T + 4, 18, 18); } }));

    const label = (x, y, t, size, col) => {
      const tx = this.add.text(x, y, t, { fontFamily: FONT, fontStyle: '800', fontSize: (size || 22) + 'px', color: col || '#fff' }).setOrigin(0.5).setDepth(9).setStroke('#000', 5);
      return tx;
    };
    const house = (tx, ty, tw, th, roof, name, wall = true) => {
      const x = tx * T, y = ty * T, w = tw * T, h = th * T;
      g.fillStyle(0x000000, 0.28); g.fillRect(x + 10, y + 12, w, h);
      g.fillStyle(roof); g.fillRect(x, y, w, h);
      g.fillStyle(Phaser.Display.Color.ValueToColor(roof).darken(18).color); g.fillRect(x, y + h / 2, w, h / 2);
      g.lineStyle(4, 0x000000, 0.35); g.strokeRect(x, y, w, h);
      g.lineStyle(3, 0xffffff, 0.18); g.lineBetween(x + 6, y + h / 2, x + w - 6, y + h / 2);
      if (wall) { const z = this.add.zone(x + w / 2, y + h / 2, w, h); this.physics.add.existing(z, true); this.walls.add(z); }
      if (name) label(x + w / 2, y + h / 2, name, 22);
    };
    const tree = (tx, ty, sc = 1) => {
      const t = this.add.image(tx, ty, 'strom').setDepth(8).setScale(sc).setAlpha(0.97);
      const z = this.add.zone(tx, ty, 22, 22); this.physics.add.existing(z, true); this.walls.add(z);
      return t;
    };
    const bush = (x, y) => this.add.image(x, y, 'ker').setDepth(7).setScale(1.4);

    // Ferův dům se zahradou [10-21]x[10-19]
    g.fillStyle(0x4f8a3e); g.fillRect(10 * T, 10 * T, 11 * T, 9 * T);
    g.fillStyle(0x7b5a3a); for (let x = 10 * T; x < 21 * T; x += 22) g.fillRect(x, 10 * T, 10, 8);
    house(11, 13, 5, 4, 0xa0442c, 'FERŮV DŮM');
    g.fillStyle(0x8a6a44); g.fillRect(12 * T, 11 * T, 2 * T, T); label(13 * T, 11 * T + 32, 'kurník', 16);
    g.fillStyle(0x6b4a2a); g.fillRect(17 * T, 11 * T, 3 * T, 2 * T); label(18.5 * T, 12 * T, 'záhony', 16, '#f7e9d4');
    g.fillStyle(0x5a3a22); g.fillRect(17.5 * T, 15.5 * T, 1.5 * T, 10); g.fillRect(17.5 * T, 16.3 * T, 1.5 * T, 10);
    bush(13 * T, 12 * T + 40); bush(18 * T + 10, 16 * T + 20); tree(20 * T, 17.6 * T, 0.9);

    // Studio [24-35]x[10-19]
    house(25, 11, 9, 6, 0x3b2a4a, null);
    label(29.5 * T, 13.5 * T, 'STUDIO GYPSI VIBE', 30, '#f4c54a');
    g.fillStyle(C.gold); g.fillRect(28.5 * T, 17 * T - 8, 2 * T, 10);
    tree(26 * T, 18.3 * T, 0.7); tree(34 * T, 18.3 * T, 0.7);

    // Trh [10-21]x[22-31]
    g.fillStyle(0xc9b48f); g.fillRect(10 * T, 22 * T, 11 * T, 9 * T);
    const awn = [0xd0302f, 0x2e86de, 0xf39c12, 0x27ae60, 0x9b59b6, 0xe74c3c];
    for (let r = 0; r < 3; r++) for (let c = 0; c < 3; c++) {
      const x = (11 + c * 3.4) * T, y = (23 + r * 2.7) * T;
      g.fillStyle(0x000000, 0.25); g.fillRect(x + 6, y + 8, 2 * T, 1.3 * T);
      g.fillStyle(awn[(r * 3 + c) % 6]); g.fillRect(x, y, 2 * T, 1.3 * T);
      g.fillStyle(0xffffff, 0.85); for (let k = 0; k < 4; k++) g.fillRect(x + k * 32, y, 16, 1.3 * T);
      const z = this.add.zone(x + T, y + 0.65 * T, 2 * T, 1.3 * T); this.physics.add.existing(z, true); this.walls.add(z);
    }
    label(15.5 * T, 22 * T + 30, 'TRH', 26);

    // Hřiště a park [24-35]x[22-31]
    g.fillStyle(0x58a14a); g.fillRect(24 * T, 22 * T, 11 * T, 9 * T);
    g.fillStyle(0xe8c77d); g.fillRoundedRect(25 * T, 23 * T, 9 * T, 7 * T, 40);
    g.lineStyle(6, 0xffffff, 0.8); g.strokeRect(26 * T, 24 * T, 7 * T, 5 * T); g.lineBetween(29.5 * T, 24 * T, 29.5 * T, 29 * T); g.strokeCircle(29.5 * T, 26.5 * T, 50);
    label(29.5 * T, 23 * T + 26, 'HŘIŠTĚ', 22);
    tree(24.6 * T, 30.4 * T, 0.8); tree(34.4 * T, 30.4 * T, 0.8); tree(34.4 * T, 22.6 * T, 0.8);

    // Klub [38-50]x[10-19]
    house(39, 11, 7, 5, 0x1d1d2b, 'KLUB NOC');
    g.fillStyle(0x555555); for (let i = 0; i < 4; i++) g.fillRect((46.5 + (i % 2)) * T, (11 + Math.floor(i / 2) * 1.1) * T, 44, 44);
    label(47 * T + 10, 13.6 * T, 'popelnice', 14, '#ddd');
    house(39, 17, 4, 2, 0x6d5d4b, null); house(44, 17, 5, 2, 0x8a3a3a, null);

    // Nádraží [38-50]x[22-31]
    g.fillStyle(0x8f8a80); g.fillRect(38 * T, 22 * T, 12 * T, 9 * T);
    house(39, 23, 5, 3, 0x5b4636, 'NÁDRAŽÍ');
    g.fillStyle(0xc2bcae); g.fillRect(38 * T, 27 * T, 12 * T, T);
    g.fillStyle(0x4a3a2a); for (let x = 38 * T; x < 50 * T; x += 26) g.fillRect(x, 28.2 * T, 12, 1.6 * T);
    g.fillStyle(0x9a9a9a); g.fillRect(38 * T, 28.4 * T, 12 * T, 6); g.fillRect(38 * T, 29.4 * T, 12 * T, 6);
    { const z = this.add.zone(44 * T, 29 * T, 12 * T, 1.8 * T); this.physics.add.existing(z, true); this.walls.add(z); }

    // ostatní bloky: domy a les
    const roofs = [0xa0442c, 0x8a3a3a, 0x6d5d4b, 0x7a6a8a, 0xb0603a, 0x5a6a7a];
    const free = [[1, 0], [2, 0], [3, 0], [0, 1], [0, 2], [3, 3], [1, 3], [2, 3], [0, 3]];
    free.forEach(([bi, bj]) => {
      const [x0, x1] = BX[bi], [y0, y1] = BY[bj];
      if (bi === 0 && bj === 0) return;
      for (let x = x0 + 1; x < x1 - 2; x += 4) for (let y = y0 + 1; y < y1 - 1; y += 4) {
        if (rnd() < 0.8) house(x, y, 3, Math.min(3, y1 - y - 1), roofs[Math.floor(rnd() * roofs.length)], null);
        else tree((x + 1.5) * T, (y + 1.5) * T, 0.8);
      }
    });
    // les v rohu s Gejzovou kazetou
    for (let i = 0; i < 14; i++) { const x = (0.6 + rnd() * 6) * T, y = (0.6 + rnd() * 6) * T; if (Math.hypot(x - tc(3), y - tc(4)) > 110) tree(x, y, 0.8 + rnd() * 0.4); }
    g.fillStyle(0x6b4a2a); g.fillRect(tc(3) - 40, tc(4) + 34, 80, 14);
    label(tc(3), tc(4) - 50, 'stará lavička', 14, '#f7e9d4');
  }

  // ---- logika ----
  playTrack(i, vol) {
    if (this.music) this.music.stop();
    this.state.track = i;
    this.music = this.sound.add(TRACKS[i].key, { loop: true, volume: vol });
    this.music.play();
    this.syncUI();
  }
  nextTrack() {
    if (!this.state.inCar) { this.ui.toast('Rádio hraje v autě. Nasedni do káry.'); return; }
    this.playTrack((this.state.track + 1) % TRACKS.length, 0.6);
    this.ui.toast('Rádio Gypsi Vibe: ' + TRACKS[this.state.track].name);
  }
  toggleCar() {
    if (this.state.busy || this.state.done) return;
    const s = this.state;
    if (!s.inCar) {
      if (Phaser.Math.Distance.Between(this.hrac.x, this.hrac.y, this.kara.x, this.kara.y) > 110) { this.ui.toast('Kára je moc daleko.'); return; }
      s.inCar = true; this.hrac.setVisible(false); this.hrac.body.enable = false;
      this.cameras.main.startFollow(this.kara, true, 0.1, 0.1); this.cameras.main.zoomTo(0.78, 400);
      if (this.music) this.music.setVolume(0.6);
      this.ui.toast('Rádio Gypsi Vibe: ' + TRACKS[s.track].name + '  (R = další)');
    } else {
      if (Math.abs(this.kara.speed) > 60) { this.ui.toast('Nejdřív zastav.'); return; }
      s.inCar = false; this.kara.speed = 0; this.kara.setVelocity(0, 0);
      const a = this.kara.heading + Math.PI / 2;
      this.hrac.setPosition(this.kara.x + Math.cos(a) * 52, this.kara.y + Math.sin(a) * 52);
      this.hrac.setVisible(true); this.hrac.body.enable = true;
      this.cameras.main.startFollow(this.hrac, true, 0.12, 0.12); this.cameras.main.zoomTo(1, 400);
      if (this.music) this.music.setVolume(0.22);
    }
    this.syncUI();
  }
  askHint() {
    if (this.state.busy || this.state.done) return;
    this.state.busy = true;
    this.ui.fakeAd(() => { this.state.busy = false; this.state.hintUntil = this.time.now + 9000; this.ui.toast('Ricova nápověda: šipka ukazuje na nejbližší dítě.'); });
  }
  takeLajk(l) { l.destroy(); this.state.lajky++; this.syncUI(); }
  takeKazeta() {
    if (this.state.kazeta) return;
    this.state.kazeta = true; this.kazeta.destroy(); this.state.busy = true; this.halt();
    this.ui.dialog([
      ['gejza', 'Děda Gejza', 'Fero! To je moje kazeta z roku 1974. Kde se tady vzala?'],
      ['fero', 'Báro Fero', 'Ležela na lavičce. Je na ní něco?'],
      ['gejza', 'Děda Gejza', 'Kus písně, kterou jsem nikdy nedohrál. Zbytek je rozházený po světě… Ale o tom jindy.'],
    ], () => { this.state.busy = false; this.ui.toast('Zlatá kazeta: 1 z 8. Příběh pokračuje v dalších kapitolách.'); });
    this.syncUI();
  }
  catchKid(s) {
    if (!s.active || this.state.busy) return;
    s.disableBody(true, true);
    this.state.kids++;
    this.halt();
    this.syncUI();
    this.ui.kidPop(s.kid.name, s.idx, s.kid.line);
    if (this.state.kids >= 9) this.time.delayedCall(2600, () => this.finale());
  }
  halt() { this.hrac.setVelocity(0, 0); this.kara.speed = 0; this.kara.setVelocity(0, 0); }
  finale() {
    this.state.busy = true; this.halt();
    const t = Math.round((this.time.now - this.state.start) / 1000);
    const k10 = this.add.image(this.state.inCar ? this.kara.x + 60 : this.hrac.x + 60, this.state.inCar ? this.kara.y : this.hrac.y, 'kid9').setDepth(7);
    this.ui.dialog([
      ['fero', 'Báro Fero', 'Devět! Všechny doma, brácho. Můžeme fotit.'],
      ['mirek', 'Mirek', 'Fero… a kdo je tohle?'],
      ['fero', 'Báro Fero', 'Jeden, dva… devět… deset? Toho neznám.'],
      ['mirek', 'Mirek', 'Fero!'],
      ['fero', 'Báro Fero', 'Říkal jsem, žádný nový dítě. Ale neslibuju nic.'],
      ['rico', 'Rico', 'Tohle jsem natočil. Milion views. Minimálně.'],
    ], () => { this.state.done = true; this.ui.results({ time: t, lajky: this.state.lajky, kazeta: this.state.kazeta }); });
  }
  syncUI() {
    this.registry.set('hud', { kids: this.state.kids, lajky: this.state.lajky, inCar: this.state.inCar, track: TRACKS[this.state.track].name, kazeta: this.state.kazeta });
  }

  update(time, dlt) {
    const dt = Math.min(dlt, 50) / 1000, s = this.state, k = this.keys;
    // ovládání
    let ix = (k.LEFT.isDown || k.A.isDown ? -1 : 0) + (k.RIGHT.isDown || k.D.isDown ? 1 : 0);
    let iy = (k.UP.isDown || k.W.isDown ? -1 : 0) + (k.DOWN.isDown || k.S.isDown ? 1 : 0);
    const pad = PAD.mag > 0.15;
    if (s.busy || s.done) { ix = 0; iy = 0; }
    if (!s.inCar) {
      let vx = ix, vy = iy;
      if (pad && !s.busy && !s.done) { vx = PAD.x * PAD.mag; vy = PAD.y * PAD.mag; }
      const m = Math.hypot(vx, vy);
      if (m > 0.05) { const sp = 200 * Math.min(1, m); this.hrac.setVelocity(vx / m * sp, vy / m * sp); this.hrac.rotation = Math.atan2(vy, vx); }
      else this.hrac.setVelocity(0, 0);
      this.kara.setVelocity(0, 0);
    } else {
      const c = this.kara, MAX = 440;
      if (pad && !s.busy && !s.done) {
        const target = Math.atan2(PAD.y, PAD.x);
        const diff = Phaser.Math.Angle.Wrap(target - c.heading);
        c.heading += Phaser.Math.Clamp(diff, -3.2 * dt, 3.2 * dt);
        const want = MAX * PAD.mag * (Math.abs(diff) > 2.2 ? 0.3 : 1);
        c.speed += (want - c.speed) * Math.min(1, 2.2 * dt);
      } else {
        if (iy < 0) c.speed = Math.min(MAX, c.speed + 520 * dt);
        else if (iy > 0) c.speed = Math.max(-160, c.speed - 760 * dt);
        else c.speed *= 1 - 1.6 * dt;
        c.heading += ix * 2.7 * dt * Phaser.Math.Clamp(c.speed / 220, -1, 1);
      }
      if (s.busy || s.done) c.speed *= 0.8;
      c.rotation = c.heading;
      c.setVelocity(Math.cos(c.heading) * c.speed, Math.sin(c.heading) * c.speed);
      this.hrac.setPosition(c.x, c.y);
    }
    // minimapa
    const me = s.inCar ? this.kara : this.hrac;
    this.mmDot.setPosition(me.x, me.y); this.mmCar.setPosition(this.kara.x, this.kara.y).setVisible(!s.inCar);

    // NPC bubliny
    this.npc.forEach((n) => n.text.setVisible(Phaser.Math.Distance.Between(me.x, me.y, n.spr.x, n.spr.y) < 200));

    // děti
    this.kids.forEach((kd) => {
      if (!kd.active) return;
      if (kd.kid.mode === 'run') {
        const d = Phaser.Math.Distance.Between(me.x, me.y, kd.x, kd.y);
        const [ax, ay, bx, by] = kd.kid.area;
        if (d < 230) {
          let a = Math.atan2(kd.y - me.y, kd.x - me.x) + Math.sin(time / 300) * 0.6;
          const nx = kd.x + Math.cos(a) * 30, ny = kd.y + Math.sin(a) * 30;
          if (nx < ax * T || nx > bx * T || ny < ay * T || ny > by * T) a += Math.PI / 2;
          kd.setVelocity(Math.cos(a) * 165, Math.sin(a) * 165); kd.rotation = a;
        } else kd.setVelocity(0, 0);
        kd.x = Phaser.Math.Clamp(kd.x, ax * T, bx * T); kd.y = Phaser.Math.Clamp(kd.y, ay * T, by * T);
      } else if (kd.kid.mode === 'scooter') {
        const P = [[22, 21], [35, 21], [35, 31], [22, 31]];
        const tgt = P[(kd.loop + 1) % 4], tx = tc(tgt[0]), ty = tc(tgt[1]);
        const a = Math.atan2(ty - kd.y, tx - kd.x);
        kd.setVelocity(Math.cos(a) * 250, Math.sin(a) * 250); kd.rotation = a;
        if (Phaser.Math.Distance.Between(kd.x, kd.y, tx, ty) < 12) kd.loop = (kd.loop + 1) % 4;
      }
    });

    // provoz
    this.traffic.forEach((a) => {
      const p = a.path[a.next], tx = tc(p[0]), ty = tc(p[1]);
      const ang = Math.atan2(ty - a.y, tx - a.x);
      const ahead = Phaser.Math.Distance.Between(a.x + Math.cos(ang) * 80, a.y + Math.sin(ang) * 80, me.x, me.y) < 70;
      const v = ahead ? 0 : a.v;
      a.setVelocity(Math.cos(ang) * v, Math.sin(ang) * v); a.rotation = ang;
      if (Phaser.Math.Distance.Between(a.x, a.y, tx, ty) < 10) { a.setPosition(tx, ty); a.next = (a.next + 1) % a.path.length; }
    });

    // šipka nápovědy
    if (time < s.hintUntil) {
      let best = null, bd = 1e9;
      this.kids.forEach((kd) => { if (kd.active) { const d = Phaser.Math.Distance.Between(me.x, me.y, kd.x, kd.y); if (d < bd) { bd = d; best = kd; } } });
      if (best) { const a = Math.atan2(best.y - me.y, best.x - me.x); this.sipka.setVisible(true).setPosition(me.x + Math.cos(a) * 90, me.y + Math.sin(a) * 90).setRotation(a); }
      else this.sipka.setVisible(false);
    } else this.sipka.setVisible(false);
    this.registry.set('time', Math.round((time - s.start) / 1000));
  }
}

// ---------- Rozhraní (HUD, joystick, dialogy) ----------
class UI extends Phaser.Scene {
  constructor() { super('UI'); }
  create() {
    this.city = this.scene.get('City');
    const st = { fontFamily: FONT, fontStyle: '800', fontSize: '24px', color: '#fff' };
    this.add.rectangle(14, 14, 330, 112, 0x140d16, 0.78).setOrigin(0).setStrokeStyle(2, C.gold);
    this.tKids = this.add.text(30, 24, '', st);
    this.tLajk = this.add.text(30, 58, '', { ...st, fontSize: '20px', color: '#ffb3c8' });
    this.tTime = this.add.text(30, 88, '', { ...st, fontSize: '18px', fontStyle: '500', color: '#f7e9d4' });
    this.tRadio = this.add.text(640, 694, '', { fontFamily: FONT, fontSize: '18px', color: '#f4c54a', backgroundColor: '#140d16cc', padding: { x: 10, y: 6 } }).setOrigin(0.5, 1);
    this.add.rectangle(1280 - 214, 14, 200, 160).setOrigin(0).setStrokeStyle(3, C.gold);

    // tlačítka
    const btn = (x, y, label, fn) => {
      const r = this.add.circle(x, y, 50, 0x140d16, 0.82).setStrokeStyle(3, C.gold).setInteractive();
      const t = this.add.text(x, y, label, { fontFamily: FONT, fontStyle: '800', fontSize: '18px', color: '#fff', align: 'center' }).setOrigin(0.5);
      r.on('pointerdown', (p, lx, ly, ev) => { ev.stopPropagation(); r.setFillStyle(0x7a1530, 0.95); fn(); });
      r.on('pointerup', () => r.setFillStyle(0x140d16, 0.82)); r.on('pointerout', () => r.setFillStyle(0x140d16, 0.82));
      r.isBtn = true; return { r, t };
    };
    this.bCar = btn(1190, 610, 'Auto', () => this.city.toggleCar());
    btn(1080, 650, 'Rádio', () => this.city.nextTrack());
    btn(1190, 490, 'Nápo-\nvěda', () => this.city.askHint());

    // joystick
    this.jBase = this.add.circle(0, 0, 70, 0xffffff, 0.12).setStrokeStyle(3, 0xffffff, 0.4).setVisible(false);
    this.jKnob = this.add.circle(0, 0, 32, C.gold, 0.7).setVisible(false);
    this.input.on('pointerdown', (p, over) => {
      if (over.length || p.x > 900 || this.dlg) return;
      this.jp = p.id; this.jBase.setPosition(p.x, p.y).setVisible(true); this.jKnob.setPosition(p.x, p.y).setVisible(true);
    });
    this.input.on('pointermove', (p) => {
      if (p.id !== this.jp) return;
      const dx = p.x - this.jBase.x, dy = p.y - this.jBase.y, d = Math.hypot(dx, dy), m = Math.min(1, d / 70);
      PAD.x = d ? dx / d : 0; PAD.y = d ? dy / d : 0; PAD.mag = m;
      this.jKnob.setPosition(this.jBase.x + PAD.x * m * 70, this.jBase.y + PAD.y * m * 70);
    });
    const up = (p) => { if (p.id !== this.jp) return; this.jp = null; PAD.mag = 0; this.jBase.setVisible(false); this.jKnob.setVisible(false); };
    this.input.on('pointerup', up); this.input.on('pointerupoutside', up);
    this.input.addPointer(2);

    // dialog
    this.dlgBox = this.add.container(0, 0).setDepth(50).setVisible(false);
    const panel = this.add.rectangle(640, 600, 1180, 190, 0x140d16, 0.94).setStrokeStyle(3, C.gold);
    this.dPort = this.add.image(170, 600, 'p_fero').setOrigin(0.5, 1);
    this.dName = this.add.text(330, 522, '', { fontFamily: FONT, fontStyle: '800', fontSize: '26px', color: '#f4c54a' });
    this.dText = this.add.text(330, 562, '', { fontFamily: FONT, fontSize: '25px', color: '#fff', wordWrap: { width: 870 }, lineSpacing: 6 });
    this.dHint = this.add.text(1210, 676, 'klikni / mezerník ▸', { fontFamily: FONT, fontSize: '16px', color: '#e9b8c4' }).setOrigin(1, 1);
    this.dlgBox.add([panel, this.dPort, this.dName, this.dText, this.dHint]);
    const adv = () => { if (this.dlg && this.time.now - this.dlgAt > 250) this.nextLine(); };
    this.input.on('pointerdown', adv);
    this.input.keyboard.on('keydown-SPACE', adv); this.input.keyboard.on('keydown-ENTER', adv);

    this.toastT = this.add.text(640, 150, '', { fontFamily: FONT, fontStyle: '800', fontSize: '22px', color: '#fff', backgroundColor: '#7a1530ee', padding: { x: 16, y: 10 }, align: 'center', wordWrap: { width: 760 } }).setOrigin(0.5).setDepth(60).setVisible(false);

    this.registry.events.on('changedata', this.refresh, this);
    this.events.once('shutdown', () => this.registry.events.off('changedata', this.refresh, this));
    this.refresh();
  }
  refresh() {
    const h = this.registry.get('hud'); if (!h) return;
    this.tKids.setText('Děti: ' + h.kids + ' / 9');
    this.tLajk.setText('Lajky: ' + h.lajky + (h.kazeta ? '   Kazeta: 1/8' : ''));
    const t = this.registry.get('time') || 0;
    this.tTime.setText('Čas: ' + Math.floor(t / 60) + ':' + String(t % 60).padStart(2, '0'));
    this.tRadio.setText(h.inCar ? 'Rádio Gypsi Vibe: ' + h.track : '').setVisible(h.inCar);
    this.bCar.t.setText(h.inCar ? 'Vystoupit' : 'Auto');
  }
  toast(msg) {
    this.toastT.setText(msg).setVisible(true).setAlpha(1);
    if (this.tw) this.tw.stop();
    this.tw = this.tweens.add({ targets: this.toastT, alpha: 0, delay: 2800, duration: 500, onComplete: () => this.toastT.setVisible(false) });
  }
  dialog(lines, done) { this.dlg = { lines, i: -1, done }; this.dlgBox.setVisible(true); this.nextLine(); }
  nextLine() {
    const d = this.dlg; d.i++;
    if (d.i >= d.lines.length) { this.dlg = null; this.dlgBox.setVisible(false); d.done && d.done(); return; }
    const [p, name, text] = d.lines[d.i];
    this.dPort.setTexture('p_' + p); const sc = 300 / this.dPort.height; this.dPort.setScale(sc).setPosition(170, 690);
    this.dName.setText(name); this.dText.setText(text); this.dlgAt = this.time.now;
  }
  kidPop(name, idx, line) {
    const c = this.add.container(640, 300).setDepth(55);
    const bg = this.add.rectangle(0, 0, 820, 150, 0xfff8e6).setStrokeStyle(4, C.gold);
    const im = this.add.image(-340, 0, 'kid' + idx).setScale(1.8);
    const n = this.add.text(-270, -52, name + ' je doma!', { fontFamily: FONT, fontStyle: '800', fontSize: '26px', color: '#7a1530' });
    const t = this.add.text(-270, -12, '„' + line + '“', { fontFamily: FONT, fontSize: '21px', color: C.ink, wordWrap: { width: 650 } });
    c.add([bg, im, n, t]); c.setScale(0.6).setAlpha(0);
    this.tweens.add({ targets: c, scale: 1, alpha: 1, duration: 220, ease: 'Back.Out' });
    this.tweens.add({ targets: c, alpha: 0, delay: 2600, duration: 400, onComplete: () => c.destroy() });
  }
  fakeAd(done) {
    const c = this.add.container(0, 0).setDepth(70);
    const bg = this.add.rectangle(640, 360, 1280, 720, 0x000000, 0.92).setInteractive();
    const t1 = this.add.text(640, 290, 'Tady bude krátká reklama', { fontFamily: FONT, fontStyle: '800', fontSize: '40px', color: '#f4c54a' }).setOrigin(0.5);
    const t2 = this.add.text(640, 350, 'V hotové hře si ji hráč pustí sám a dostane za ni nápovědu.\nTím hra vydělává.', { fontFamily: FONT, fontSize: '22px', color: '#fff', align: 'center' }).setOrigin(0.5);
    const t3 = this.add.text(640, 440, '3', { fontFamily: FONT, fontStyle: '800', fontSize: '56px', color: '#fff' }).setOrigin(0.5);
    c.add([bg, t1, t2, t3]);
    let n = 3;
    this.time.addEvent({ delay: 1000, repeat: 2, callback: () => { n--; t3.setText(String(n)); if (n <= 0) { c.destroy(); done(); } } });
  }
  results(r) {
    const stars = r.time < 300 ? 3 : r.time < 540 ? 2 : 1;
    const c = this.add.container(0, 0).setDepth(80);
    const bg = this.add.rectangle(640, 360, 1280, 720, 0x140d16, 0.9).setInteractive();
    const p = this.add.rectangle(640, 360, 760, 520, 0x2a1630).setStrokeStyle(4, C.gold);
    const f = this.add.image(1130, 690, 'p_fero').setScale(0.8).setOrigin(0.5, 1);
    const tx = (y, s, size, col, w) => this.add.text(640, y, s, { fontFamily: FONT, fontStyle: w || '800', fontSize: size + 'px', color: col || '#fff', align: 'center' }).setOrigin(0.5);
    const items = [
      tx(150, 'Mise splněna!', 44, '#f4c54a'),
      tx(205, 'Báro Fero a devět dětí (a jedno navíc)', 24),
      tx(275, '★'.repeat(stars) + '☆'.repeat(3 - stars), 64, '#f4c54a'),
      tx(350, 'Čas ' + Math.floor(r.time / 60) + ':' + String(r.time % 60).padStart(2, '0') + '   ·   Lajky ' + r.lajky + ' / 40', 24, '#fff', '500'),
      tx(390, r.kazeta ? 'Gejzova zlatá kazeta: nalezena (1 z 8)' : 'Gejzova zlatá kazeta: nenalezena. Zkus les vlevo nahoře.', 20, '#e9b8c4', '500'),
      tx(440, 'Ak sa vám hra páčila, napíšte nám do komentárov…\na keď nenapíšete, však ja vás nebudem súdiť, lebo ja sám neviem čítať.', 18, '#f7e9d4', '500'),
    ];
    const b = this.add.rectangle(640, 545, 300, 70, C.gold).setInteractive({ useHandCursor: true });
    const bt = tx(545, 'Hrát znovu', 30, C.ink);
    c.add([bg, p, f, ...items, b, bt]);
    b.on('pointerdown', () => { this.city.sound.stopAll(); PAD.mag = 0; this.city.scene.restart(); this.scene.restart(); });
  }
}

const start = () => window.baroDrom = new Phaser.Game({
  type: Phaser.AUTO, parent: 'hra', backgroundColor: '#140d16',
  scale: { mode: Phaser.Scale.FIT, autoCenter: Phaser.Scale.CENTER_BOTH, width: 1280, height: 720 },
  physics: { default: 'arcade', arcade: { debug: false } },
  input: { activePointers: 3 },
  scene: [Menu, City, UI],
});
(document.fonts && document.fonts.load ? Promise.all([document.fonts.load('800 20px Rubik'), document.fonts.load('500 20px Rubik')]).catch(() => {}) : Promise.resolve()).then(start);
}

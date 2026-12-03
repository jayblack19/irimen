// Baro Drom – běžecká 3D hra ze světa „Šéfové z Gypsi Vibe“ (hratelná ukázka v2)
// three.js r149. Jeden kód pro prohlížeč na PC i mobilu a později Android (Capacitor).
{
const $ = (id) => document.getElementById(id);
const LANES = [-2.5, 0, 2.5];
const SPAWN_Z = -118, KILL_Z = 14;
const TOUCH = matchMedia('(pointer: coarse)').matches || 'ontouchstart' in window;
const store = {
  get(k, d) { try { const v = localStorage.getItem('baroDrom.' + k); return v === null ? d : JSON.parse(v); } catch (e) { return d; } },
  set(k, v) { try { localStorage.setItem('baroDrom.' + k, JSON.stringify(v)); } catch (e) {} },
};
const desky = (n) => n + ' ' + (n === 1 ? 'zlatá deska' : n >= 2 && n <= 4 ? 'zlaté desky' : 'zlatých desek');
const buzz = (ms) => { try { if (TOUCH && navigator.vibrate) navigator.vibrate(ms); } catch (e) {} };
const rnd = (a, b) => a + Math.random() * (b - a);
const pick = (arr) => arr[Math.floor(Math.random() * arr.length)];

const TRACKS = [
  { src: 'assets/lokes.mp3', name: 'BARO FERO – Lokes, lokes' },
  { src: 'assets/chandzali.mp3', name: 'Gypsi Vibe – Chandžaľi' },
  { src: 'assets/kamiben.mp3', name: 'Gypsi Vibe – Kamiben' },
  { src: 'assets/karacona.mp3', name: 'BARO FERO – Bachtale Karačoňa' },
];
const KIDS = [
  ['Ferko', 0x2e86de, 'Tati, já se neschovával. Já jen kontroloval slepice.'],
  ['Bibi', 0xff6fa8, 'Dykh, tati! Ty běžíš? Já myslela, že to neumíš.'],
  ['Džoni', 0xf39c12, 'Chtěl jsem nahrát album. Mirek říkal, že nejdřív se musím naučit mluvit.'],
  ['Lili', 0x9b59b6, 'Prodala jsem tvůj starý klobouk. Dala jsem slevu, byl fakt starý.'],
  ['Roman', 0x27ae60, 'Nechytíš mě, jsi moc velkej! … Dobře, chytíš.'],
  ['Esmeralda', 0xe74c3c, 'Rico mě natáčel, prý budu virální. Mám tři views a dvě jsou od něj.'],
  ['Kevin', 0x1abc9c, 'Tati, moje koloběžka je rychlejší než ty. … Aha, není.'],
  ['Mária', 0xf1c40f, 'Chtěla jsem jet za babičkou Růžou. Vlak jel, já ne.'],
  ['Malý Fero', 0x34495e, 'Hledal jsem tě, tati. To ty ses ztratil, ne já.'],
];
const QUOTES = [
  ['Báro Fero', 'Dykh, aká rýchla ulica! Ja som ju vôbec nevidel.'],
  ['Mirek', 'Fero, ty běžíš jak čardáš. Nejdřív pomalu a pak do zdi.'],
  ['Bengory', 'Sebevědomí na stadion, rozhled na zastávku autobusu.'],
  ['Rico', 'Pád natočený. Milion views. Minimálně.'],
  ['Jirka', 'Dal bych tomu aktualizaci, ale na tohle patch není.'],
  ['Verka', 'Mirek umí na housle, Jirka na počítač. Ty umíš do plotu.'],
];

// ---------- renderer, světlo, nebe ----------
const canvas = $('gl');
const renderer = new THREE.WebGLRenderer({ canvas, antialias: true, powerPreference: 'high-performance' });
let pixelRatio = Math.min(window.devicePixelRatio || 1, 1.5);
renderer.setPixelRatio(pixelRatio);
renderer.shadowMap.enabled = true;
renderer.shadowMap.type = THREE.PCFSoftShadowMap;
renderer.outputEncoding = THREE.sRGBEncoding;
renderer.toneMapping = THREE.ACESFilmicToneMapping;
renderer.toneMappingExposure = 1.08;
const scene = new THREE.Scene();
const camera = new THREE.PerspectiveCamera(60, 1, 0.1, 170);
scene.add(new THREE.HemisphereLight(0xffe6c8, 0x5a4450, 0.85));
const sun = new THREE.DirectionalLight(0xffc996, 1.55);
sun.position.set(7, 15, 3); sun.castShadow = true; sun.shadow.mapSize.set(1024, 1024);
Object.assign(sun.shadow.camera, { left: -12, right: 12, top: 16, bottom: -24, near: 1, far: 50 });
sun.shadow.bias = -0.0008; sun.target.position.set(0, 0, -6);
scene.add(sun, sun.target);
const rim = new THREE.DirectionalLight(0xa8c8ff, 0.35); rim.position.set(-8, 6, 8); scene.add(rim);

function tex(w, h, draw, rep) {
  const c = document.createElement('canvas'); c.width = w; c.height = h; const g = c.getContext('2d'); draw(g, w, h);
  const t = new THREE.CanvasTexture(c); t.encoding = THREE.sRGBEncoding; t.anisotropy = 4;
  t.userData.redraw = () => { g.clearRect(0, 0, w, h); draw(g, w, h); t.needsUpdate = true; };
  if (rep) t.wrapS = t.wrapT = THREE.RepeatWrapping; return t;
}
const glowTex = (inner, outer) => tex(128, 128, (g) => { const r = g.createRadialGradient(64, 64, 0, 64, 64, 64); r.addColorStop(0, inner); r.addColorStop(0.35, outer); r.addColorStop(1, 'rgba(0,0,0,0)'); g.fillStyle = r; g.fillRect(0, 0, 128, 128); });
scene.background = tex(2, 512, (g) => { const gr = g.createLinearGradient(0, 0, 0, 512); gr.addColorStop(0, '#24406f'); gr.addColorStop(0.35, '#7a5a8e'); gr.addColorStop(0.62, '#e88d72'); gr.addColorStop(0.82, '#f6b77e'); gr.addColorStop(1, '#f7d3a0'); g.fillStyle = gr; g.fillRect(0, 0, 2, 512); });
scene.fog = new THREE.Fog(0xf2c49c, 52, 128);
const sunGlow = new THREE.Sprite(new THREE.SpriteMaterial({ map: glowTex('rgba(255,246,214,1)', 'rgba(255,190,120,.55)'), fog: false, depthWrite: false, blending: THREE.AdditiveBlending }));
sunGlow.scale.set(90, 90, 1); sunGlow.position.set(24, 20, -150); scene.add(sunGlow);
const cloudT = tex(256, 96, (g) => { for (let i = 0; i < 9; i++) { const x = 40 + i * 22 + rnd(-6, 6), y = 56 + rnd(-14, 8), r = rnd(22, 36); const gr = g.createRadialGradient(x, y, 0, x, y, r); gr.addColorStop(0, 'rgba(255,236,226,.95)'); gr.addColorStop(1, 'rgba(255,220,210,0)'); g.fillStyle = gr; g.beginPath(); g.arc(x, y, r, 0, Math.PI * 2); g.fill(); } });
const clouds = [];
for (let i = 0; i < 9; i++) {
  const c = new THREE.Sprite(new THREE.SpriteMaterial({ map: cloudT, fog: false, depthWrite: false, transparent: true, opacity: rnd(0.55, 0.85), color: i % 2 ? 0xffd6d0 : 0xffe8d8 }));
  c.scale.set(rnd(26, 44), rnd(8, 13), 1); c.position.set(rnd(-90, 90), rnd(24, 50), rnd(-160, -140)); c.userData.v = rnd(0.6, 1.6); scene.add(c); clouds.push(c);
}
const mat = (color, o = {}) => new THREE.MeshLambertMaterial({ color, ...o });
const std = (color, o = {}) => new THREE.MeshStandardMaterial({ color, roughness: 0.5, metalness: 0.15, ...o });
const basic = (color, o = {}) => new THREE.MeshBasicMaterial({ color, ...o });
const add = (parent, geo, m, x, y, z, shadow = true) => { const p = new THREE.Mesh(geo, m); p.position.set(x, y, z); p.castShadow = shadow; p.receiveShadow = true; parent.add(p); return p; };
const unitBox = new THREE.BoxGeometry(1, 1, 1);

// ---------- ulice ----------
const ROAD_LEN = 220, ROAD_REP = 8;
const roadT = tex(256, 512, (g) => {
  g.fillStyle = '#3a3940'; g.fillRect(0, 0, 256, 512);
  for (let i = 0; i < 2600; i++) { const v = Math.random(); g.fillStyle = v < 0.5 ? `rgba(255,255,255,${v * 0.09})` : `rgba(0,0,0,${(v - 0.5) * 0.18})`; g.fillRect(Math.random() * 256, Math.random() * 512, 2, 2); }
  g.fillStyle = 'rgba(0,0,0,.18)'; g.fillRect(30, 300, 60, 40); g.fillRect(170, 90, 44, 70);
  g.fillStyle = 'rgba(0,0,0,.22)'; [85, 171].forEach((x) => g.fillRect(x - 10, 0, 20, 512));
  g.fillStyle = '#f1ece0'; [85, 171].forEach((x) => { g.fillRect(x - 3, 20, 6, 200); g.fillRect(x - 3, 276, 6, 200); });
  g.fillStyle = '#f4c54a'; g.fillRect(4, 0, 5, 512); g.fillRect(247, 0, 5, 512);
}, true);
roadT.repeat.set(1, ROAD_REP);
const walkT = tex(128, 128, (g) => {
  g.fillStyle = '#cdbfae'; g.fillRect(0, 0, 128, 128);
  for (let y = 0; y < 4; y++) for (let x = 0; x < 4; x++) { const s = 200 + Math.floor(Math.random() * 20); g.fillStyle = `rgb(${s},${s - 12},${s - 26})`; g.fillRect(x * 32 + 1, y * 32 + 1, 30, 30); }
  g.fillStyle = 'rgba(0,0,0,.05)'; for (let i = 0; i < 300; i++) g.fillRect(Math.random() * 128, Math.random() * 128, 2, 2);
}, true);
walkT.repeat.set(1.5, ROAD_LEN / 3);
const road = new THREE.Mesh(new THREE.PlaneGeometry(7.6, ROAD_LEN), mat(0xffffff, { map: roadT })); road.rotation.x = -Math.PI / 2; road.position.set(0, 0, -ROAD_LEN / 2 + 20); road.receiveShadow = true; scene.add(road);
[-1, 1].forEach((s) => {
  const w = new THREE.Mesh(new THREE.PlaneGeometry(4.5, ROAD_LEN), mat(0xffffff, { map: walkT })); w.rotation.x = -Math.PI / 2; w.position.set(s * 6.15, 0.18, road.position.z); w.receiveShadow = true; scene.add(w);
  const curb = new THREE.Mesh(unitBox, mat(0xa49b8c)); curb.scale.set(0.3, 0.2, ROAD_LEN); curb.position.set(s * 3.9, 0.1, road.position.z); curb.receiveShadow = true; scene.add(curb);
  const yard = new THREE.Mesh(new THREE.PlaneGeometry(60, ROAD_LEN), mat(0x5f7d45)); yard.rotation.x = -Math.PI / 2; yard.position.set(s * 38.4, 0.02, road.position.z); scene.add(yard);
});

// ---------- domy (recyklují se) ----------
const HOUSE_PAL = [['#ecd6ae', '#8cc4ee', '#7a4a2a'], ['#dcb99a', '#a6d8ff', '#2f5f7a'], ['#c9d6df', '#f4e1a0', '#7a1530'], ['#f1e2c2', '#8cc4ee', '#3b6b3b'], ['#d9a08a', '#ffe9a8', '#5a3a22'], ['#3b2a4a', '#f4c54a', '#1b1420'], ['#b9cba9', '#a6d8ff', '#8a5a2a'], ['#f2c6c6', '#9fd3ff', '#7a1530']];
const bayTex = HOUSE_PAL.map(([wall, glass, sh]) => tex(128, 128, (g) => {
  g.fillStyle = wall; g.fillRect(0, 0, 128, 128);
  for (let i = 0; i < 260; i++) { g.fillStyle = `rgba(0,0,0,${Math.random() * 0.05})`; g.fillRect(Math.random() * 128, Math.random() * 128, 3, 3); }
  g.fillStyle = 'rgba(0,0,0,.12)'; g.fillRect(0, 122, 128, 6);
  g.fillStyle = sh; g.fillRect(26, 26, 12, 70); g.fillRect(90, 26, 12, 70);
  g.fillStyle = '#f4efe6'; g.fillRect(38, 22, 52, 78);
  const gr = g.createLinearGradient(0, 26, 0, 96); gr.addColorStop(0, glass); gr.addColorStop(1, '#2a3550'); g.fillStyle = gr; g.fillRect(42, 26, 44, 70);
  g.fillStyle = 'rgba(255,255,255,.35)'; g.beginPath(); g.moveTo(44, 28); g.lineTo(60, 28); g.lineTo(44, 54); g.fill();
  g.fillStyle = '#f4efe6'; g.fillRect(62, 26, 4, 70); g.fillRect(42, 56, 44, 4);
  g.fillStyle = 'rgba(0,0,0,.25)'; g.fillRect(34, 100, 60, 6);
}));
const houseMats = {};
function houseMat(pal, cols, floors) {
  const k = pal + '|' + cols + '|' + floors;
  if (!houseMats[k]) { const t = bayTex[pal].clone(); t.wrapS = t.wrapT = THREE.RepeatWrapping; t.repeat.set(cols, floors); t.needsUpdate = true; houseMats[k] = mat(0xffffff, { map: t }); }
  return houseMats[k];
}
const ROOF_M = [0xa0442c, 0x8a3a3a, 0x6d5d4b, 0x7a6a8a, 0xb0603a, 0x5a6a7a].map((c) => mat(c, { flatShading: true }));
const signTex = (text, bg, fg) => tex(512, 128, (g) => { g.fillStyle = bg; g.fillRect(0, 0, 512, 128); g.strokeStyle = fg; g.lineWidth = 8; g.strokeRect(8, 8, 496, 112); g.fillStyle = fg; g.font = '800 54px Rubik, sans-serif'; g.textAlign = 'center'; g.textBaseline = 'middle'; g.fillText(text, 256, 68, 470); });
const SIGNS = [['STUDIO GYPSI VIBE', '#140d16', '#f4c54a'], ['TRH', '#d0302f', '#ffffff'], ['KLUB NOC', '#1d1d2b', '#ff4fa3'], ['MegaBeat Records', '#0e1a2e', '#7fd3ff'], ['FERŮV DŮM', '#7a1530', '#f4c54a'], ['NÁDRAŽÍ', '#5b4636', '#ffffff'], ['RÁDIO GYPSI VIBE', '#7a1530', '#ffffff'], ['ZLATÉ DESKY', '#2a1630', '#f4c54a']].map(([t, b, f]) => basic(0xffffff, { map: signTex(t, b, f), side: THREE.DoubleSide }));
const awnT = tex(64, 16, (g) => { for (let i = 0; i < 8; i++) { g.fillStyle = i % 2 ? '#fff6e6' : '#7a1530'; g.fillRect(i * 8, 0, 8, 16); } }, true); awnT.repeat.set(4, 1);
const AWN_M = [mat(0xffffff, { map: awnT }), mat(0x2f6b4f), mat(0xc0392b), mat(0x2e5d8a)];
const roofGeo = (() => { const sh = new THREE.Shape(); sh.moveTo(-0.5, 0); sh.lineTo(0.5, 0); sh.lineTo(0, 1); sh.lineTo(-0.5, 0); const g = new THREE.ExtrudeGeometry(sh, { depth: 1, bevelEnabled: false }); g.translate(0, 0, -0.5); return g; })();
const trunkM = mat(0x6b4a2a), LEAF_M = [mat(0x3d8a48, { flatShading: true }), mat(0x4f9a3a, { flatShading: true }), mat(0x2f7550, { flatShading: true })];
const poleM = std(0x2a2a30, { metalness: 0.6 }), lampHeadM = basic(0xffe9a8), woodM = mat(0x8a5a32), darkM = mat(0x221a1a), redM = mat(0xc0392b), potM = mat(0xb5562c);
const flowerM = [mat(0xff6fa8), mat(0xf4c54a), mat(0xffffff)];
const leafGeo = [new THREE.IcosahedronGeometry(1.4, 1), new THREE.IcosahedronGeometry(1.0, 1)];
const HOUSES = 24, SPACING = 8, SPAN = HOUSES * SPACING;
const scenery = [];
function dressHouse(h) {
  const s = h.s, fz = rnd(5.6, 7.4), floors = 2 + Math.floor(Math.random() * 3), ht = floors * 2.6, pal = Math.floor(Math.random() * HOUSE_PAL.length);
  const cols = Math.max(2, Math.round(fz / 2.4));
  h.body.scale.set(6, ht, fz); h.body.position.y = ht / 2; h.body.material = houseMat(pal, cols, floors);
  const pitched = Math.random() < 0.6;
  h.roof.visible = pitched; h.flat.visible = !pitched; h.chim.visible = pitched && Math.random() < 0.6;
  h.roof.scale.set(6.6, rnd(1.6, 2.6), fz + 0.5); h.roof.position.y = ht; h.roof.material = pick(ROOF_M);
  h.flat.scale.set(6.3, 0.45, fz + 0.3); h.flat.position.y = ht + 0.22;
  h.chim.position.set(s * 1.2, ht + 1.4, fz * 0.25);
  const shop = Math.random() < 0.45;
  h.shopWin.visible = shop; h.awn.visible = shop || Math.random() < 0.3;
  h.awn.material = pick(AWN_M); h.awn.scale.z = fz * 0.55;
  const dz = (Math.random() < 0.5 ? -1 : 1) * fz * 0.22;
  h.door.position.z = dz; h.shopWin.position.z = -dz * 0.9; h.awn.position.z = shop ? -dz * 0.9 : dz;
  h.balc.visible = floors >= 3 && Math.random() < 0.6; h.balc.position.z = rnd(-1, 1);
  const sg = Math.random() < 0.38; h.sign.visible = sg;
  if (sg) { h.sign.material = pick(SIGNS); h.sign.position.y = Math.min(ht - 0.9, 3.5); h.sign.scale.x = Math.min(1, fz / 6); }
  h.tree.visible = Math.random() < 0.55; h.tree.position.z = rnd(-2.5, 2.5);
  h.tree.children[1].material = pick(LEAF_M); h.tree.children[2].material = pick(LEAF_M); h.tree.scale.setScalar(rnd(0.85, 1.2));
  h.lamp.visible = h.i % 2 === 0;
  h.bench.visible = !h.tree.visible && Math.random() < 0.5;
  h.pot.visible = Math.random() < 0.5; h.pot.position.z = -dz;
  h.hyd.visible = Math.random() < 0.25;
}
for (let i = 0; i < HOUSES; i++) for (const s of [-1, 1]) {
  const g = new THREE.Group();
  const body = add(g, unitBox, houseMat(0, 2, 2), 0, 0, 0, false);
  const roof = add(g, roofGeo, ROOF_M[0], 0, 0, 0, false);
  const flat = add(g, unitBox, mat(0x4a3a3a), 0, 0, 0, false);
  const chim = add(g, unitBox, mat(0x7a4a3a), 0, 0, 0, false); chim.scale.set(0.6, 1.6, 0.6);
  const door = add(g, unitBox, woodM, -s * 3.02, 1.05, 0, false); door.scale.set(0.08, 2.1, 1.1);
  const shopWin = add(g, unitBox, std(0x2a3550, { metalness: 0.4, roughness: 0.15 }), -s * 3.02, 1.3, 0, false); shopWin.scale.set(0.08, 1.4, 2.2);
  const awn = add(g, unitBox, AWN_M[0], -s * 3.55, 2.55, 0, false); awn.scale.set(1.2, 0.08, 3); awn.rotation.z = s * 0.3;
  const balc = new THREE.Group(); add(balc, unitBox, mat(0xe8e0d0), 0, 0, 0, false).scale.set(0.9, 0.12, 2.2); add(balc, unitBox, darkM, -s * 0.42, 0.38, 0, false).scale.set(0.05, 0.65, 2.2);
  balc.position.set(-s * 3.45, 5.25, 0); g.add(balc);
  const sign = new THREE.Mesh(new THREE.PlaneGeometry(5, 1.25), SIGNS[0]); sign.position.set(-s * 3.04, 3.5, 0); sign.rotation.y = -s * Math.PI / 2; g.add(sign);
  const tree = new THREE.Group(); add(tree, unitBox, trunkM, 0, 1.2, 0).scale.set(0.32, 2.4, 0.32);
  add(tree, leafGeo[0], LEAF_M[0], 0, 3.2, 0); add(tree, leafGeo[1], LEAF_M[1], 0.45, 4.2, 0.2);
  tree.position.set(-s * 4.0, 0.18, 0); g.add(tree);
  const lamp = new THREE.Group(); add(lamp, unitBox, poleM, 0, 2.6, 0).scale.set(0.14, 5.2, 0.14);
  add(lamp, unitBox, poleM, s * 0.6, 5.15, 0, false).scale.set(1.2, 0.1, 0.1);
  add(lamp, new THREE.SphereGeometry(0.26, 10, 8), lampHeadM, s * 1.15, 4.95, 0, false);
  lamp.position.set(-s * 6.85, 0.18, -2); g.add(lamp);
  const bench = new THREE.Group(); add(bench, unitBox, woodM, 0, 0.5, 0).scale.set(0.5, 0.08, 1.8); add(bench, unitBox, woodM, s * 0.22, 0.85, 0).scale.set(0.08, 0.5, 1.8);
  add(bench, unitBox, darkM, 0, 0.25, -0.75).scale.set(0.45, 0.5, 0.08); add(bench, unitBox, darkM, 0, 0.25, 0.75).scale.set(0.45, 0.5, 0.08);
  bench.position.set(-s * 3.5, 0.18, 1.5); g.add(bench);
  const pot = new THREE.Group(); add(pot, new THREE.CylinderGeometry(0.35, 0.26, 0.55, 10), potM, 0, 0.28, 0);
  [[0, 0.68, 0], [0.15, 0.62, 0.1], [-0.12, 0.64, -0.1]].forEach(([x, y, z], k) => add(pot, new THREE.SphereGeometry(0.17, 8, 6), flowerM[k], x, y, z, false));
  pot.position.set(-s * 3.45, 0.18, 0); g.add(pot);
  const hyd = new THREE.Group(); add(hyd, new THREE.CylinderGeometry(0.16, 0.2, 0.7, 10), redM, 0, 0.35, 0); add(hyd, new THREE.SphereGeometry(0.17, 10, 6), redM, 0, 0.72, 0);
  hyd.position.set(-s * 6.9, 0.18, 2.2); g.add(hyd);
  g.position.set(s * 11.4, 0, 10 - i * SPACING);
  const h = { g, body, roof, flat, chim, door, shopWin, awn, balc, sign, tree, lamp, bench, pot, hyd, s, i }; dressHouse(h); scene.add(g); scenery.push(h);
}

// ---------- postavy (kloubová kostra, plynulé pózy) ----------
const vestT = tex(128, 128, (g) => {
  g.fillStyle = '#c9a227'; g.fillRect(0, 0, 128, 128);
  for (let i = 0; i < 14; i++) {
    const x = (i * 37) % 128, y = (i * 53) % 128;
    g.fillStyle = i % 2 ? '#7a1530' : '#2a1a12';
    g.beginPath(); g.ellipse(x, y, 9, 14, (i % 4) * 0.8, 0, Math.PI * 2); g.fill();
    g.fillStyle = '#f7e2a0'; g.beginPath(); g.arc(x + 2, y - 3, 3, 0, Math.PI * 2); g.fill();
  }
}, true);
vestT.repeat.set(2, 1);
const CHARS = [
  { id: 'fero', name: 'Báro Fero', price: 0, o: { shirt: 0x2a1f1a, vest: true, hat: true, mustache: true, chain: true, wide: 1.28, belly: true } },
  { id: 'bengory', name: 'Bengory', price: 300, o: { shirt: 0xc0392b, inner: 0xff6fa8, pants: 0x1a1a2a, longHair: true, hairColor: 0x2a1410, pinkShades: true, hoops: true, lips: true, female: true } },
  { id: 'rico', name: 'Rico', price: 600, o: { shirt: 0x111111, beard: true, shades: true, chain: true, phone: true } },
  { id: 'mirek', name: 'Mirek', price: 1000, o: { shirt: 0x1f2f5c, beard: true, hood: true, headphones: true, buzz: true } },
];
const capsule = (r, l) => new THREE.CapsuleGeometry(r, l, 4, 10);
function person(o) {
  const root = new THREE.Group(), w = o.wide || 1, fem = o.female ? 0.88 : 1;
  const skin = mat(o.skin || 0xb9784a), shirt = mat(o.shirt), pants = mat(o.pants || 0x24242c), dark = mat(0x16110e), hairM = mat(o.hairColor || 0x1b1410);
  const body = new THREE.Group(); body.position.y = 0.95; root.add(body);
  const torso = new THREE.Group(); body.add(torso);
  const p = (parent, geo, m, x, y, z) => add(parent, geo, m, x, y, z);
  // nohy: kyčel -> stehno -> koleno -> lýtko -> bota
  const leg = (side) => {
    const hip = new THREE.Group(); hip.position.set(side * 0.15 * w, 0, 0); body.add(hip);
    p(hip, capsule(0.105 * w, 0.28), pants, 0, -0.22, 0);
    const knee = new THREE.Group(); knee.position.y = -0.46; hip.add(knee);
    p(knee, capsule(0.085 * w, 0.28), pants, 0, -0.21, 0);
    p(knee, unitBox, mat(0x1a1410), 0, -0.44, -0.06).scale.set(0.19 * w, 0.12, 0.34);
    p(knee, unitBox, mat(0xf2efe8), 0, -0.49, -0.06).scale.set(0.2 * w, 0.03, 0.35);
    return { hip, knee };
  };
  const L = leg(-1), R = leg(1);
  p(torso, capsule(0.2 * w, 0.12), pants, 0, 0.04, 0).scale.set(1.25, 1, 0.8);
  const chest = p(torso, new THREE.CylinderGeometry(0.3 * w * fem, 0.25 * w, 0.66, 14), shirt, 0, 0.42, 0); chest.scale.z = o.belly ? 0.95 : 0.72;
  if (o.belly) p(torso, new THREE.SphereGeometry(0.26 * w, 14, 10), shirt, 0, 0.3, -0.06).scale.set(1, 0.95, 0.9);
  if (o.female) { p(torso, new THREE.SphereGeometry(0.1, 10, 8), shirt, -0.1, 0.55, -0.16); p(torso, new THREE.SphereGeometry(0.1, 10, 8), shirt, 0.1, 0.55, -0.16); }
  if (o.inner) { const i = p(torso, unitBox, mat(o.inner), 0, 0.46, -0.18); i.scale.set(0.24, 0.5, 0.05); }
  if (o.vest) { const v = p(torso, new THREE.CylinderGeometry(0.315 * w, 0.265 * w, 0.62, 14, 1, true, -2.2, 4.4), mat(0xffffff, { map: vestT, side: THREE.DoubleSide }), 0, 0.42, 0); v.scale.z = chest.scale.z * 1.06; }
  if (o.chain) { const c = p(torso, new THREE.TorusGeometry(0.15 * w, 0.022, 6, 18), std(0xf4c54a, { metalness: 0.85, roughness: 0.25 }), 0, 0.66, -0.15); c.rotation.x = 1.15; }
  if (o.hood) { const hd = p(torso, new THREE.SphereGeometry(0.2, 12, 8), shirt, 0, 0.78, 0.14); hd.scale.set(1.2, 0.7, 0.8); }
  p(torso, new THREE.CylinderGeometry(0.08, 0.09, 0.14, 8), skin, 0, 0.8, 0);
  // hlava
  const head = new THREE.Group(); head.position.y = 1.03; torso.add(head);
  p(head, new THREE.SphereGeometry(0.23, 18, 14), skin, 0, 0, 0).scale.set(1, 1.1, 1);
  p(head, new THREE.SphereGeometry(0.04, 8, 6), skin, 0, -0.02, -0.23);
  [-1, 1].forEach((x) => { p(head, new THREE.SphereGeometry(0.035, 8, 6), dark, x * 0.08, 0.04, -0.205); p(head, new THREE.SphereGeometry(0.045, 8, 6), skin, x * 0.23, 0, 0); });
  if (o.hair !== false) { const hr = p(head, new THREE.SphereGeometry(0.245, 16, 10, 0, Math.PI * 2, 0, Math.PI * (o.longHair ? 0.62 : o.buzz ? 0.42 : 0.5)), hairM, 0, 0.03, 0.02); hr.scale.set(1.03, 1.12, 1.05); hr.rotation.x = 0.25; }
  if (o.longHair) { const lh = p(head, unitBox, hairM, 0, -0.3, 0.14); lh.scale.set(0.46, 0.7, 0.18); lh.rotation.x = -0.08; }
  if (o.beard) { const b = p(head, new THREE.SphereGeometry(0.22, 14, 8, 0, Math.PI * 2, Math.PI * 0.55, Math.PI * 0.45), hairM, 0, -0.02, -0.02); b.scale.set(1.04, 1.1, 1.06); }
  if (o.mustache) { p(head, unitBox, dark, 0, -0.08, -0.22).scale.set(0.28, 0.06, 0.05); p(head, unitBox, dark, -0.14, -0.13, -0.21).scale.set(0.05, 0.12, 0.05); p(head, unitBox, dark, 0.14, -0.13, -0.21).scale.set(0.05, 0.12, 0.05); }
  if (o.lips) p(head, unitBox, mat(0xb0203a), 0, -0.11, -0.215).scale.set(0.09, 0.03, 0.03);
  if (o.hat) { p(head, new THREE.CylinderGeometry(0.42, 0.42, 0.035, 24), dark, 0, 0.22, 0); p(head, new THREE.CylinderGeometry(0.21, 0.245, 0.3, 18), dark, 0, 0.37, 0); p(head, new THREE.CylinderGeometry(0.25, 0.25, 0.06, 18), mat(0x7a1530), 0, 0.26, 0); }
  if (o.shades) p(head, unitBox, mat(0x050505), 0, 0.04, -0.215).scale.set(0.3, 0.075, 0.04);
  if (o.pinkShades) { const s = p(head, unitBox, mat(0xff6fa8), 0, 0.22, -0.1); s.scale.set(0.32, 0.07, 0.05); s.rotation.x = -0.4; }
  if (o.hoops) [-1, 1].forEach((x) => { const t = p(head, new THREE.TorusGeometry(0.06, 0.012, 6, 14), std(0xf4c54a, { metalness: 0.85, roughness: 0.25 }), x * 0.24, -0.12, 0); t.rotation.y = Math.PI / 2; });
  if (o.headphones) { p(head, new THREE.TorusGeometry(0.255, 0.03, 6, 20, Math.PI), mat(0x9a9aa0), 0, 0.02, 0); [-1, 1].forEach((x) => p(head, new THREE.CylinderGeometry(0.09, 0.09, 0.07, 12), mat(0x2a2a30), x * 0.25, 0, 0).rotation.z = Math.PI / 2); }
  // ruce: rameno -> nadloktí -> loket -> předloktí -> dlaň
  const arm = (side) => {
    const sh = new THREE.Group(); sh.position.set(side * (0.31 * w * fem + 0.05), 0.7, 0); sh.rotation.z = side * 0.12; torso.add(sh);
    p(sh, new THREE.SphereGeometry(0.1 * w, 10, 8), shirt, 0, 0, 0);
    p(sh, capsule(0.08 * w, 0.22), shirt, 0, -0.18, 0);
    const el = new THREE.Group(); el.position.y = -0.36; sh.add(el);
    p(el, capsule(0.068 * w, 0.2), o.short ? skin : shirt, 0, -0.15, 0);
    p(el, new THREE.SphereGeometry(0.075 * w, 10, 8), skin, 0, -0.32, 0);
    return { sh, el };
  };
  const AL = arm(-1), AR = arm(1);
  if (o.phone) { const ph = p(AR.el, unitBox, mat(0x111111), 0, -0.36, -0.06); ph.scale.set(0.1, 0.18, 0.02); }
  root.userData = { body, torso, head, L, R, AL, AR, ph: Math.random() * 6, c: { hL: 0, hR: 0, kL: 0, kR: 0, sL: 0, sR: 0, eL: 0.3, eR: 0.3, lean: 0, y: 0.95 } };
  return root;
}
const T = { hL: 0, hR: 0, kL: 0, kR: 0, sL: 0, sR: 0, eL: 0, eR: 0, lean: 0, y: 0.95 };
function pose(pp, mode, dt, speed = 10) {
  const u = pp.userData, c = u.c;
  if (mode === 'run') {
    u.ph += dt * (7 + speed * 0.28);
    const s = Math.sin(u.ph), co = Math.cos(u.ph);
    T.hL = s * 0.95; T.hR = -s * 0.95;
    T.kL = -(0.2 + 1.3 * Math.max(0, co)); T.kR = -(0.2 + 1.3 * Math.max(0, -co));
    T.sL = -s * 0.95; T.sR = s * 0.95; T.eL = T.eR = 1.25;
    T.lean = -0.22; T.y = 0.93 + Math.abs(co) * 0.08;
  } else if (mode === 'jump') {
    T.hL = 1.05; T.hR = 0.3; T.kL = -1.7; T.kR = -0.9; T.sL = 2.6; T.sR = 2.2; T.eL = T.eR = 0.4; T.lean = -0.12; T.y = 0.95;
  } else if (mode === 'slide') {
    T.hL = 2.2; T.hR = 1.9; T.kL = -2.3; T.kR = -2.1; T.sL = 1.3; T.sR = 1.1; T.eL = T.eR = 1.4; T.lean = -0.95; T.y = 0.55;
  } else if (mode === 'wave') {
    u.ph += dt * 6; T.hL = T.hR = 0; T.kL = T.kR = 0; T.sL = 0.1; T.sR = 2.7 + Math.sin(u.ph) * 0.35; T.eL = 0.2; T.eR = 0.6; T.lean = 0; T.y = 0.95 + Math.abs(Math.sin(u.ph * 0.5)) * 0.06;
  } else { // idle
    u.ph += dt * 2; T.hL = T.hR = 0; T.kL = T.kR = -0.05; T.sL = T.sR = 0.05; T.eL = T.eR = 0.25; T.lean = Math.sin(u.ph) * 0.03; T.y = 0.95;
  }
  const k = 1 - Math.exp(-dt * (mode === 'run' ? 22 : 16));
  for (const key in T) c[key] += (T[key] - c[key]) * k;
  u.body.position.y = c.y; u.body.rotation.x = c.lean;
  u.L.hip.rotation.x = c.hL; u.R.hip.rotation.x = c.hR; u.L.knee.rotation.x = c.kL; u.R.knee.rotation.x = c.kR;
  u.AL.sh.rotation.x = c.sL; u.AR.sh.rotation.x = c.sR; u.AL.el.rotation.x = c.eL; u.AR.el.rotation.x = c.eR;
}

function makeCar(color, o = {}) {
  const g = new THREE.Group(), bm = std(color, { metalness: 0.45, roughness: 0.3 }), glass = std(0x9ccbe8, { metalness: 0.3, roughness: 0.08 });
  const L = o.long ? 5.4 : 4.4, W = 2.05;
  add(g, unitBox, bm, 0, 0.68, 0).scale.set(W, 0.62, L);
  add(g, unitBox, bm, 0, 0.88, -L * 0.36).scale.set(W * 0.98, 0.25, L * 0.26);
  add(g, unitBox, darkM, 0, 0.4, -L / 2 - 0.05).scale.set(W * 0.96, 0.22, 0.14);
  add(g, unitBox, darkM, 0, 0.4, L / 2 + 0.05).scale.set(W * 0.96, 0.22, 0.14);
  if (o.convertible) { const ws = add(g, unitBox, glass, 0, 1.25, -L * 0.16); ws.scale.set(W * 0.86, 0.55, 0.05); ws.rotation.x = -0.45; add(g, unitBox, mat(0xe8dcc0), 0, 1.05, L * 0.18).scale.set(W * 0.8, 0.45, 0.9); }
  else { add(g, unitBox, glass, 0, 1.28, 0.1).scale.set(W * 0.84, 0.6, L * 0.44); add(g, unitBox, bm, 0, 1.6, 0.1).scale.set(W * 0.86, 0.07, L * 0.4); }
  if (o.trim) add(g, unitBox, std(o.trim, { metalness: 0.9, roughness: 0.2 }), 0, 0.8, 0).scale.set(W + 0.03, 0.07, L * 0.9);
  const wg = new THREE.CylinderGeometry(0.42, 0.42, 0.32, 16), wm = mat(0x111111), rimM = std(o.rim || 0xcfcfcf, { metalness: 0.9, roughness: 0.2 });
  const wheels = [];
  [[-1, -1], [1, -1], [-1, 1], [1, 1]].forEach(([sx, sz]) => {
    const pv = new THREE.Group(); pv.position.set(sx * W / 2, 0.42, sz * L * 0.32); g.add(pv);
    add(pv, wg, wm, 0, 0, 0).rotation.z = Math.PI / 2;
    add(pv, unitBox, rimM, sx * 0.02, 0, 0, false).scale.set(0.34, 0.5, 0.12);
    wheels.push(pv);
  });
  const hl = basic(0xfff3b0), tl = basic(0xd0302f);
  [-0.68, 0.68].forEach((x) => { add(g, unitBox, hl, x, 0.74, -L / 2 - 0.01, false).scale.set(0.38, 0.18, 0.04); add(g, unitBox, tl, x, 0.74, L / 2 + 0.01, false).scale.set(0.38, 0.15, 0.04); });
  g.userData.wheels = wheels;
  return g;
}

// ---------- zlaté desky Gypsi Vibe ----------
const recTop = tex(256, 256, (g) => {
  const gr = g.createRadialGradient(100, 90, 10, 128, 128, 128); gr.addColorStop(0, '#fff3b8'); gr.addColorStop(0.45, '#f4c54a'); gr.addColorStop(1, '#a8781a');
  g.fillStyle = gr; g.beginPath(); g.arc(128, 128, 128, 0, Math.PI * 2); g.fill();
  for (let r = 76; r < 124; r += 4) { g.strokeStyle = r % 8 ? 'rgba(120,80,10,.35)' : 'rgba(255,250,220,.25)'; g.lineWidth = 1.5; g.beginPath(); g.arc(128, 128, r, 0, Math.PI * 2); g.stroke(); }
  g.fillStyle = 'rgba(255,255,255,.45)'; g.beginPath(); g.moveTo(128, 128); g.arc(128, 128, 124, -2.4, -1.9); g.fill();
  g.fillStyle = '#b8202f'; g.beginPath(); g.arc(128, 128, 70, 0, Math.PI * 2); g.fill();
  g.strokeStyle = '#f4c54a'; g.lineWidth = 3; g.beginPath(); g.arc(128, 128, 64, 0, Math.PI * 2); g.stroke();
  g.fillStyle = '#fff3c8'; g.textAlign = 'center'; g.textBaseline = 'middle';
  g.font = '800 34px Rubik, sans-serif'; g.fillText('GYPSI', 128, 104); g.fillText('VIBE', 128, 152);
  g.fillStyle = '#140d16'; g.beginPath(); g.arc(128, 128, 7, 0, Math.PI * 2); g.fill();
});
const recGeo = new THREE.CylinderGeometry(0.5, 0.5, 0.07, 36);
const recSide = std(0xf4c54a, { metalness: 0.7, roughness: 0.25, emissive: 0x5a3c00 });
const recFace = mat(0xffffff, { map: recTop, emissive: 0x2a1a00 });
const recMats = [recSide, recFace, recFace];
function mkRec(lane, y) {
  const g = new THREE.Group(), m = new THREE.Mesh(recGeo, recMats); m.rotation.x = Math.PI / 2; g.add(m);
  g.position.y = y; g.rotation.y = Math.random() * 6;
  return { g, lane, type: 'rec', len: 0.8, y };
}

// ---------- překážky a předměty ----------
const stripeT = tex(64, 16, (g) => { for (let i = 0; i < 8; i++) { g.fillStyle = i % 2 ? '#fff' : '#d0302f'; g.fillRect(i * 8, 0, 8, 16); } }, true); stripeT.repeat.set(2, 1);
const stripeM = mat(0xffffff, { map: stripeT });
const warnM = basic(0xff9a2a);
const CLOTH = [0xff6fa8, 0x2e86de, 0xf4c54a, 0xffffff, 0x27ae60, 0xd0302f].map((c) => mat(c, { side: THREE.DoubleSide }));
const CAR_COL = [0x3d6fb6, 0xd9d9d9, 0x2f8f6b, 0xc96a1b, 0x4b4b55, 0x0e1a2e, 0xb0203a];
const objs = [];
function mkBarrier(lane) {
  const g = new THREE.Group();
  add(g, unitBox, stripeM, 0, 0.95, 0).scale.set(2.2, 0.32, 0.16); add(g, unitBox, stripeM, 0, 0.45, 0).scale.set(2.2, 0.32, 0.16);
  [-1, 1].forEach((x) => { add(g, unitBox, darkM, x, 0.55, 0).scale.set(0.12, 1.1, 0.3); add(g, unitBox, darkM, x, 0.04, 0).scale.set(0.5, 0.08, 0.7); add(g, new THREE.SphereGeometry(0.11, 10, 8), warnM, x, 1.22, 0, false); });
  return { g, lane, type: 'low', len: 0.6 };
}
function mkLaundry(lane) {
  const g = new THREE.Group(), pole = mat(0x5a3a22);
  add(g, unitBox, pole, -1.15, 1.35, 0).scale.set(0.12, 2.7, 0.12); add(g, unitBox, pole, 1.15, 1.35, 0).scale.set(0.12, 2.7, 0.12);
  add(g, unitBox, mat(0xeeeeee), 0, 2.5, 0, false).scale.set(2.3, 0.03, 0.03);
  const cloth = [];
  for (let i = 0; i < 4; i++) {
    const pv = new THREE.Group(); pv.position.set(-0.82 + i * 0.55, 2.48, 0); g.add(pv);
    const h = 0.85 + (i % 2) * 0.35; add(pv, new THREE.PlaneGeometry(0.5, h), CLOTH[(lane * 2 + i) % CLOTH.length], 0, -h / 2, 0);
    cloth.push(pv);
  }
  g.userData.cloth = cloth;
  return { g, lane, type: 'high', len: 0.5 };
}
function mkCar(lane, oncoming) {
  const g = makeCar(pick(CAR_COL));
  if (oncoming) g.rotation.y = Math.PI;
  return { g, lane, type: 'block', len: 4.4, v: oncoming ? 8 : 0 };
}
const wagonT = tex(256, 128, (g) => {
  g.fillStyle = '#2f6b4f'; g.fillRect(0, 0, 256, 128);
  for (let x = 14; x < 256; x += 60) { g.fillStyle = '#f4efe6'; g.fillRect(x - 3, 22, 40, 44); const gr = g.createLinearGradient(0, 25, 0, 63); gr.addColorStop(0, '#cfe8f7'); gr.addColorStop(1, '#4a6a8a'); g.fillStyle = gr; g.fillRect(x, 25, 34, 38); }
  g.fillStyle = '#f4c54a'; g.fillRect(0, 86, 256, 8); g.fillStyle = '#7a1530'; g.fillRect(0, 96, 256, 4);
  g.fillStyle = 'rgba(0,0,0,.25)'; g.fillRect(0, 120, 256, 8);
}, true);
const sleeperT = tex(64, 64, (g) => { g.fillStyle = '#5a4a3a'; g.fillRect(0, 0, 64, 64); g.fillStyle = '#3a2a1a'; for (let y = 4; y < 64; y += 16) g.fillRect(0, y, 64, 8); }, true);
const roofWM = mat(0x8a8a90), endM = mat(0x245a3f), railM = std(0xb0b0b8, { metalness: 0.8, roughness: 0.3 });
const halfCyl = new THREE.CylinderGeometry(1.18, 1.18, 1, 14, 1, false, Math.PI / 2, Math.PI);
function mkWagon(lane, n, oncoming) {
  const g = new THREE.Group(), CL = 12.5, L = CL * n + (n - 1) * 0.6;
  const sideM = mat(0xffffff, { map: wagonT.clone() }); sideM.map.needsUpdate = true; sideM.map.repeat.set(3, 1); sideM.map.wrapS = THREE.RepeatWrapping;
  for (let k = 0; k < n; k++) {
    const z = -L / 2 + CL / 2 + k * (CL + 0.6);
    add(g, unitBox, [sideM, sideM, endM, endM, endM, endM], 0, 1.9, z).scale.set(2.36, 2.9, CL);
    const rf = add(g, halfCyl, roofWM, 0, 3.35, z); rf.rotation.x = Math.PI / 2; rf.scale.set(1, CL, 0.4);
    [-4.2, 4.2].forEach((dz) => { add(g, unitBox, darkM, 0, 0.32, z + dz).scale.set(2, 0.5, 2); });
  }
  add(g, unitBox, basic(0xfff3b0), 0.7, 1.2, -L / 2 - 0.02, false).scale.set(0.35, 0.3, 0.05);
  add(g, unitBox, basic(0xfff3b0), -0.7, 1.2, -L / 2 - 0.02, false).scale.set(0.35, 0.3, 0.05);
  add(g, unitBox, std(0x2a3550, { metalness: 0.4, roughness: 0.1 }), 0, 2.4, -L / 2 - 0.02, false).scale.set(1.7, 0.9, 0.05);
  const sl = sleeperT.clone(); sl.needsUpdate = true; sl.wrapS = sl.wrapT = THREE.RepeatWrapping; sl.repeat.set(1, (L + 8) / 4);
  const bed = add(g, new THREE.PlaneGeometry(2.3, L + 8), mat(0xffffff, { map: sl }), 0, 0.03, 0, false); bed.rotation.x = -Math.PI / 2;
  [-0.75, 0.75].forEach((x) => add(g, unitBox, railM, x, 0.09, 0, false).scale.set(0.1, 0.12, L + 8));
  if (oncoming) g.rotation.y = Math.PI;
  return { g, lane, type: 'block', len: L, v: oncoming ? 7 : 0, train: true };
}
const haloT = glowTex('rgba(255,255,255,.95)', 'rgba(255,210,120,.45)');
function halo(g, color, size) { const s = new THREE.Sprite(new THREE.SpriteMaterial({ map: haloT, color, depthWrite: false, blending: THREE.AdditiveBlending })); s.scale.set(size, size, 1); g.add(s); return s; }
function mkPower(lane, kind) {
  const g = new THREE.Group(), spin = new THREE.Group(); g.add(spin);
  if (kind === 'kara') { const c = makeCar(0x6d1027, { long: true, trim: 0xf4c54a, rim: 0xf4c54a }); c.scale.setScalar(0.3); c.position.y = -0.25; spin.add(c); }
  if (kind === 'housle') { const b = add(spin, new THREE.SphereGeometry(0.3, 14, 10), mat(0x9a4a1a), 0, -0.1, 0); b.scale.set(0.9, 1.35, 0.35); add(spin, new THREE.SphereGeometry(0.22, 12, 10), mat(0x9a4a1a), 0, 0.28, 0).scale.set(0.9, 1, 0.35); add(spin, unitBox, mat(0x2a1a10), 0, 0.75, 0).scale.set(0.07, 0.6, 0.07); }
  if (kind === 'mobil') { add(spin, unitBox, mat(0x111111), 0, 0, 0).scale.set(0.44, 0.8, 0.07); add(spin, new THREE.PlaneGeometry(0.38, 0.68), basic(0xff4fa3), 0, 0, 0.04, false); add(spin, new THREE.PlaneGeometry(0.38, 0.68), basic(0xff4fa3), 0, 0, -0.04, false).rotation.y = Math.PI; }
  halo(g, kind === 'kara' ? 0xffb347 : kind === 'housle' ? 0x9fe8ff : 0xff6fd0, 2.6);
  g.position.y = 1.35; g.userData.spin = spin;
  return { g, lane, type: 'power', kind, len: 1, y: 1.35 };
}
function mkKid(lane, idx) {
  const k = KIDS[idx], g = new THREE.Group(), kid = person({ shirt: k[1], hairColor: 0x1b1410, short: true }); kid.scale.setScalar(0.55); kid.rotation.y = Math.PI; g.add(kid);
  const s = new THREE.Sprite(new THREE.SpriteMaterial({ map: tex(256, 64, (c) => { c.fillStyle = '#fff8e6'; c.beginPath(); c.roundRect ? c.roundRect(2, 2, 252, 60, 18) : c.rect(2, 2, 252, 60); c.fill(); c.fillStyle = '#7a1530'; c.font = '800 34px Rubik, sans-serif'; c.textAlign = 'center'; c.fillText(k[0], 128, 44); }), depthWrite: false }));
  s.scale.set(2.2, 0.55, 1); s.position.y = 1.85; g.add(s);
  halo(g, 0xfff0c0, 2.4).position.y = 0.7;
  g.userData.kid = kid;
  return { g, lane, type: 'kid', idx, len: 1.2 };
}
function mkTape(lane) {
  const g = new THREE.Group(), spin = new THREE.Group(); g.add(spin);
  add(spin, unitBox, std(0xf4c54a, { metalness: 0.8, roughness: 0.25, emissive: 0x3a2800 }), 0, 0, 0).scale.set(0.9, 0.56, 0.12);
  [-0.2, 0.2].forEach((x) => add(spin, new THREE.CylinderGeometry(0.1, 0.1, 0.14, 12), mat(0x3a2a10), x, 0.02, 0).rotation.x = Math.PI / 2);
  halo(g, 0xffe08a, 2.4);
  g.position.y = 1.35; g.userData.spin = spin; return { g, lane, type: 'tape', len: 1, y: 1.35 };
}
function place(o, z) { o.g.position.x = LANES[o.lane]; o.g.position.z = z; o.z = z; scene.add(o.g); objs.push(o); return o; }
function removeObj(o) { scene.remove(o.g); o.dead = true; }

// ---------- efekty: jiskry, prach, čáry rychlosti ----------
const partGeo = new THREE.BoxGeometry(0.13, 0.13, 0.13);
const sparkM = basic(0xffd75a), dustM = mat(0xd9c7b0, { transparent: true, opacity: 0.8 });
const parts = [];
for (let i = 0; i < 70; i++) { const m = new THREE.Mesh(partGeo, sparkM); m.visible = false; scene.add(m); parts.push({ m, v: new THREE.Vector3(), life: 0, max: 1, world: false }); }
let partI = 0;
function burst(x, y, z, n, kind) {
  for (let i = 0; i < n; i++) {
    const p = parts[partI++ % parts.length]; p.m.visible = true; p.m.position.set(x + rnd(-0.2, 0.2), y + rnd(-0.2, 0.2), z + rnd(-0.2, 0.2));
    if (kind === 'spark') { p.m.material = sparkM; p.v.set(rnd(-3, 3), rnd(1.5, 5), rnd(-3, 2)); p.max = p.life = rnd(0.35, 0.6); p.world = false; p.g = 9; }
    else { p.m.material = dustM; p.v.set(rnd(-1.4, 1.4), rnd(0.4, 1.6), rnd(0, 1.5)); p.max = p.life = rnd(0.3, 0.55); p.world = true; p.g = 2; }
  }
}
const lineM = basic(0xffffff, { transparent: true, opacity: 0, depthWrite: false, blending: THREE.AdditiveBlending });
const lines = [];
for (let i = 0; i < 26; i++) { const m = new THREE.Mesh(unitBox, lineM); m.scale.set(0.025, 0.025, rnd(2, 4)); const sd = Math.random() < 0.5 ? -1 : 1; m.position.set(sd * rnd(1.6, 6), rnd(0.4, 4.5), rnd(-40, 6)); scene.add(m); lines.push(m); }

// ---------- zvuky (krátké pípnutí přes WebAudio) ----------
let AC = null;
function ping(freq, dur = 0.09, type = 'triangle', vol = 0.08) {
  try {
    if (!AC) AC = new (window.AudioContext || window.webkitAudioContext)();
    const o = AC.createOscillator(), g = AC.createGain(); o.type = type; o.frequency.value = freq;
    g.gain.setValueAtTime(vol, AC.currentTime); g.gain.exponentialRampToValueAtTime(0.0001, AC.currentTime + dur);
    o.connect(g).connect(AC.destination); o.start(); o.stop(AC.currentTime + dur);
  } catch (e) {}
}

// ---------- generátor tratě ----------
let nextRow = 0, nextPower = 0, nextKid = 0, tapeAt = 0;
function recLine(lane, z0, n, arcAt) {
  for (let i = 0; i < n; i++) { const z = z0 - i * 2.2; let y = 1.1; if (arcAt !== undefined) { const d = Math.abs(z - arcAt); if (d < 4.8) y = 1.1 + (4.8 - d) * 0.42; } place(mkRec(lane, y), z); }
}
function spawnRow(z) {
  const r = Math.random(), lanes = [0, 1, 2].sort(() => Math.random() - 0.5);
  const free = lanes[0];
  if (r < 0.24) { // vlak v jednom pruhu, někdy jede proti
    const n = 1 + Math.floor(Math.random() * 2), on = Math.random() < 0.45;
    const o = place(mkWagon(lanes[1], n, on), z - (on ? 14 : 8));
    if (Math.random() < 0.6) place(Math.random() < 0.5 ? mkBarrier(lanes[2]) : mkLaundry(lanes[2]), z);
    recLine(free, z + 4, 8);
    return o.len * 0.6 + 6;
  }
  if (r < 0.5) { // dvě překážky, jeden volný pruh
    [lanes[1], lanes[2]].forEach((ln) => { const t = Math.random(); place(t < 0.4 ? mkCar(ln, Math.random() < 0.4) : t < 0.7 ? mkBarrier(ln) : mkLaundry(ln), z); });
    recLine(free, z + 6, 6);
    return 6;
  }
  if (r < 0.8) { // jedna překážka a desky přes ni
    const t = Math.random(), ln = lanes[1];
    if (t < 0.5) { place(mkBarrier(ln), z); recLine(ln, z + 7, 7, z); }
    else if (t < 0.8) { place(mkLaundry(ln), z); recLine(free, z + 4, 6); }
    else { place(mkCar(ln, true), z); recLine(free, z + 4, 6); }
    return 4;
  }
  // tři v řadě: plotek, prádlo, volno
  place(mkBarrier(lanes[0]), z); place(mkLaundry(lanes[1]), z); recLine(lanes[2], z + 6, 6);
  return 4;
}

// ---------- stav ----------
let S = null, hero = null, started = false, paused = false;
let charId = store.get('char', 'fero');
if (!store.get('owned', ['fero']).includes(charId)) charId = 'fero';
const found = new Set(store.get('kids', []));
const radio = new Audio(); radio.loop = true; let track = 0;
const keys = {};

function buildHero() {
  if (hero) scene.remove(hero);
  const c = CHARS.find((x) => x.id === charId) || CHARS[0];
  hero = person(c.o); scene.add(hero);
}
const heroKara = makeCar(0x6d1027, { long: true, trim: 0xf4c54a, rim: 0xf4c54a, convertible: true }); heroKara.visible = false; scene.add(heroKara);
const feroInCar = person(CHARS[0].o); feroInCar.scale.setScalar(0.78); feroInCar.position.set(0, 0.05, 0.4); heroKara.add(feroInCar);
pose(feroInCar, 'idle', 1); feroInCar.userData.AL.sh.rotation.x = feroInCar.userData.AR.sh.rotation.x = 1.3;
const karaGlow = halo(heroKara, 0xffb347, 7); karaGlow.position.y = 1; karaGlow.material.opacity = 0.35;
const chaser = person({ shirt: 0x111111, pants: 0x111111, shades: true, hair: false, wide: 1.35 }); chaser.scale.setScalar(1.08); chaser.visible = false; scene.add(chaser);

function newRun() {
  objs.forEach(removeObj); objs.length = 0;
  S = { dist: 0, recs: 0, speed: 14, lane: 1, x: 0, vx: 0, y: 0, vy: 0, slide: 0, jumpBuf: 0, stumble: 0, kara: 0, magnet: 0, dbl: 0, inv: 0, over: false, revived: false, t: 0, shake: 0, dustT: 0, air: false, fps: [] };
  nextRow = 28; nextPower = 200 + Math.random() * 120; nextKid = 170; tapeAt = found.size >= 2 && !store.get('tape', false) ? 900 : 0;
  recLine(1, -12, 8);
  for (let z = -38; z > SPAWN_Z + 10; z -= 23) spawnRow(z);
  buildHero(); hero.rotation.set(0, 0, 0); chaser.visible = false; heroKara.visible = false;
  camera.position.set(0, 3.5, 6.1); camera.lookAt(0, 1.3, -8);
  hud();
}

// ---------- HUD ----------
function hud() {
  if (!S) return;
  $('sDist').textContent = Math.floor(S.dist) + ' m';
  $('sBest').textContent = 'Rekord ' + store.get('best', 0) + ' m';
  $('sCoin').textContent = S.recs;
  $('sKids').textContent = 'Děti ' + found.size + ' / 9';
  const pw = [];
  if (S.kara > 0) pw.push('Ferova kára ' + Math.ceil(S.kara) + ' s');
  if (S.magnet > 0) pw.push('Mirkovy housle ' + Math.ceil(S.magnet) + ' s');
  if (S.dbl > 0) pw.push('Ricův mobil 2× ' + Math.ceil(S.dbl) + ' s');
  const key = pw.join('|'); if (key !== hud.k) { hud.k = key; $('pw').innerHTML = pw.map(() => '<div></div>').join(''); [...$('pw').children].forEach((d, i) => (d.textContent = pw[i])); }
}
let toastT;
function toast(m) { const t = $('toast'); t.textContent = m; t.style.opacity = 1; clearTimeout(toastT); toastT = setTimeout(() => (t.style.opacity = 0), 2600); }
function card(title, text) {
  const c = document.createElement('div'); c.className = 'card';
  const h = document.createElement('h3'); h.textContent = title; const p = document.createElement('p'); p.textContent = text;
  c.append(h, p); document.body.appendChild(c); setTimeout(() => c.remove(), 3200);
}
let D = null;
function dialog(lines, done) { D = { lines, i: -1, done, at: 0 }; $('dlg').hidden = false; nextLine(true); }
function nextLine(force) {
  if (!D || (!force && performance.now() - D.at < 220)) return;
  D.i++;
  if (D.i >= D.lines.length) { const d = D.done; D = null; $('dlg').hidden = true; d && d(); return; }
  const [p, n, t] = D.lines[D.i]; $('dImg').src = 'assets/p_' + p + '.png'; $('dName').textContent = n; $('dText').textContent = t; D.at = performance.now();
}
$('dlg').addEventListener('pointerdown', (e) => { e.stopPropagation(); nextLine(); });

function playTrack(i) { track = i; radio.src = TRACKS[i].src; radio.volume = 0.5; radio.play().catch(() => {}); $('radio').textContent = '♪ ' + TRACKS[i].name + '  ·  ťukni = další'; }
$('radio').addEventListener('pointerdown', (e) => { e.stopPropagation(); playTrack((track + 1) % TRACKS.length); });

function showRunUI(on) {
  ['score', 'coins', 'radio', 'pause'].forEach((id) => ($(id).hidden = !on));
  $('padL').hidden = $('padR').hidden = !(on && TOUCH);
  if (!on) { $('pw').innerHTML = ''; hud.k = ''; }
}
function setPause(on) {
  if (on && (!started || !S || S.over || paused)) return;
  if (!on && !paused) return;
  paused = on; $('paused').hidden = !on;
  if (on) radio.pause(); else { radio.play().catch(() => {}); last = performance.now(); }
}
$('pause').addEventListener('pointerdown', (e) => { e.stopPropagation(); setPause(true); });
$('resume').addEventListener('click', () => setPause(false));
$('pMenu').addEventListener('click', () => { bank(); paused = false; $('paused').hidden = true; radio.pause(); menu(); });

// ---------- menu ----------
function menu() {
  started = false; S = null; objs.forEach(removeObj); objs.length = 0; chaser.visible = false; heroKara.visible = false;
  showRunUI(false);
  const wallet = store.get('wallet', 0), owned = store.get('owned', ['fero']);
  $('chars').innerHTML = '';
  CHARS.forEach((c) => {
    const b = document.createElement('button'), has = owned.includes(c.id);
    b.textContent = c.name; const sm = document.createElement('small');
    sm.textContent = has ? (c.id === charId ? 'vybráno' : 'vybrat') : c.price + ' desek'; b.appendChild(sm);
    if (c.id === charId) b.classList.add('on');
    if (!has && wallet < c.price) b.disabled = true;
    b.addEventListener('click', () => {
      if (!has) { store.set('wallet', wallet - c.price); store.set('owned', [...owned, c.id]); toast(c.name + ' odemčen' + (c.o.female ? 'a' : '') + '!'); }
      charId = c.id; store.set('char', c.id); buildHero(); menu();
    });
    $('chars').appendChild(b);
  });
  $('mKids').textContent = 'V kapse: ' + desky(wallet) + '   ·   Nalezené děti: ' + found.size + ' / 9' + (store.get('tape', false) ? '   ·   Gejzova kazeta 1/8' : '');
  $('menu').hidden = false; $('over').hidden = true;
  if (!hero) buildHero();
  hero.position.set(0, 0, 0); hero.rotation.set(0, Math.PI, 0); hero.visible = true;
}
function startRun() {
  $('menu').hidden = true; $('over').hidden = true;
  if (TOUCH) { const de = document.documentElement; try { if (!document.fullscreenElement && de.requestFullscreen) de.requestFullscreen({ navigationUI: 'hide' }).catch(() => {}); } catch (e) {} }
  showRunUI(true);
  if (radio.paused) playTrack(track);
  newRun();
  const go = () => { started = true; toast(TOUCH ? 'Utíkej! Přejeď prstem nebo použij tlačítka dole.' : 'Utíkej! Šipky: uhni, nahoru skok, dolů skluz.'); };
  if (!store.get('intro', false)) {
    store.set('intro', true);
    dialog([
      ['mirek', 'Mirek', 'Fero! Gorila z MegaBeatu jde po tobě kvůli dluhu studia!'],
      ['fero', 'Báro Fero', 'A čo chce?'],
      ['mirek', 'Mirek', 'Studio. A tvůj klobouk.'],
      ['fero', 'Báro Fero', 'Klobouk nedám!'],
      ['jirka', 'Jirka', 'Tak utíkej. Cestou sbírej zlaté desky Gypsi Vibe a děti, ať jsou na focení všech devět.'],
    ], go);
  } else go();
}
$('play').addEventListener('click', startRun);
$('oAgain').addEventListener('click', startRun);
$('oMenu').addEventListener('click', menu);
$('oAd').addEventListener('click', () => {
  $('over').hidden = true; $('ad').hidden = false; let n = 3; $('adN').textContent = n;
  const iv = setInterval(() => { n--; $('adN').textContent = n; if (n <= 0) { clearInterval(iv); $('ad').hidden = true; revive(); } }, 1000);
});
function revive() {
  objs.filter((o) => o.z > -45 && o.type !== 'rec').forEach(removeObj);
  S.over = false; S.revived = true; S.inv = 2.5; S.stumble = 0; chaser.visible = false; S.y = 0; S.vy = 0; S.slide = 0;
  showRunUI(true);
  if (radio.paused) radio.play().catch(() => {});
  started = true; toast('Pokračuješ! Gorila je zase pozadu.');
}

// ---------- konec běhu ----------
function gameOver(reason) {
  if (S.over) return;
  S.over = true; started = false; S.shake = 0.6; buzz([60, 40, 120]); ping(140, 0.35, 'sawtooth', 0.1);
  const d = Math.floor(S.dist), best = store.get('best', 0);
  if (d > best) store.set('best', d);
  bank();
  chaser.visible = true; chaser.position.set(S.x, 0, 4.5); chaser.rotation.y = 0;
  $('padL').hidden = $('padR').hidden = true; $('pause').hidden = true;
  $('oTitle').textContent = reason;
  $('oDist').textContent = d + ' m';
  $('oLine').textContent = desky(S.recs) + (d > best ? '   ·   nový rekord!' : '   ·   rekord ' + Math.max(best, d) + ' m');
  const q = pick(QUOTES);
  $('oQuote').textContent = q[0] + ': „' + q[1] + '“';
  $('oAd').hidden = S.revived;
  setTimeout(() => { if (S && S.over) $('over').hidden = false; }, 800);
}
function bank() { if (!S) return; store.set('wallet', store.get('wallet', 0) + S.recs - (S.banked || 0)); S.banked = S.recs; const d = Math.floor(S.dist); if (d > store.get('best', 0)) store.set('best', d); }
function stumble() {
  S.shake = 0.35; buzz(50);
  if (S.inv > 0 || S.kara > 0) return;
  if (S.stumble > 0) { gameOver('Gorila z MegaBeatu tě chytila!'); return; }
  S.stumble = 5; chaser.visible = true; chaser.position.set(S.x, 0, 14); toast('Pozor, gorila z MegaBeatu je ti v patách!');
}

// ---------- ovládání ----------
const canAct = () => started && S && !S.over && !paused && !D;
function move(dir) {
  if (!canAct()) return;
  const nl = S.lane + dir; if (nl < 0 || nl > 2) { S.shake = 0.15; S.vx += dir * 6; buzz(20); return; }
  const side = objs.find((o) => !o.dead && o.lane === nl && o.type === 'block' && Math.abs(o.z) < o.len / 2 + 0.3);
  if (side && S.kara <= 0) { S.vx += dir * 8; stumble(); return; }
  S.lane = nl; buzz(8);
}
function jump() {
  if (!canAct() || S.kara > 0) return;
  if (S.y < 0.05) { S.vy = 10.8; S.slide = 0; S.air = true; ping(520, 0.07, 'sine', 0.05); }
  else S.jumpBuf = 0.18;
}
function slide() {
  if (!canAct() || S.kara > 0) return;
  if (S.y > 0.05) S.vy = -22;
  S.slide = 0.8; S.jumpBuf = 0;
}
const ACT = { left: () => move(-1), right: () => move(1), jump, slide };
addEventListener('keydown', (e) => {
  if (D && (e.code === 'Space' || e.code === 'Enter')) { nextLine(); e.preventDefault(); return; }
  if (e.code === 'KeyP' || e.code === 'Escape') { if (paused) setPause(false); else setPause(true); e.preventDefault(); return; }
  if (!started) { if ((e.code === 'Enter' || e.code === 'Space') && !$('menu').hidden) startRun(); return; }
  if (keys[e.code]) return; keys[e.code] = true;
  if (e.code === 'ArrowLeft' || e.code === 'KeyA') ACT.left();
  if (e.code === 'ArrowRight' || e.code === 'KeyD') ACT.right();
  if (e.code === 'ArrowUp' || e.code === 'KeyW' || e.code === 'Space') ACT.jump();
  if (e.code === 'ArrowDown' || e.code === 'KeyS') ACT.slide();
  e.preventDefault();
});
addEventListener('keyup', (e) => { keys[e.code] = false; });
document.querySelectorAll('.pad button').forEach((b) => {
  b.addEventListener('pointerdown', (e) => { e.preventDefault(); e.stopPropagation(); ACT[b.dataset.k](); b.classList.add('on'); setTimeout(() => b.classList.remove('on'), 140); });
  b.addEventListener('contextmenu', (e) => e.preventDefault());
});
const swipes = new Map();
canvas.addEventListener('pointerdown', (e) => { if (D) { nextLine(); return; } swipes.set(e.pointerId, { x: e.clientX, y: e.clientY, done: false }); });
canvas.addEventListener('pointermove', (e) => {
  const sw = swipes.get(e.pointerId); if (!sw || sw.done) return;
  const dx = e.clientX - sw.x, dy = e.clientY - sw.y;
  if (Math.max(Math.abs(dx), Math.abs(dy)) < 22) return;
  sw.done = true;
  if (Math.abs(dx) > Math.abs(dy)) ACT[dx > 0 ? 'right' : 'left'](); else ACT[dy < 0 ? 'jump' : 'slide']();
});
const swEnd = (e) => { const sw = swipes.get(e.pointerId); swipes.delete(e.pointerId); if (sw && !sw.done && !TOUCH && e.pointerType === 'mouse') jump(); };
canvas.addEventListener('pointerup', swEnd); canvas.addEventListener('pointercancel', (e) => swipes.delete(e.pointerId));
document.addEventListener('contextmenu', (e) => e.preventDefault());
document.addEventListener('visibilitychange', () => { if (document.hidden) { if (canAct()) setPause(true); radio.pause(); } });

// ---------- herní smyčka ----------
function scrollWorld(dz) {
  roadT.offset.y += dz / (ROAD_LEN / ROAD_REP); walkT.offset.y += dz / 3;
  for (const h of scenery) {
    h.g.position.z += dz;
    if (h.g.position.z > 18) { h.g.position.z -= SPAN; dressHouse(h); }
    else if (h.g.position.z < 18 - SPAN) { h.g.position.z += SPAN; dressHouse(h); }
  }
}
function update(dt) {
  S.t += dt;
  S.speed = Math.min(30, 14 + S.t * 0.17) * (S.kara > 0 ? 1.35 : 1);
  const dz = S.speed * dt; S.dist += dz;
  scrollWorld(dz);
  ['kara', 'magnet', 'dbl', 'inv', 'stumble', 'slide', 'jumpBuf'].forEach((k) => { if (S[k] > 0) S[k] = Math.max(0, S[k] - dt); });
  if (S.kara === 0 && heroKara.visible) { heroKara.visible = false; hero.visible = true; S.inv = 1.5; burst(S.x, 1, 0, 10, 'dust'); toast('Kára dojela. Zase po svých!'); }

  // plynulý přesun mezi pruhy (kriticky tlumená pružina)
  const K = 300, C = 2 * Math.sqrt(K), steps = dt > 0.02 ? 2 : 1, h = dt / steps;
  for (let i = 0; i < steps; i++) { S.vx += (K * (LANES[S.lane] - S.x) - C * S.vx) * h; S.x += S.vx * h; }
  // skok s rychlejším pádem
  if (S.y > 0 || S.vy > 0) {
    S.vy -= (S.vy > 0 ? 28 : 36) * dt; S.y += S.vy * dt;
    if (S.y <= 0) { S.y = 0; S.vy = 0; if (S.air) { S.air = false; burst(S.x, 0.15, 0.2, 6, 'dust'); if (S.jumpBuf > 0) { S.jumpBuf = 0; jump(); } } }
  }
  if (S.kara <= 0) {
    hero.position.set(S.x, S.y, 0);
    pose(hero, S.slide > 0 ? 'slide' : S.y > 0.05 ? 'jump' : 'run', dt, S.speed);
    hero.rotation.z = -S.vx * 0.035; hero.rotation.y = -S.vx * 0.05;
    hero.visible = S.inv > 0 ? Math.floor(S.t * 12) % 2 === 0 : true;
    S.dustT -= dt; if (S.dustT <= 0 && S.y === 0 && S.slide <= 0) { S.dustT = 0.16; burst(S.x, 0.12, 0.3, 1, 'dust'); }
    if (S.slide > 0 && S.dustT <= 0.08) burst(S.x, 0.15, 0.4, 1, 'dust');
  } else {
    heroKara.position.set(S.x, 0, 0); heroKara.rotation.z = -S.vx * 0.02; heroKara.rotation.y = -S.vx * 0.03;
    heroKara.userData.wheels.forEach((w) => (w.rotation.x -= dz / 0.42));
    karaGlow.material.opacity = 0.25 + Math.sin(S.t * 10) * 0.1;
  }
  // pronásledovatel
  if (chaser.visible) {
    const target = S.stumble > 0 ? 3.2 : 20;
    chaser.position.x += (S.x - chaser.position.x) * dt * 4; chaser.position.z += (target - chaser.position.z) * dt * 1.6;
    pose(chaser, 'run', dt, S.speed); if (chaser.position.z > 18) chaser.visible = false;
  }

  // generování
  nextRow -= dz;
  if (nextRow <= 0) { const extra = spawnRow(SPAWN_Z); nextRow = 15 + Math.random() * 8 + extra * 0.6 - Math.min(5, S.t * 0.03); }
  nextPower -= dz;
  if (nextPower <= 0) { place(mkPower(Math.floor(Math.random() * 3), pick(['kara', 'housle', 'mobil'])), SPAWN_Z - 4); nextPower = 260 + Math.random() * 200; }
  if (found.size < 9) { nextKid -= dz; if (nextKid <= 0) { const idx = [...Array(9).keys()].find((i) => !found.has(i)); place(mkKid(Math.floor(Math.random() * 3), idx), SPAWN_Z - 2); nextKid = 330 + Math.random() * 120; } }
  if (tapeAt > 0 && S.dist > tapeAt) { tapeAt = 0; place(mkTape(Math.floor(Math.random() * 3)), SPAWN_Z - 3); }

  // objekty a srážky
  const top = S.y + (S.slide > 0 ? 0.95 : 2.15);
  const blink = Math.sin(S.t * 9) > 0; warnM.color.setHex(blink ? 0xffb347 : 0x7a3a10);
  for (const o of objs) {
    if (o.dead) continue;
    if (o.type === 'flying') {
      o.life += dt; o.z += dz * 0.4; o.g.position.z = o.z; o.g.position.x += o.fv.x * dt; o.g.position.y += o.fv.y * dt; o.fv.y -= 26 * dt;
      o.g.rotation.x += o.fv.r * dt; o.g.rotation.z += o.fv.r * 0.6 * dt;
      if (o.life > 1.4) removeObj(o);
      continue;
    }
    o.z += dz + (o.v || 0) * dt; o.g.position.z = o.z;
    if (o.v && o.g.userData.wheels) o.g.userData.wheels.forEach((w) => (w.rotation.x += (dz + o.v * dt) / 0.42));
    if (o.type === 'rec') {
      o.g.rotation.y += dt * 3.2; o.g.position.y = o.y + Math.sin(S.t * 4 + o.z * 0.3) * 0.08;
      if (S.magnet > 0 && o.z > -20 && o.z < 1) { o.mag = true; }
      if (o.mag) { const k = Math.min(1, dt * 12); o.g.position.x += (S.x - o.g.position.x) * k; o.y += (S.y + 1.1 - o.y) * k; o.z += (0 - o.z) * k; o.g.position.z = o.z; }
    } else if (o.type === 'power' || o.type === 'tape') { o.g.userData.spin.rotation.y += dt * 2.5; o.g.position.y = o.y + Math.sin(S.t * 3) * 0.12; }
    else if (o.type === 'kid') pose(o.g.userData.kid, 'wave', dt);
    else if (o.type === 'high') o.g.userData.cloth.forEach((c, i) => (c.rotation.x = Math.sin(S.t * 3 + i * 1.3) * 0.25));
    if (o.z > KILL_Z) { removeObj(o); continue; }
    const near = Math.abs(o.z) < o.len / 2 + 0.45;
    if (!near) continue;
    const px = o.type === 'rec' ? o.g.position.x : LANES[o.lane];
    const inLane = Math.abs(px - S.x) < (o.type === 'rec' ? 1.0 : 1.15);
    if (!inLane) continue;
    if (o.type === 'rec') {
      if (o.mag || Math.abs(o.g.position.y - (S.y + 1.1)) < 1.35) {
        removeObj(o); S.recs += S.dbl > 0 ? 2 : 1; burst(o.g.position.x, o.g.position.y, o.z, 5, 'spark');
        ping(880 + (S.recs % 8) * 60, 0.06, 'triangle', 0.035);
      }
      continue;
    }
    if (o.type === 'power') { removeObj(o); burst(px, 1.3, 0, 14, 'spark'); power(o.kind); continue; }
    if (o.type === 'kid') { removeObj(o); burst(px, 1, 0, 14, 'spark'); found.add(o.idx); store.set('kids', [...found]); ping(660, 0.12); ping(990, 0.2); card(KIDS[o.idx][0] + ' je doma! (' + found.size + '/9)', '„' + KIDS[o.idx][2] + '“'); if (found.size === 9) setTimeout(() => card('Všech devět doma!', 'Fero: „Devět… deset? Toho neznám. Ale neslibuju nic.“'), 3400); continue; }
    if (o.type === 'tape') { removeObj(o); burst(px, 1.3, 0, 16, 'spark'); store.set('tape', true); card('Gejzova zlatá kazeta (1 z 8)', 'Děda Gejza: „To je moje kazeta z roku 1974! Zbytek písně je rozházený po světě… Ale o tom jindy.“'); continue; }
    if (S.inv > 0) continue;
    if (S.kara > 0) { smash(o); continue; }
    if (o.type === 'low' && S.y < 1.0) { gameOver('Bum! Plotek byl rychlejší.'); return; }
    if (o.type === 'high' && top > 1.2) { gameOver('Zamotal ses do prádla!'); return; }
    if (o.type === 'block') { gameOver(o.train ? 'Vlak nebere stopaře!' : 'Auto nedalo přednost!'); return; }
  }
  for (let i = objs.length - 1; i >= 0; i--) if (objs[i].dead) objs.splice(i, 1);

  // čáry rychlosti
  const lo = Math.min(0.5, Math.max(0, (S.speed - 19) / 14)) + (S.kara > 0 ? 0.35 : 0);
  lineM.opacity = lo;
  for (const m of lines) { m.position.z += dz * 1.7; if (m.position.z > 8) { m.position.z = rnd(-45, -30); m.position.x = (Math.random() < 0.5 ? -1 : 1) * rnd(1.6, 6); } }

  // kamera
  const portrait = innerWidth < innerHeight;
  const fov = (portrait ? 80 : 60) + (S.speed - 14) * 0.45;
  if (Math.abs(camera.fov - fov) > 0.05) { camera.fov += (fov - camera.fov) * Math.min(1, dt * 3); camera.updateProjectionMatrix(); }
  const cx = S.x * 0.6, cy = 3.5 + S.y * 0.4 - (S.slide > 0 ? 0.5 : 0);
  camera.position.x += (cx - camera.position.x) * Math.min(1, dt * 7);
  camera.position.y += (cy - camera.position.y) * Math.min(1, dt * 5);
  camera.position.z = 6.1;
  camera.lookAt(cx, 1.3 + S.y * 0.2, -8);
  hud();
}
function smash(o) {
  o.type = 'flying'; o.v = 0; o.life = 0; o.fv = { x: (o.g.position.x >= S.x ? 1 : -1) * rnd(6, 12), y: rnd(7, 10), r: rnd(-8, 8) };
  burst(o.g.position.x, 1, o.z, 12, 'spark'); S.shake = 0.25; buzz(30); ping(200, 0.15, 'square', 0.05);
}
function power(kind) {
  ping(700, 0.1); ping(1050, 0.18);
  if (kind === 'kara') { S.kara = 7; heroKara.visible = true; hero.visible = false; S.y = 0; S.vy = 0; S.slide = 0; toast('Ferova kára! Nic tě nezastaví.'); if (radio.src.indexOf('lokes') < 0) playTrack(0); }
  if (kind === 'housle') { S.magnet = 10; toast('Mirkovy housle: desky letí za muzikou!'); }
  if (kind === 'mobil') { S.dbl = 10; toast('Ricův mobil: virál! Desky 2×.'); }
}
function updateFx(dt) {
  const dz = S && started && !S.over ? S.speed * dt : 0;
  for (const p of parts) {
    if (p.life <= 0) continue;
    p.life -= dt; if (p.life <= 0) { p.m.visible = false; continue; }
    p.v.y -= p.g * dt; p.m.position.addScaledVector(p.v, dt); if (p.world) p.m.position.z += dz;
    const s = p.life / p.max; p.m.scale.setScalar(p.world ? 1.6 - s : s); p.m.rotation.x += dt * 5;
  }
  for (const c of clouds) { c.position.x += c.userData.v * dt; if (c.position.x > 110) c.position.x = -110; }
}

function resize() {
  const w = innerWidth, h = innerHeight; renderer.setSize(w, h, false); camera.aspect = w / h;
  camera.fov = w < h ? 80 : 60; camera.updateProjectionMatrix();
}
addEventListener('resize', resize);
let last = performance.now(), mt = 0, tuned = false, fpsAcc = 0, fpsN = 0;
function tune(dt) {
  if (tuned || !started) return;
  fpsAcc += dt; fpsN++;
  if (fpsAcc > 4) {
    tuned = true;
    const fps = fpsN / fpsAcc;
    if (fps < 40) { pixelRatio = 1; renderer.setPixelRatio(1); sun.castShadow = false; resize(); }
  }
}
function loop(now) {
  const dt = Math.min(0.05, (now - last) / 1000); last = now;
  if (!paused) {
    if (started && S && !S.over && !D) { update(dt); tune(dt); }
    else if (!S) { // menu: postava běží proti kameře, ulice ubíhá
      mt += dt; if (hero) { pose(hero, 'run', dt, 8); hero.position.set(0, 0, 0); hero.rotation.set(0, Math.PI, 0); }
      const portrait = innerWidth < innerHeight;
      camera.position.set(Math.sin(mt * 0.3) * 1.6 + (portrait ? 0 : 1.2), 2.0, portrait ? 6.4 : 5.0);
      camera.lookAt(portrait ? 0 : -1.6, portrait ? 0.6 : 1.3, 0);
      scrollWorld(-dt * 9);
    } else if (S && S.over) {
      if (chaser.visible) { pose(chaser, 'run', dt * 0.5, 5); chaser.position.z += (1.6 - chaser.position.z) * dt * 3; }
      if (hero && hero.visible) pose(hero, 'idle', dt);
    }
    if (S && S.shake > 0) {
      S.shake = Math.max(0, S.shake - dt); const a = S.shake * 0.5;
      camera.position.x += rnd(-a, a); camera.position.y += rnd(-a, a);
    }
    updateFx(dt);
    renderer.render(scene, camera);
  }
  requestAnimationFrame(loop);
}
const fontsReady = document.fonts && document.fonts.load ? Promise.race([Promise.all([document.fonts.load('800 20px Rubik'), document.fonts.load('500 20px Rubik')]), new Promise((r) => setTimeout(r, 2500))]).catch(() => {}) : Promise.resolve();
fontsReady.then(() => {
  try {
    recTop.userData.redraw(); SIGNS.forEach((m) => m.map.userData.redraw());
    resize(); menu(); $('load').remove();
    if (TOUCH) $('ctl').innerHTML = 'Přejeď prstem doleva nebo doprava = uhni. Nahoru = skok, dolů = skluz.<br>Nebo použij velká tlačítka dole: vlevo ◀ ▶, vpravo skok a skluz.';
    requestAnimationFrame(loop);
  } catch (err) { const l = $('loadst'); if (l) l.textContent = 'Chyba: ' + err.message; throw err; }
});
window.baroDrom = { get S() { return S; }, objs, startRun, power, found, setPause, get paused() { return paused; } };
}

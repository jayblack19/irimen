// Baro Drom – běžecká 3D hra ze světa „Šéfové z Gypsi Vibe“ (hratelná ukázka)
// three.js. Jeden kód pro prohlížeč i Android (Capacitor).
{
const $ = (id) => document.getElementById(id);
const LANES = [-2.5, 0, 2.5];
const SPAWN_Z = -115, KILL_Z = 14;
const store = {
  get(k, d) { try { const v = localStorage.getItem('baroDrom.' + k); return v === null ? d : JSON.parse(v); } catch (e) { return d; } },
  set(k, v) { try { localStorage.setItem('baroDrom.' + k, JSON.stringify(v)); } catch (e) {} },
};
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
const CHARS = [
  { id: 'fero', name: 'Báro Fero', price: 0, o: { shirt: 0x2a1f1a, vest: 0xc9a227, hat: true, mustache: true, chain: true, curly: true, wide: 1.3, belly: true } },
  { id: 'bengory', name: 'Bengory', price: 300, o: { shirt: 0xc0392b, inner: 0xff6fa8, pants: 0x1a1a2a, longHair: true, hairColor: 0x2a1410, pinkShades: true, female: true } },
  { id: 'rico', name: 'Rico', price: 600, o: { shirt: 0x111111, beard: true, shades: true, chain: true, phone: true } },
  { id: 'mirek', name: 'Mirek', price: 1000, o: { shirt: 0x1f2f5c, beard: true, headphones: true } },
];
const QUOTES = [
  ['Báro Fero', 'Dykh, aká rýchla ulica! Ja som ju vôbec nevidel.'],
  ['Mirek', 'Fero, ty běžíš jak čardáš. Nejdřív pomalu a pak do zdi.'],
  ['Bengory', 'Sebevědomí na stadion, rozhled na zastávku autobusu.'],
  ['Rico', 'Pád natočený. Milion views. Minimálně.'],
  ['Jirka', 'Dal bych tomu aktualizaci, ale na tohle patch není.'],
  ['Verka', 'Mirek umí na housle, Jirka na počítač. Ty umíš do plotu.'],
];

// ---------- renderer ----------
const canvas = $('gl');
const renderer = new THREE.WebGLRenderer({ canvas, antialias: true });
renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 1.5));
renderer.shadowMap.enabled = true;
renderer.shadowMap.type = THREE.PCFSoftShadowMap;
renderer.outputEncoding = THREE.sRGBEncoding;
const scene = new THREE.Scene();
const camera = new THREE.PerspectiveCamera(62, 1, 0.1, 300);
scene.add(new THREE.HemisphereLight(0xffe2c0, 0x4a4a40, 0.8));
const sun = new THREE.DirectionalLight(0xffd2a0, 1.1);
sun.position.set(8, 20, 6); sun.castShadow = true; sun.shadow.mapSize.set(1024, 1024);
Object.assign(sun.shadow.camera, { left: -14, right: 14, top: 20, bottom: -20, near: 1, far: 60 });
sun.shadow.bias = -0.001; sun.target.position.set(0, 0, -6);
scene.add(sun, sun.target);

function tex(w, h, draw, rep) {
  const c = document.createElement('canvas'); c.width = w; c.height = h; draw(c.getContext('2d'), w, h);
  const t = new THREE.CanvasTexture(c); t.encoding = THREE.sRGBEncoding; t.anisotropy = 4;
  if (rep) t.wrapS = t.wrapT = THREE.RepeatWrapping; return t;
}
scene.background = tex(2, 256, (g) => { const gr = g.createLinearGradient(0, 0, 0, 256); gr.addColorStop(0, '#2f5e9e'); gr.addColorStop(0.55, '#e59a7a'); gr.addColorStop(1, '#f6cf9e'); g.fillStyle = gr; g.fillRect(0, 0, 2, 256); });
scene.fog = new THREE.Fog(0xf0c39a, 45, 112);
const mat = (color, o = {}) => new THREE.MeshLambertMaterial({ color, ...o });
const std = (color, o = {}) => new THREE.MeshStandardMaterial({ color, roughness: 0.55, metalness: 0.1, ...o });
const add = (parent, geo, m, x, y, z, shadow = true) => { const p = new THREE.Mesh(geo, m); p.position.set(x, y, z); p.castShadow = shadow; p.receiveShadow = true; parent.add(p); return p; };

// ---------- ulice (posouvá se texturou) ----------
const roadT = tex(192, 256, (g) => {
  g.fillStyle = '#3b3b42'; g.fillRect(0, 0, 192, 256);
  for (let i = 0; i < 500; i++) { g.fillStyle = `rgba(255,255,255,${Math.random() * 0.06})`; g.fillRect(Math.random() * 192, Math.random() * 256, 2, 2); }
  g.fillStyle = '#f2f2f2'; [64, 128].forEach((x) => { g.fillRect(x - 2, 10, 4, 100); g.fillRect(x - 2, 138, 4, 100); });
}, true);
roadT.repeat.set(1, 12);
const walkT = tex(64, 64, (g) => { g.fillStyle = '#c9c1b3'; g.fillRect(0, 0, 64, 64); g.strokeStyle = '#a89f90'; g.lineWidth = 2; g.strokeRect(0, 0, 32, 32); g.strokeRect(32, 32, 32, 32); g.strokeRect(32, 0, 32, 32); g.strokeRect(0, 32, 32, 32); }, true);
walkT.repeat.set(2, 60);
const road = new THREE.Mesh(new THREE.PlaneGeometry(7.5, 200), mat(0xffffff, { map: roadT })); road.rotation.x = -Math.PI / 2; road.position.set(0, 0, -80); road.receiveShadow = true; scene.add(road);
[-1, 1].forEach((s) => {
  const w = new THREE.Mesh(new THREE.PlaneGeometry(4, 200), mat(0xffffff, { map: walkT })); w.rotation.x = -Math.PI / 2; w.position.set(s * 5.75, 0.12, -80); w.receiveShadow = true; scene.add(w);
  const curb = new THREE.Mesh(new THREE.BoxGeometry(0.3, 0.24, 200), mat(0x9a9488)); curb.position.set(s * 3.85, 0.06, -80); scene.add(curb);
  const grass = new THREE.Mesh(new THREE.PlaneGeometry(60, 200), mat(0x4f8a3e)); grass.rotation.x = -Math.PI / 2; grass.position.set(s * 37.7, 0.01, -80); scene.add(grass);
});

// domy kolem ulice (recyklují se)
const winTex = (wall, win) => { const t = tex(64, 64, (g) => { g.fillStyle = wall; g.fillRect(0, 0, 64, 64); g.fillStyle = win; g.fillRect(12, 12, 16, 22); g.fillRect(36, 12, 16, 22); g.fillStyle = 'rgba(0,0,0,.25)'; g.fillRect(12, 34, 16, 3); g.fillRect(36, 34, 16, 3); }, true); t.repeat.set(2, 3); return t; };
const HOUSE_M = [['#e8d2a8', '#7fb8e8'], ['#d9b99b', '#9fd3ff'], ['#c9d6df', '#f4e1a0'], ['#efe0c0', '#7fb8e8'], ['#d8a48f', '#ffe9a8'], ['#3b2a4a', '#f4c54a'], ['#b8c9a8', '#9fd3ff']].map(([a, b]) => mat(0xffffff, { map: winTex(a, b) }));
const ROOF_M = [0xa0442c, 0x8a3a3a, 0x6d5d4b, 0x7a6a8a, 0xb0603a, 0x5a6a7a].map((c) => mat(c, { flatShading: true }));
const signTex = (text, bg, fg) => tex(512, 128, (g) => { g.fillStyle = bg; g.fillRect(0, 0, 512, 128); g.strokeStyle = fg; g.lineWidth = 8; g.strokeRect(6, 6, 500, 116); g.fillStyle = fg; g.font = '800 58px Rubik, sans-serif'; g.textAlign = 'center'; g.textBaseline = 'middle'; g.fillText(text, 256, 68); });
const SIGNS = [['STUDIO GYPSI VIBE', '#140d16', '#f4c54a'], ['TRH', '#d0302f', '#ffffff'], ['KLUB NOC', '#1d1d2b', '#ff4fa3'], ['MegaBeat Records', '#0e1a2e', '#7fd3ff'], ['FERŮV DŮM', '#7a1530', '#f4c54a'], ['NÁDRAŽÍ', '#5b4636', '#ffffff'], ['RÁDIO GYPSI VIBE', '#7a1530', '#ffffff']].map(([t, b, f]) => new THREE.MeshBasicMaterial({ map: signTex(t, b, f), side: THREE.DoubleSide }));
const unitBox = new THREE.BoxGeometry(1, 1, 1), roofGeo = (() => { const sh = new THREE.Shape(); sh.moveTo(-0.5, 0); sh.lineTo(0.5, 0); sh.lineTo(0, 1); sh.lineTo(-0.5, 0); const g = new THREE.ExtrudeGeometry(sh, { depth: 1, bevelEnabled: false }); g.translate(0, 0, -0.5); return g; })();
const trunkM = mat(0x6b4a2a), leafM = mat(0x3d8a48, { flatShading: true }), poleM = mat(0x2a2a2a), lampM = new THREE.MeshBasicMaterial({ color: 0xffe9a8 });
const SPAN = 26 * 7;
const scenery = [];
let sseed = 5; const srnd = () => (sseed = sseed * 16807 % 2147483647) / 2147483647;
function dressHouse(h) {
  const w = 5 + srnd() * 2, d = 6, ht = 4 + Math.floor(srnd() * 4) * 2.2;
  h.body.scale.set(w, ht, d); h.body.position.y = ht / 2; h.body.material = HOUSE_M[Math.floor(srnd() * HOUSE_M.length)];
  const pitched = srnd() < 0.55;
  h.roof.visible = pitched; h.flat.visible = !pitched;
  h.roof.scale.set(w + 0.4, 2.2, d + 0.4); h.roof.position.y = ht; h.roof.material = ROOF_M[Math.floor(srnd() * ROOF_M.length)];
  h.flat.scale.set(w + 0.4, 0.4, d + 0.4); h.flat.position.y = ht + 0.2;
  h.sign.position.x = -h.s * (w / 2 + 0.03); const sg = srnd() < 0.3; h.sign.visible = sg; if (sg) { h.sign.material = SIGNS[Math.floor(srnd() * SIGNS.length)]; h.sign.position.y = Math.min(ht - 1, 4.2); }
  h.tree.visible = srnd() < 0.5;
}
for (let i = 0; i < 26; i++) for (const s of [-1, 1]) {
  const g = new THREE.Group();
  const body = add(g, unitBox, HOUSE_M[0], 0, 0, 0);
  const roof = add(g, roofGeo, ROOF_M[0], 0, 0, 0);
  const flat = add(g, unitBox, mat(0x4a3a3a), 0, 0, 0);
  const sign = new THREE.Mesh(new THREE.PlaneGeometry(6, 1.5), SIGNS[0]); sign.position.set(-s * 3.02, 4, 0); sign.rotation.y = -s * Math.PI / 2; g.add(sign);
  const tree = new THREE.Group(); add(tree, unitBox, trunkM, 0, 1.1, 0).scale.set(0.4, 2.2, 0.4);
  add(tree, new THREE.IcosahedronGeometry(1.5, 0), leafM, 0, 3, 0); add(tree, new THREE.IcosahedronGeometry(1.05, 0), leafM, 0.4, 4, 0.3);
  tree.position.set(-s * 4.2, 0, 3); g.add(tree);
  const lamp = new THREE.Group(); add(lamp, unitBox, poleM, 0, 2.5, 0).scale.set(0.16, 5, 0.16); add(lamp, new THREE.SphereGeometry(0.3, 8, 6), lampM, 0, 5.1, 0, false);
  lamp.position.set(-s * 4.4, 0, -2); g.add(lamp);
  g.position.set(s * 11, 0, -i * 7 + 8);
  const h = { g, body, roof, flat, sign, tree, s }; dressHouse(h); scene.add(g); scenery.push(h);
}

// ---------- postavy ----------
function person(o) {
  const g = new THREE.Group(), w = o.wide || 1;
  const skin = mat(o.skin || 0xb9784a), shirt = mat(o.shirt), pants = mat(o.pants || 0x22222a), dark = mat(0x16110e);
  const p = (geo, m, x, y, z, parent = g) => add(parent, geo, m, x, y, z);
  const hip = (side) => { const h = new THREE.Group(); h.position.set(side * 0.16 * w, 0.95, 0); g.add(h); p(new THREE.BoxGeometry(0.21 * w, 0.95, 0.24), pants, 0, -0.47, 0, h); p(new THREE.BoxGeometry(0.23 * w, 0.12, 0.34), dark, 0, -0.95, 0.05, h); return h; };
  const legL = hip(-1), legR = hip(1);
  const body = p(new THREE.CylinderGeometry(0.3 * w * (o.female ? 0.85 : 1), 0.25 * w, 0.85, 10), shirt, 0, 1.38, 0); body.scale.z = o.belly ? 1.15 : 0.75;
  if (o.inner) { const i = p(new THREE.BoxGeometry(0.3, 0.5, 0.05), mat(o.inner), 0, 1.45, 0.2); i.castShadow = false; }
  if (o.vest) { const v = p(new THREE.CylinderGeometry(0.31 * w, 0.26 * w, 0.8, 10, 1, true, -2.2, 4.4), mat(o.vest, { side: THREE.DoubleSide }), 0, 1.38, 0); v.scale.z = body.scale.z * 1.04; }
  if (o.chain) { const c = p(new THREE.TorusGeometry(0.16 * w, 0.025, 6, 16), std(0xf4c54a, { metalness: 0.8, roughness: 0.3 }), 0, 1.66, 0.16); c.rotation.x = 1.1; }
  const arm = (side) => { const a = new THREE.Group(); a.position.set(side * 0.35 * w * (o.female ? 0.88 : 1), 1.75, 0); g.add(a); p(new THREE.BoxGeometry(0.16 * w, 0.75, 0.18), shirt, 0, -0.36, 0, a); p(new THREE.SphereGeometry(0.1 * w, 8, 6), skin, 0, -0.78, 0, a); return a; };
  const armL = arm(-1), armR = arm(1);
  const head = p(new THREE.SphereGeometry(0.24, 14, 10), skin, 0, 2.05, 0); head.scale.set(1, 1.1, 1);
  p(new THREE.SphereGeometry(0.035, 6, 4), dark, -0.08, 2.09, -0.22); p(new THREE.SphereGeometry(0.035, 6, 4), dark, 0.08, 2.09, -0.22);
  const hairM = mat(o.hairColor || 0x1b1410);
  if (o.hair !== false) { const hr = p(new THREE.SphereGeometry(0.255, 14, 8, 0, Math.PI * 2, 0, Math.PI * (o.curly || o.longHair ? 0.6 : 0.45)), hairM, 0, 2.08, 0.02); hr.scale.set(1.03, 1.12, 1.05); }
  if (o.longHair) { const lh = p(new THREE.BoxGeometry(0.5, 0.75, 0.2), hairM, 0, 1.78, 0.2); lh.rotation.x = -0.1; }
  if (o.beard) { const b = p(new THREE.SphereGeometry(0.22, 12, 8, 0, Math.PI * 2, Math.PI * 0.55, Math.PI * 0.45), hairM, 0, 2.03, -0.03); b.scale.set(1.04, 1.1, 1.06); }
  if (o.mustache) { p(new THREE.BoxGeometry(0.3, 0.07, 0.06), dark, 0, 1.96, -0.23); p(new THREE.BoxGeometry(0.06, 0.13, 0.05), dark, -0.15, 1.91, -0.22); p(new THREE.BoxGeometry(0.06, 0.13, 0.05), dark, 0.15, 1.91, -0.22); }
  if (o.hat) { p(new THREE.CylinderGeometry(0.42, 0.42, 0.04, 20), dark, 0, 2.28, 0); p(new THREE.CylinderGeometry(0.22, 0.25, 0.28, 16), dark, 0, 2.42, 0); p(new THREE.CylinderGeometry(0.255, 0.255, 0.06, 16), mat(0x5a3a22), 0, 2.32, 0); }
  if (o.shades) p(new THREE.BoxGeometry(0.3, 0.08, 0.04), mat(0x050505), 0, 2.1, -0.23);
  if (o.pinkShades) { const s = p(new THREE.BoxGeometry(0.32, 0.07, 0.05), mat(0xff6fa8), 0, 2.27, -0.12); s.rotation.x = -0.4; }
  if (o.headphones) { const h = p(new THREE.TorusGeometry(0.19, 0.04, 6, 16), mat(0x9a9aa0), 0, 1.78, -0.02); h.rotation.x = Math.PI / 2; }
  if (o.phone) p(new THREE.BoxGeometry(0.1, 0.18, 0.02), mat(0x111111), 0, -0.85, -0.1, armR);
  g.userData = { legL, legR, armL, armR, ph: 0 };
  return g;
}
function runAnim(pp, dt, speed) {
  const u = pp.userData; u.ph += dt * (6 + speed * 0.25);
  const a = Math.sin(u.ph) * 0.9;
  u.legL.rotation.x = a; u.legR.rotation.x = -a; u.armL.rotation.x = -a * 0.9; u.armR.rotation.x = a * 0.9;
}
function makeCar(color, o = {}) {
  const g = new THREE.Group(), bm = std(color, { metalness: 0.5, roughness: 0.35 }), glass = std(0x7fb8e8, { metalness: 0.2, roughness: 0.1 });
  const L = o.long ? 5.4 : 4.4, W = 2.05;
  add(g, new THREE.BoxGeometry(W, 0.65, L), bm, 0, 0.62, 0);
  if (o.convertible) { const ws = add(g, new THREE.BoxGeometry(W * 0.86, 0.5, 0.06), glass, 0, 1.15, -L * 0.18); ws.rotation.x = -0.4; add(g, new THREE.BoxGeometry(W * 0.8, 0.5, 0.9), mat(0xe8dcc0), 0, 1.0, L * 0.12); }
  else { add(g, new THREE.BoxGeometry(W * 0.86, 0.55, L * 0.42), glass, 0, 1.18, 0.1); add(g, new THREE.BoxGeometry(W * 0.88, 0.08, L * 0.44), bm, 0, 1.48, 0.1); }
  if (o.trim) add(g, new THREE.BoxGeometry(W + 0.02, 0.08, L * 0.9), std(o.trim, { metalness: 0.9, roughness: 0.2 }), 0, 0.75, 0);
  const wg = new THREE.CylinderGeometry(0.42, 0.42, 0.32, 14), wm = mat(0x111111), rim = std(o.rim || 0xcfcfcf, { metalness: 0.9, roughness: 0.2 });
  [[-1, -1], [1, -1], [-1, 1], [1, 1]].forEach(([sx, sz]) => { add(g, wg, wm, sx * W / 2, 0.42, sz * L * 0.32).rotation.z = Math.PI / 2; add(g, new THREE.CylinderGeometry(0.22, 0.22, 0.34, 10), rim, sx * W / 2, 0.42, sz * L * 0.32).rotation.z = Math.PI / 2; });
  const hl = new THREE.MeshBasicMaterial({ color: 0xfff3b0 }), tl = new THREE.MeshBasicMaterial({ color: 0xd0302f });
  add(g, new THREE.BoxGeometry(0.35, 0.18, 0.05), hl, -0.65, 0.68, -L / 2, false); add(g, new THREE.BoxGeometry(0.35, 0.18, 0.05), hl, 0.65, 0.68, -L / 2, false);
  add(g, new THREE.BoxGeometry(0.35, 0.15, 0.05), tl, -0.65, 0.68, L / 2, false); add(g, new THREE.BoxGeometry(0.35, 0.15, 0.05), tl, 0.65, 0.68, L / 2, false);
  return g;
}

// ---------- objekty na trati ----------
const coinGeo = new THREE.CylinderGeometry(0.38, 0.38, 0.09, 18), coinM = std(0xf4c54a, { metalness: 0.85, roughness: 0.25, emissive: 0x4a3000 });
const stripeT = tex(64, 16, (g) => { for (let i = 0; i < 8; i++) { g.fillStyle = i % 2 ? '#fff' : '#d0302f'; g.fillRect(i * 8, 0, 8, 16); } }, true);
const stripeM = mat(0xffffff, { map: stripeT });
const CLOTH = [0xff6fa8, 0x2e86de, 0xf4c54a, 0xffffff, 0x27ae60, 0xd0302f].map((c) => mat(c, { side: THREE.DoubleSide }));
const CAR_COL = [0x3d6fb6, 0xd9d9d9, 0x2f8f6b, 0xc96a1b, 0x4b4b55, 0x0e1a2e];
const objs = [];

function mkBarrier(lane) {
  const g = new THREE.Group();
  add(g, new THREE.BoxGeometry(2.2, 0.35, 0.18), stripeM, 0, 0.85, 0); add(g, new THREE.BoxGeometry(2.2, 0.35, 0.18), stripeM, 0, 0.35, 0);
  add(g, new THREE.BoxGeometry(0.14, 1.05, 0.3), mat(0x333333), -1, 0.52, 0); add(g, new THREE.BoxGeometry(0.14, 1.05, 0.3), mat(0x333333), 1, 0.52, 0);
  return { g, lane, type: 'low', len: 0.6 };
}
function mkLaundry(lane) {
  const g = new THREE.Group();
  add(g, new THREE.BoxGeometry(0.12, 2.6, 0.12), mat(0x5a3a22), -1.15, 1.3, 0); add(g, new THREE.BoxGeometry(0.12, 2.6, 0.12), mat(0x5a3a22), 1.15, 1.3, 0);
  add(g, new THREE.BoxGeometry(2.3, 0.03, 0.03), mat(0xeeeeee), 0, 2.45, 0, false);
  for (let i = 0; i < 4; i++) { const c = add(g, new THREE.PlaneGeometry(0.5, 0.9 + (i % 2) * 0.3), CLOTH[(lane * 2 + i) % CLOTH.length], -0.82 + i * 0.55, 1.95 - (i % 2) * 0.15, 0); c.userData.sw = i; }
  return { g, lane, type: 'high', len: 0.5 };
}
function mkCar(lane, oncoming) {
  const g = makeCar(CAR_COL[Math.floor(Math.random() * CAR_COL.length)]);
  if (oncoming) g.rotation.y = Math.PI;
  return { g, lane, type: 'block', len: 4.4, v: oncoming ? 7 : 0 };
}
const wagonT = tex(128, 64, (g) => { g.fillStyle = '#2f6b4f'; g.fillRect(0, 0, 128, 64); g.fillStyle = '#cfe8f7'; for (let x = 8; x < 128; x += 30) g.fillRect(x, 12, 20, 20); g.fillStyle = '#f4c54a'; g.fillRect(0, 44, 128, 5); }, true);
function mkWagon(lane, n) {
  const g = new THREE.Group(), L = 13 * n + (n - 1) * 0.6;
  const sideM = mat(0xffffff, { map: wagonT.clone() }); sideM.map.needsUpdate = true; sideM.map.repeat.set(3, 1);
  for (let k = 0; k < n; k++) {
    const z = -L / 2 + 6.5 + k * 13.6;
    add(g, new THREE.BoxGeometry(2.3, 3, 13), [sideM, sideM, mat(0x245a3f), mat(0x245a3f), mat(0x2f6b4f), mat(0x2f6b4f)], 0, 1.85, z);
    add(g, new THREE.BoxGeometry(2.4, 0.25, 13.2), mat(0x444444), 0, 3.45, z);
    [-4.5, 4.5].forEach((dz) => add(g, new THREE.BoxGeometry(2, 0.5, 1.6), mat(0x222222), 0, 0.3, z + dz));
  }
  add(g, new THREE.BoxGeometry(0.12, 0.12, L + 6), mat(0x9a9a9a), -0.75, 0.06, 0, false); add(g, new THREE.BoxGeometry(0.12, 0.12, L + 6), mat(0x9a9a9a), 0.75, 0.06, 0, false);
  return { g, lane, type: 'block', len: L, v: 0 };
}
function mkCoin(lane, y) { const m = new THREE.Mesh(coinGeo, coinM); m.rotation.z = Math.PI / 2; m.position.y = y; m.castShadow = true; return { g: m, lane, type: 'coin', len: 0.8, y }; }
function mkPower(lane, kind) {
  const g = new THREE.Group();
  if (kind === 'kara') { const c = makeCar(0x6d1027, { long: true, trim: 0xf4c54a, rim: 0xf4c54a }); c.scale.setScalar(0.3); c.position.y = -0.2; g.add(c); }
  if (kind === 'housle') { const b = add(g, new THREE.SphereGeometry(0.32, 12, 10), mat(0x9a4a1a), 0, 0, 0); b.scale.set(0.9, 1.4, 0.35); add(g, new THREE.BoxGeometry(0.08, 0.7, 0.08), mat(0x2a1a10), 0, 0.75, 0); }
  if (kind === 'mobil') { add(g, new THREE.BoxGeometry(0.42, 0.78, 0.07), mat(0x111111), 0, 0, 0); add(g, new THREE.PlaneGeometry(0.36, 0.66), new THREE.MeshBasicMaterial({ color: 0xff4fa3 }), 0, 0, 0.04, false); }
  const ring = add(g, new THREE.TorusGeometry(0.75, 0.05, 6, 24), new THREE.MeshBasicMaterial({ color: 0xffffff }), 0, 0, 0, false); ring.userData.ring = true;
  g.position.y = 1.3;
  return { g, lane, type: 'power', kind, len: 1, y: 1.3 };
}
function mkKid(lane, idx) {
  const k = KIDS[idx], g = person({ shirt: k[1], curly: idx % 2 === 0 }); g.scale.setScalar(0.55); g.rotation.y = Math.PI;
  const s = new THREE.Sprite(new THREE.SpriteMaterial({ map: tex(256, 64, (c) => { c.fillStyle = '#fff8e6'; c.fillRect(0, 0, 256, 64); c.fillStyle = '#7a1530'; c.font = '800 34px Rubik, sans-serif'; c.textAlign = 'center'; c.fillText(k[0], 128, 44); }) }));
  s.scale.set(2.2, 0.55, 1); s.position.y = 4.6; g.add(s);
  return { g, lane, type: 'kid', idx, len: 1.2 };
}
function mkTape(lane) {
  const g = new THREE.Group(); add(g, new THREE.BoxGeometry(0.9, 0.56, 0.12), std(0xf4c54a, { metalness: 0.8, roughness: 0.25, emissive: 0x3a2800 }), 0, 0, 0);
  [-0.2, 0.2].forEach((x) => add(g, new THREE.CylinderGeometry(0.1, 0.1, 0.14, 12), mat(0x3a2a10), x, 0.02, 0).rotation.x = Math.PI / 2);
  g.position.y = 1.3; return { g, lane, type: 'tape', len: 1, y: 1.3 };
}
function place(o, z) { o.g.position.x = LANES[o.lane]; o.g.position.z = z; o.z = z; scene.add(o.g); objs.push(o); return o; }
function removeObj(o) { scene.remove(o.g); o.dead = true; }

// ---------- generátor tratě ----------
let nextRow = 0, nextPower = 0, nextKid = 0, tapeAt = 0;
function coinsLine(lane, z0, n, arcAt) {
  for (let i = 0; i < n; i++) { const z = z0 - i * 2.2; let y = 1; if (arcAt !== undefined) { const d = Math.abs(z - arcAt); if (d < 4.5) y = 1 + (4.5 - d) * 0.45; } place(mkCoin(lane, y), z); }
}
function spawnRow(z) {
  const r = Math.random(), lanes = [0, 1, 2].sort(() => Math.random() - 0.5);
  const free = lanes[0];
  if (r < 0.22) { // vagon(y) v jednom pruhu
    const o = place(mkWagon(lanes[1], 1 + Math.floor(Math.random() * 2)), z - 8);
    if (Math.random() < 0.6) place(Math.random() < 0.5 ? mkBarrier(lanes[2]) : mkLaundry(lanes[2]), z);
    coinsLine(free, z + 4, 8);
    return o.len + 6;
  }
  if (r < 0.5) { // dvě překážky, jeden volný pruh
    [lanes[1], lanes[2]].forEach((ln) => { const t = Math.random(); place(t < 0.4 ? mkCar(ln, Math.random() < 0.35) : t < 0.7 ? mkBarrier(ln) : mkLaundry(ln), z); });
    coinsLine(free, z + 6, 6);
    return 6;
  }
  if (r < 0.8) { // jedna překážka a mince přes ni
    const t = Math.random(), ln = lanes[1];
    if (t < 0.5) { place(mkBarrier(ln), z); coinsLine(ln, z + 7, 7, z); }
    else if (t < 0.8) { place(mkLaundry(ln), z); coinsLine(free, z + 4, 6); }
    else { place(mkCar(ln, true), z); coinsLine(free, z + 4, 6); }
    return 4;
  }
  // tři v řadě: plotek, prádlo, auto
  place(mkBarrier(lanes[0]), z); place(mkLaundry(lanes[1]), z); coinsLine(lanes[2], z + 6, 6);
  return 4;
}

// ---------- stav ----------
let S = null, hero = null, heroKara = null, chaser = null, started = false, paused = false;
let charId = store.get('char', 'fero');
const found = new Set(store.get('kids', []));
const radio = new Audio(); radio.loop = true; let track = 0;
const keys = {};

function buildHero() {
  if (hero) scene.remove(hero);
  const c = CHARS.find((x) => x.id === charId) || CHARS[0];
  hero = person(c.o); hero.rotation.y = 0; scene.add(hero);
}
heroKara = makeCar(0x6d1027, { long: true, trim: 0xf4c54a, rim: 0xf4c54a, convertible: true }); heroKara.visible = false; scene.add(heroKara);
const feroInCar = person(CHARS[0].o); feroInCar.scale.setScalar(0.78); feroInCar.position.set(0, 0.1, 0.3); heroKara.add(feroInCar);
chaser = person({ shirt: 0x111111, pants: 0x111111, shades: true, hair: false, wide: 1.25 }); chaser.visible = false; scene.add(chaser);

function newRun() {
  objs.forEach(removeObj); objs.length = 0;
  S = { dist: 0, coins: 0, speed: 13, lane: 1, x: 0, y: 0, vy: 0, slide: 0, stumble: 0, kara: 0, magnet: 0, dbl: 0, inv: 0, over: false, revived: false, t: 0 };
  nextRow = 30; nextPower = 220 + Math.random() * 120; nextKid = 180; tapeAt = found.size >= 2 && !store.get('tape', false) ? 900 : 0;
  // úvodní mince
  coinsLine(1, -14, 8);
  for (let z = -40; z > SPAWN_Z + 10; z -= 24) spawnRow(z);
  buildHero(); chaser.visible = false; heroKara.visible = false;
  camera.position.set(0, 3.7, 6.3); camera.lookAt(0, 1.4, -8);
  hud();
}

// ---------- HUD ----------
function hud() {
  if (!S) return;
  $('sDist').textContent = Math.floor(S.dist) + ' m';
  $('sBest').textContent = 'Rekord ' + store.get('best', 0) + ' m';
  $('sCoin').textContent = S.coins;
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

function playTrack(i) { track = i; radio.src = TRACKS[i].src; radio.volume = 0.5; radio.play().catch(() => {}); $('radio').textContent = '♪ ' + TRACKS[i].name + '  ·  klikni = další'; }
$('radio').addEventListener('pointerdown', (e) => { e.stopPropagation(); playTrack((track + 1) % TRACKS.length); });

// ---------- menu ----------
function menu() {
  started = false; S = null; objs.forEach(removeObj); objs.length = 0; chaser.visible = false; heroKara.visible = false;
  ['score', 'coins', 'radio'].forEach((id) => ($(id).hidden = true)); $('pw').innerHTML = ''; hud.k = '';
  const wallet = store.get('wallet', 0), owned = store.get('owned', ['fero']);
  $('chars').innerHTML = '';
  CHARS.forEach((c) => {
    const b = document.createElement('button'), has = owned.includes(c.id);
    b.textContent = c.name; const sm = document.createElement('small');
    sm.textContent = has ? (c.id === charId ? 'vybráno' : 'vybrat') : c.price + ' zlaťáků'; b.appendChild(sm);
    if (c.id === charId) b.classList.add('on');
    if (!has && wallet < c.price) b.disabled = true;
    b.addEventListener('click', () => {
      if (!has) { store.set('wallet', wallet - c.price); store.set('owned', [...owned, c.id]); toast(c.name + ' odemčen!'); }
      charId = c.id; store.set('char', c.id); buildHero(); menu();
    });
    $('chars').appendChild(b);
  });
  $('mKids').textContent = 'Zlaťáky v kapse: ' + wallet + '   ·   Nalezené děti: ' + found.size + ' / 9' + (store.get('tape', false) ? '   ·   Gejzova kazeta 1/8' : '');
  $('menu').hidden = false; $('over').hidden = true;
  if (!hero) buildHero();
  hero.position.set(0, 0, 0); hero.visible = true;
}
function startRun() {
  $('menu').hidden = true; $('over').hidden = true;
  ['score', 'coins', 'radio'].forEach((id) => ($(id).hidden = false));
  if (radio.paused) playTrack(track);
  newRun();
  const go = () => { started = true; toast('Utíkej! Šipky / swipe: uhni, nahoru skok, dolů skluz.'); };
  if (!store.get('intro', false)) {
    store.set('intro', true);
    dialog([
      ['mirek', 'Mirek', 'Fero! Gorila z MegaBeatu jde po tobě kvůli dluhu studia!'],
      ['fero', 'Báro Fero', 'A čo chce?'],
      ['mirek', 'Mirek', 'Studio. A tvůj klobouk.'],
      ['fero', 'Báro Fero', 'Klobouk nedám!'],
      ['jirka', 'Jirka', 'Tak utíkej. A cestou posbírej děti, ať jsou na focení všech devět.'],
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
  objs.filter((o) => o.z > -40 && o.type !== 'coin').forEach(removeObj);
  S.over = false; S.revived = true; S.inv = 2.5; S.stumble = 0; chaser.visible = false; S.y = 0; S.vy = 0;
  if (radio.paused) radio.play().catch(() => {});
  started = true; toast('Pokračuješ! Gorila je zase pozadu.');
}

// ---------- konec běhu ----------
function gameOver(reason) {
  if (S.over) return;
  S.over = true; started = false;
  const d = Math.floor(S.dist), best = store.get('best', 0);
  if (d > best) store.set('best', d);
  store.set('wallet', store.get('wallet', 0) + S.coins);
  chaser.visible = true; chaser.position.set(S.x, 0, 1.6); chaser.rotation.y = 0;
  $('oTitle').textContent = reason;
  $('oDist').textContent = d + ' m';
  $('oLine').textContent = S.coins + ' zlaťáků' + (d > best ? '   ·   nový rekord!' : '   ·   rekord ' + Math.max(best, d) + ' m');
  const q = QUOTES[Math.floor(Math.random() * QUOTES.length)];
  $('oQuote').textContent = q[0] + ': „' + q[1] + '“';
  $('oAd').hidden = S.revived;
  setTimeout(() => { if (S && S.over) $('over').hidden = false; }, 700);
}
function stumble() {
  if (S.inv > 0 || S.kara > 0) return;
  if (S.stumble > 0) { gameOver('Gorila z MegaBeatu tě chytila!'); return; }
  S.stumble = 5; chaser.visible = true; toast('Pozor, gorila z MegaBeatu je ti v patách!');
}

// ---------- ovládání ----------
function move(dir) {
  if (!started || !S || S.over) return;
  const nl = S.lane + dir; if (nl < 0 || nl > 2) { stumble(); return; }
  // boční náraz do auta nebo vagonu
  const side = objs.find((o) => !o.dead && o.lane === nl && o.type === 'block' && Math.abs(o.z) < o.len / 2 + 0.3);
  if (side && S.kara <= 0) { stumble(); return; }
  S.lane = nl;
}
function jump() { if (!started || !S || S.over) return; if (S.y < 0.05) { S.vy = 10.5; S.slide = 0; } }
function slide() { if (!started || !S || S.over) return; if (S.y > 0.05) S.vy = -16; S.slide = 0.75; }
addEventListener('keydown', (e) => {
  if (D && (e.code === 'Space' || e.code === 'Enter')) { nextLine(); e.preventDefault(); return; }
  if (!started) { if ((e.code === 'Enter' || e.code === 'Space') && !$('menu').hidden) startRun(); return; }
  if (keys[e.code]) return; keys[e.code] = true;
  if (e.code === 'ArrowLeft' || e.code === 'KeyA') move(-1);
  if (e.code === 'ArrowRight' || e.code === 'KeyD') move(1);
  if (e.code === 'ArrowUp' || e.code === 'KeyW' || e.code === 'Space') jump();
  if (e.code === 'ArrowDown' || e.code === 'KeyS') slide();
  e.preventDefault();
});
addEventListener('keyup', (e) => { keys[e.code] = false; });
let sw = null;
canvas.addEventListener('pointerdown', (e) => { if (D) { nextLine(); return; } sw = { x: e.clientX, y: e.clientY, done: false }; });
canvas.addEventListener('pointermove', (e) => {
  if (!sw || sw.done) return;
  const dx = e.clientX - sw.x, dy = e.clientY - sw.y;
  if (Math.max(Math.abs(dx), Math.abs(dy)) < 28) return;
  sw.done = true;
  if (Math.abs(dx) > Math.abs(dy)) move(dx > 0 ? 1 : -1); else if (dy < 0) jump(); else slide();
});
const swEnd = () => { if (sw && !sw.done && started) jump(); sw = null; };
canvas.addEventListener('pointerup', swEnd); canvas.addEventListener('pointercancel', () => (sw = null));
document.addEventListener('visibilitychange', () => { paused = document.hidden; if (paused) radio.pause(); else if (S && !S.over && $('menu').hidden) radio.play().catch(() => {}); });

// ---------- herní smyčka ----------
function update(dt) {
  S.t += dt;
  S.speed = Math.min(30, 13 + S.t * 0.16) * (S.kara > 0 ? 1.35 : 1);
  const dz = S.speed * dt; S.dist += dz;
  roadT.offset.y += dz / (200 / 12); walkT.offset.y += dz / (200 / 60);
  ['kara', 'magnet', 'dbl', 'inv', 'stumble', 'slide'].forEach((k) => { if (S[k] > 0) S[k] = Math.max(0, S[k] - dt); });
  if (S.kara === 0 && heroKara.visible) { heroKara.visible = false; hero.visible = true; S.inv = 1.5; toast('Kára dojela. Zase po svých!'); }

  // pohyb hráče
  S.x += (LANES[S.lane] - S.x) * Math.min(1, dt * 14);
  S.vy -= 30 * dt; S.y += S.vy * dt; if (S.y < 0) { S.y = 0; S.vy = 0; }
  const H = S.kara > 0 ? heroKara : hero;
  H.position.set(S.x, S.y, 0);
  if (S.kara <= 0) {
    runAnim(hero, S.y > 0 ? dt * 0.3 : dt, S.speed);
    hero.rotation.x = S.slide > 0 ? -1.1 : 0; hero.position.y = S.y + (S.slide > 0 ? 0.35 : 0);
    hero.rotation.z = (LANES[S.lane] - S.x) * -0.08;
    hero.visible = S.inv > 0 ? Math.floor(S.t * 12) % 2 === 0 : true;
  } else { heroKara.position.y = 0; heroKara.rotation.z = (LANES[S.lane] - S.x) * -0.04; }
  // pronásledovatel
  if (chaser.visible) {
    const target = S.stumble > 0 ? 3.2 : 18;
    chaser.position.x += (S.x - chaser.position.x) * dt * 4; chaser.position.z += (target - chaser.position.z) * dt * 1.5;
    runAnim(chaser, dt, S.speed); if (chaser.position.z > 16) chaser.visible = false;
  }

  // generování
  nextRow -= dz;
  if (nextRow <= 0) { const extra = spawnRow(SPAWN_Z); nextRow = 15 + Math.random() * 9 + extra * 0.6 - Math.min(5, S.t * 0.03); }
  nextPower -= dz;
  if (nextPower <= 0) { const kinds = ['kara', 'housle', 'mobil']; place(mkPower(Math.floor(Math.random() * 3), kinds[Math.floor(Math.random() * 3)]), SPAWN_Z - 4); nextPower = 260 + Math.random() * 200; }
  if (found.size < 9) { nextKid -= dz; if (nextKid <= 0) { const idx = [...Array(9).keys()].find((i) => !found.has(i)); place(mkKid(Math.floor(Math.random() * 3), idx), SPAWN_Z - 2); nextKid = 330 + Math.random() * 120; } }
  if (tapeAt > 0 && S.dist > tapeAt) { tapeAt = 0; place(mkTape(Math.floor(Math.random() * 3)), SPAWN_Z - 3); }

  // objekty
  const top = S.y + (S.slide > 0 ? 0.9 : 2.1);
  for (const o of objs) {
    if (o.dead) continue;
    o.z += dz + (o.v || 0) * dt; o.g.position.z = o.z;
    if (o.type === 'coin') {
      o.g.rotation.y += dt * 4;
      if (S.magnet > 0 && o.z > -18 && o.z < 1) { o.g.position.x += (S.x - o.g.position.x) * dt * 10; o.g.position.y += (S.y + 1 - o.g.position.y) * dt * 10; }
    }
    if (o.type === 'power' || o.type === 'tape') o.g.rotation.y += dt * 2.5;
    if (o.type === 'kid') runAnim(o.g, dt * 0.5, 4);
    if (o.z > KILL_Z) { removeObj(o); continue; }
    const near = Math.abs(o.z) < o.len / 2 + 0.45;
    if (!near) continue;
    const px = o.type === 'coin' ? o.g.position.x : LANES[o.lane];
    const inLane = Math.abs(px - S.x) < (o.type === 'coin' ? 1.0 : 1.15);
    if (!inLane) continue;
    if (o.type === 'coin') { if (S.magnet > 0 || Math.abs((o.g.position.y) - (S.y + 1)) < 1.3) { removeObj(o); S.coins += S.dbl > 0 ? 2 : 1; } continue; }
    if (o.type === 'power') { removeObj(o); power(o.kind); continue; }
    if (o.type === 'kid') { removeObj(o); found.add(o.idx); store.set('kids', [...found]); card(KIDS[o.idx][0] + ' je doma! (' + found.size + '/9)', '„' + KIDS[o.idx][2] + '“'); if (found.size === 9) setTimeout(() => card('Všech devět doma!', 'Fero: „Devět… deset? Toho neznám. Ale neslibuju nic.“'), 3400); continue; }
    if (o.type === 'tape') { removeObj(o); store.set('tape', true); card('Gejzova zlatá kazeta (1 z 8)', 'Děda Gejza: „To je moje kazeta z roku 1974! Zbytek písně je rozházený po světě… Ale o tom jindy.“'); continue; }
    if (S.inv > 0) continue;
    if (S.kara > 0) { smash(o); continue; }
    if (o.type === 'low' && S.y < 1.0) { gameOver('Bum! Plotek byl rychlejší.'); return; }
    if (o.type === 'high' && top > 1.15) { gameOver('Zamotal ses do prádla!'); return; }
    if (o.type === 'block') { gameOver(o.len > 8 ? 'Vagon nebere stopaře!' : 'Auto nedalo přednost!'); return; }
  }
  for (let i = objs.length - 1; i >= 0; i--) if (objs[i].dead) objs.splice(i, 1);
  // stínění, kamera
  const cx = S.x * 0.55;
  camera.position.x += (cx - camera.position.x) * Math.min(1, dt * 6);
  camera.position.y += (3.7 + S.y * 0.35 - camera.position.y) * Math.min(1, dt * 4);
  camera.position.z = 6.3; camera.lookAt(cx, 1.4, -8);
  for (const h of scenery) { h.g.position.z += dz; if (h.g.position.z > 16) { h.g.position.z -= SPAN; dressHouse(h); } }
  hud();
}
function smash(o) { o.type = 'flying'; o.v = 0; const g = o.g, vx = (Math.random() - 0.5) * 16; let t = 0; const iv = setInterval(() => { t += 0.03; g.position.x += vx * 0.03; g.position.y += (9 - 30 * t) * 0.03; g.rotation.x += 0.2; if (t > 1.2) { clearInterval(iv); removeObj(o); } }, 30); }
function power(kind) {
  if (kind === 'kara') { S.kara = 7; heroKara.visible = true; hero.visible = false; S.y = 0; S.vy = 0; S.slide = 0; toast('Ferova kára! Nic tě nezastaví.'); if (radio.src.indexOf('lokes') < 0) playTrack(0); }
  if (kind === 'housle') { S.magnet = 10; toast('Mirkovy housle: zlaťáky letí za muzikou!'); }
  if (kind === 'mobil') { S.dbl = 10; toast('Ricův mobil: virál! Zlaťáky 2×.'); }
}

function resize() { const w = innerWidth, h = innerHeight; renderer.setSize(w, h, false); camera.aspect = w / h; camera.fov = w < h ? 82 : 62; camera.updateProjectionMatrix(); }
addEventListener('resize', resize);
let last = performance.now(), mt = 0;
function loop(now) {
  const dt = Math.min(0.05, (now - last) / 1000); last = now;
  if (!paused) {
    if (started && S && !S.over && !D) update(dt);
    else if (!S) { // menu: postava běží na místě, kamera kolem
      mt += dt; if (hero) { runAnim(hero, dt, 10); hero.position.set(0, 0, 0); }
      camera.position.set(Math.sin(mt * 0.3) * 2.5 + 1.5, 2.2, 5.2); camera.lookAt(0, 1.4, 0);
      roadT.offset.y += dt * 0.7; walkT.offset.y += dt * 3.5;
      for (const h of scenery) { h.g.position.z += dt * 10; if (h.g.position.z > 16) { h.g.position.z -= SPAN; dressHouse(h); } }
    } else if (S && S.over && chaser.visible) { runAnim(chaser, dt * 0.4, 5); chaser.position.z += (1.3 - chaser.position.z) * dt * 3; }
    renderer.render(scene, camera);
  }
  requestAnimationFrame(loop);
}
const fontsReady = document.fonts && document.fonts.load ? Promise.all([document.fonts.load('800 20px Rubik'), document.fonts.load('500 20px Rubik')]).catch(() => {}) : Promise.resolve();
fontsReady.then(() => {
  try {
    resize(); menu(); $('load').remove();
    if (matchMedia('(pointer: coarse)').matches) $('ctl').innerHTML = 'Přejeď prstem doleva nebo doprava = uhni.<br>Nahoru = skok, dolů = skluz. Ťuknutí taky skáče.';
    requestAnimationFrame(loop);
  } catch (err) { const l = $('loadst'); if (l) l.textContent = 'Chyba: ' + err.message; throw err; }
});
window.baroDrom = { get S() { return S; }, objs, startRun, power, found };
}

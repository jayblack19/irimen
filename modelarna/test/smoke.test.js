// Průchod celým obchodem: designér nahraje model, kupující ho koupí (demo platba) a stáhne.
const test = require('node:test');
const assert = require('node:assert');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');

const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'modelarna-test-'));
process.env.DATA_DIR = path.join(tmp, 'data');
process.env.UPLOAD_DIR = path.join(tmp, 'uploads');
process.env.STRIPE_SECRET_KEY = '';
process.env.PLATFORM_FEE_PERCENT = '20';
process.env.CURRENCY = 'EUR';

const app = require('../src/server');

let base;
let server;
test.before(() => new Promise((resolve) => {
  server = app.listen(0, () => { base = `http://127.0.0.1:${server.address().port}`; resolve(); });
}));
test.after(() => { server.close(); fs.rmSync(tmp, { recursive: true, force: true }); });

function client() {
  let cookie = '';
  async function req(url, opts = {}) {
    const res = await fetch(base + url, { redirect: 'manual', ...opts, headers: { cookie, 'accept-language': 'en', ...(opts.headers || {}) } });
    const set = res.headers.get('set-cookie');
    if (set) cookie = set.split(';')[0];
    return res;
  }
  async function csrf(url = '/') {
    const html = await (await req(url)).text();
    return html.match(/name="_csrf" value="([^"]+)"/)?.[1] || html.match(/_csrf=([a-f0-9]+)/)?.[1];
  }
  async function post(url, data, from = url) {
    const token = await csrf(from);
    return req(url, { method: 'POST', body: new URLSearchParams({ ...data, _csrf: token }) });
  }
  return { req, csrf, post };
}

const STL = 'solid t\nfacet normal 0 0 1\nouter loop\nvertex 0 0 0\nvertex 1 0 0\nvertex 0 1 0\nendloop\nendfacet\nendsolid t\n';
const PNG = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==', 'base64');

test('full marketplace flow', async () => {
  const designer = client();
  let res = await designer.post('/register', { name: 'Dana', username: 'dana', email: 'dana@example.com', password: 'secret123', designer: 'on' }, '/register');
  assert.equal(res.status, 302);
  assert.equal(res.headers.get('location'), '/dashboard');

  // Upload a model priced at 10 EUR.
  const token = await designer.csrf('/dashboard/models/new');
  const fd = new FormData();
  fd.set('title', 'Dragon figurine');
  fd.set('description', 'A cool dragon');
  fd.set('category', 'art');
  fd.set('price', '10');
  fd.set('license', 'personal');
  fd.set('published', 'on');
  fd.set('file', new Blob([STL]), 'dragon.stl');
  fd.set('images', new Blob([PNG], { type: 'image/png' }), 'dragon.png');
  fd.set('preview', new Blob([STL]), 'preview.stl');
  res = await designer.req(`/dashboard/models/new?_csrf=${token}`, { method: 'POST', body: fd });
  assert.equal(res.status, 302, await res.text());
  const modelUrl = res.headers.get('location');
  assert.match(modelUrl, /^\/m\/dragon-figurine-/);

  // Bad file type is rejected.
  const fd2 = new FormData();
  fd2.set('title', 'Bad'); fd2.set('price', '0');
  fd2.set('file', new Blob(['x']), 'virus.exe');
  res = await designer.req(`/dashboard/models/new?_csrf=${token}`, { method: 'POST', body: fd2 });
  assert.equal(res.status, 400);

  // Missing CSRF is rejected.
  res = await designer.req('/dashboard/models/new', { method: 'POST', body: new FormData() });
  assert.equal(res.status, 403);

  // Public listing shows the model.
  const anon = client();
  const home = await (await anon.req('/')).text();
  assert.match(home, /Dragon figurine/);
  const browse = await (await anon.req('/models?q=dragon&category=art')).text();
  assert.match(browse, /Dragon figurine/);
  const page = await (await anon.req(modelUrl)).text();
  assert.match(page, /€10\.00/);
  const modelId = page.match(/\/download\/(\d+)|\/buy\/(\d+)|login\?next/) && (await (await designer.req(modelUrl)).text()).match(/\/download\/(\d+)/)[1];

  // Buyer cannot download before paying.
  const buyer = client();
  await buyer.post('/register', { name: 'Bob', username: 'bob', email: 'bob@example.com', password: 'secret123' }, '/register');
  res = await buyer.req(`/download/${modelId}`);
  assert.equal(res.status, 403);

  // Buy (demo payment) and download.
  res = await buyer.post(`/buy/${modelId}`, {}, modelUrl);
  assert.equal(res.status, 302);
  const demoUrl = res.headers.get('location');
  assert.match(demoUrl, /^\/checkout\/demo\/\d+$/);
  res = await buyer.post(demoUrl, {}, demoUrl);
  assert.equal(res.headers.get('location'), '/library');
  const lib = await (await buyer.req('/library')).text();
  assert.match(lib, /Dragon figurine/);
  res = await buyer.req(`/download/${modelId}`);
  assert.equal(res.status, 200);
  assert.equal(await res.text(), STL);

  // Commission split: 20 % to the platform, 8 EUR to the designer.
  const dash = await (await designer.req('/dashboard')).text();
  assert.match(dash, /€8\.00/);

  // Dana was the first user, so she is admin and sees the €2 commission.
  const admin = await (await designer.req('/admin')).text();
  assert.match(admin, /€2\.00/);
  res = await buyer.req('/admin');
  assert.equal(res.status, 403);

  // Czech locale.
  const cs = await (await anon.req('/?lang=cs')).text();
  assert.match(cs, /Stáhni\. Vytiskni\./);
});

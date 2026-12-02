const express = require('express');
const config = require('../config');
const { db, tx } = require('../db');
const { CATEGORIES, LICENSES, slugify, parsePriceCents, formatMoney } = require('../util');
const { flash, requireDesigner, ah } = require('../middleware');
const { handleModelUpload, removeFile, publicUrl } = require('../uploads');
const payments = require('../payments');

const router = express.Router();
router.use(requireDesigner);

router.get('/', (req, res) => {
  const models = db.prepare(`
    SELECT m.*, (SELECT path FROM model_images i WHERE i.model_id = m.id ORDER BY position LIMIT 1) AS cover,
      (SELECT COUNT(*) FROM orders o WHERE o.model_id = m.id AND o.status = 'paid' AND o.amount_cents > 0) AS sales
    FROM models m WHERE m.designer_id = ? ORDER BY m.created_at DESC`).all(req.user.id)
    .map((m) => ({ ...m, coverUrl: m.cover ? publicUrl(m.cover) : null }));
  const recent = db.prepare(`
    SELECT o.*, m.title, m.slug FROM orders o JOIN models m ON m.id = o.model_id
    WHERE o.designer_id = ? AND o.status = 'paid' AND o.amount_cents > 0 ORDER BY o.paid_at DESC LIMIT 20`).all(req.user.id);
  res.render('dashboard', {
    title: req.t('dash.title'), models, recent, balance: payments.designerBalance(req.user.id),
  });
});

function emptyForm() {
  return { title: '', description: '', category: 'other', price: '0', license: 'personal', print_settings: '', published: true };
}

function renderForm(res, req, { model = null, form, error = null, status = 200 }) {
  res.status(status).render('model-form', {
    title: req.t(model ? 'form.editTitle' : 'form.newTitle'), model, form, error,
    categories: CATEGORIES, licenses: LICENSES,
    minPrice: formatMoney(config.minPrice * 100, req.locale),
  });
}

/** Validate text fields of the model form. Returns [form, errorMessage]. */
function readForm(req) {
  const form = {
    title: String(req.body.title || '').trim().slice(0, 120),
    description: String(req.body.description || '').slice(0, 10000),
    category: CATEGORIES.includes(req.body.category) ? req.body.category : 'other',
    price: String(req.body.price ?? '0'),
    license: LICENSES.includes(req.body.license) ? req.body.license : 'personal',
    print_settings: String(req.body.print_settings || '').slice(0, 2000),
    published: req.body.published === 'on',
  };
  form.price_cents = parsePriceCents(form.price);
  if (!form.title) return [form, req.t('form.errTitle')];
  if (form.price_cents === null || (form.price_cents > 0 && form.price_cents < config.minPrice * 100)) {
    return [form, req.t('form.errPrice', { min: formatMoney(config.minPrice * 100, req.locale) })];
  }
  return [form, null];
}

function uploadedFiles(req) {
  const f = req.files || {};
  return { file: f.file?.[0], images: f.images || [], preview: f.preview?.[0] };
}

function cleanup(files) {
  [files.file, files.preview, ...files.images].filter(Boolean).forEach((f) => removeFile(f.path));
}

function checkImageSizes(req, files) {
  return files.images.some((i) => i.size > config.maxImageMb * 1024 * 1024) ? req.t('form.errSize') : null;
}

router.get('/models/new', (req, res) => renderForm(res, req, { form: emptyForm() }));

router.post('/models/new', ah(async (req, res) => {
  const uploadError = await handleModelUpload(req, res);
  const files = uploadedFiles(req);
  const [form, formError] = readForm(req);
  const error = uploadError || formError || checkImageSizes(req, files)
    || (!files.file && req.t('form.errFile')) || (!files.images.length && req.t('form.errImage'));
  if (error) {
    cleanup(files);
    return renderForm(res, req, { form, error, status: 400 });
  }

  const slug = tx(() => {
    const s = slugify(form.title);
    const { lastInsertRowid } = db.prepare(`
      INSERT INTO models (designer_id, title, slug, description, category, price_cents, license, print_settings,
        file_path, file_name, file_size, preview_path, published)
      VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`).run(
      req.user.id, form.title, s, form.description, form.category, form.price_cents, form.license,
      form.print_settings, files.file.path, files.file.originalname.slice(0, 200), files.file.size,
      files.preview?.path ?? null, form.published ? 1 : 0
    );
    const ins = db.prepare('INSERT INTO model_images (model_id, path, position) VALUES (?, ?, ?)');
    files.images.forEach((img, i) => ins.run(lastInsertRowid, img.path, i));
    return s;
  });
  flash(req, 'success', req.t('form.created'));
  res.redirect(`/m/${slug}`);
}));

function ownModel(req, res, next) {
  const model = db.prepare('SELECT * FROM models WHERE id = ? AND designer_id = ?').get(req.params.id, req.user.id);
  if (!model) return res.status(404).render('error', { title: '404', message: req.t('err.404') });
  req.model = model;
  next();
}

router.get('/models/:id/edit', ownModel, (req, res) => {
  const m = req.model;
  renderForm(res, req, {
    model: m,
    form: { ...m, price: (m.price_cents / 100).toString(), published: !!m.published },
  });
});

router.post('/models/:id/edit', ownModel, ah(async (req, res) => {
  const m = req.model;
  const uploadError = await handleModelUpload(req, res);
  const files = uploadedFiles(req);
  const [form, formError] = readForm(req);
  const error = uploadError || formError || checkImageSizes(req, files);
  if (error) {
    cleanup(files);
    return renderForm(res, req, { model: m, form, error, status: 400 });
  }

  const oldImages = files.images.length ? db.prepare('SELECT path FROM model_images WHERE model_id = ?').all(m.id) : [];
  tx(() => {
    db.prepare(`UPDATE models SET title = ?, description = ?, category = ?, price_cents = ?, license = ?,
      print_settings = ?, published = ?, updated_at = datetime('now') WHERE id = ?`).run(
      form.title, form.description, form.category, form.price_cents, form.license,
      form.print_settings, form.published ? 1 : 0, m.id
    );
    if (files.file) {
      db.prepare('UPDATE models SET file_path = ?, file_name = ?, file_size = ? WHERE id = ?')
        .run(files.file.path, files.file.originalname.slice(0, 200), files.file.size, m.id);
    }
    if (files.preview) db.prepare('UPDATE models SET preview_path = ? WHERE id = ?').run(files.preview.path, m.id);
    if (files.images.length) {
      db.prepare('DELETE FROM model_images WHERE model_id = ?').run(m.id);
      const ins = db.prepare('INSERT INTO model_images (model_id, path, position) VALUES (?, ?, ?)');
      files.images.forEach((img, i) => ins.run(m.id, img.path, i));
    }
  });
  if (files.file) removeFile(m.file_path);
  if (files.preview) removeFile(m.preview_path);
  oldImages.forEach((i) => removeFile(i.path));

  flash(req, 'success', req.t('form.saved'));
  res.redirect(`/m/${m.slug}`);
}));

router.post('/models/:id/delete', ownModel, (req, res) => {
  const m = req.model;
  const hasOrders = db.prepare('SELECT 1 FROM orders WHERE model_id = ? LIMIT 1').get(m.id);
  if (hasOrders) {
    // Buyers keep access: hide the model instead of deleting the files.
    db.prepare("UPDATE models SET published = 0, updated_at = datetime('now') WHERE id = ?").run(m.id);
  } else {
    const imgs = db.prepare('SELECT path FROM model_images WHERE model_id = ?').all(m.id);
    db.prepare('DELETE FROM models WHERE id = ?').run(m.id);
    [m.file_path, m.preview_path, ...imgs.map((i) => i.path)].forEach(removeFile);
  }
  flash(req, 'success', req.t('dash.deleted'));
  res.redirect('/dashboard');
});

router.get('/payouts', ah(async (req, res) => {
  let ready = req.user.stripe_ready;
  if (payments.stripe && req.user.stripe_account_id && !ready) ready = await payments.refreshConnectStatus(req.user);
  res.render('payouts', {
    title: req.t('pay.title'), balance: payments.designerBalance(req.user.id),
    stripeAvailable: !!payments.stripe, ready,
  });
}));

router.get('/payouts/connect', ah(async (req, res) => {
  if (!payments.stripe) return res.redirect('/dashboard/payouts');
  res.redirect(303, await payments.connectOnboardingUrl(req.user));
}));

module.exports = router;

const express = require('express');
const { db } = require('../db');
const { CATEGORIES } = require('../util');
const { flash, requireLogin } = require('../middleware');
const { ownsModel } = require('../payments');
const { publicUrl } = require('../uploads');

const router = express.Router();

const CARD_SELECT = `
  SELECT m.*, u.name AS designer_name, u.username AS designer_username,
    (SELECT path FROM model_images i WHERE i.model_id = m.id ORDER BY position LIMIT 1) AS cover,
    (SELECT ROUND(AVG(rating), 1) FROM reviews r WHERE r.model_id = m.id) AS rating
  FROM models m JOIN users u ON u.id = m.designer_id`;

function withCover(rows) {
  return rows.map((m) => ({ ...m, coverUrl: m.cover ? publicUrl(m.cover) : null }));
}

router.get('/', (req, res) => {
  const latest = withCover(db.prepare(`${CARD_SELECT} WHERE m.published = 1 ORDER BY m.created_at DESC, m.id DESC LIMIT 12`).all());
  const popular = withCover(db.prepare(`${CARD_SELECT} WHERE m.published = 1 ORDER BY m.downloads DESC, m.views DESC LIMIT 8`).all());
  res.render('home', { title: null, latest, popular, categories: CATEGORIES });
});

const SORTS = {
  new: 'm.created_at DESC, m.id DESC',
  popular: 'm.downloads DESC, m.views DESC',
  priceAsc: 'm.price_cents ASC, m.id DESC',
  priceDesc: 'm.price_cents DESC, m.id DESC',
};
const PAGE_SIZE = 24;

router.get('/models', (req, res) => {
  const q = String(req.query.q || '').trim().slice(0, 100);
  const category = CATEGORIES.includes(req.query.category) ? req.query.category : '';
  const sort = SORTS[req.query.sort] ? req.query.sort : 'new';
  const free = req.query.free === '1';
  const page = Math.max(1, parseInt(req.query.page, 10) || 1);

  const where = ['m.published = 1'];
  const params = [];
  if (q) {
    where.push("(m.title LIKE ? ESCAPE '\\' OR m.description LIKE ? ESCAPE '\\' OR u.name LIKE ? ESCAPE '\\')");
    const like = `%${q.replace(/[\\%_]/g, (c) => '\\' + c)}%`;
    params.push(like, like, like);
  }
  if (category) { where.push('m.category = ?'); params.push(category); }
  if (free) where.push('m.price_cents = 0');

  const whereSql = where.join(' AND ');
  const total = db.prepare(`SELECT COUNT(*) AS n FROM models m JOIN users u ON u.id = m.designer_id WHERE ${whereSql}`).get(...params).n;
  const models = withCover(db.prepare(
    `${CARD_SELECT} WHERE ${whereSql} ORDER BY ${SORTS[sort]} LIMIT ? OFFSET ?`
  ).all(...params, PAGE_SIZE, (page - 1) * PAGE_SIZE));

  const pageUrl = (p) => {
    const u = new URLSearchParams({ ...(q && { q }), ...(category && { category }), sort, ...(free && { free: '1' }), page: String(p) });
    return `/models?${u}`;
  };
  res.render('browse', {
    title: req.t('browse.title'), models, q, category, sort, free, page,
    pages: Math.max(1, Math.ceil(total / PAGE_SIZE)), total, categories: CATEGORIES, pageUrl,
  });
});

function loadModel(slug) {
  return db.prepare(`
    SELECT m.*, u.name AS designer_name, u.username AS designer_username, u.bio AS designer_bio
    FROM models m JOIN users u ON u.id = m.designer_id WHERE m.slug = ?`).get(slug);
}

router.get('/m/:slug', (req, res, next) => {
  const model = loadModel(req.params.slug);
  if (!model) return next();
  const isOwner = req.user && model.designer_id === req.user.id;
  if (!model.published && !isOwner && !req.user?.is_admin) return next();

  const viewedKey = `v${model.id}`;
  if (!isOwner && !req.session[viewedKey]) {
    req.session[viewedKey] = 1;
    db.prepare('UPDATE models SET views = views + 1 WHERE id = ?').run(model.id);
  }

  const images = db.prepare('SELECT path FROM model_images WHERE model_id = ? ORDER BY position').all(model.id).map((i) => publicUrl(i.path));
  const reviews = db.prepare(`
    SELECT r.*, u.name FROM reviews r JOIN users u ON u.id = r.user_id WHERE r.model_id = ? ORDER BY r.created_at DESC`).all(model.id);
  const avg = reviews.length ? reviews.reduce((s, r) => s + r.rating, 0) / reviews.length : null;
  const owned = ownsModel(req.user?.id, model);
  const canReview = owned && !isOwner && !reviews.some((r) => r.user_id === req.user.id);
  const more = withCover(db.prepare(`${CARD_SELECT} WHERE m.designer_id = ? AND m.id != ? AND m.published = 1 ORDER BY m.downloads DESC LIMIT 4`).all(model.designer_id, model.id));
  if (req.query.cancelled) res.locals.flash.push({ type: 'info', message: req.t('checkout.cancelled') });

  res.render('model', {
    title: model.title, model, images, reviews, avg, owned, isOwner, canReview, more,
    previewUrl: model.preview_path ? publicUrl(model.preview_path) : null,
  });
});

router.post('/m/:slug/review', requireLogin, (req, res, next) => {
  const model = loadModel(req.params.slug);
  if (!model) return next();
  const rating = parseInt(req.body.rating, 10);
  if (!ownsModel(req.user.id, model) || model.designer_id === req.user.id) {
    flash(req, 'error', req.t('review.onlyBuyers'));
  } else if (rating >= 1 && rating <= 5) {
    db.prepare('INSERT OR IGNORE INTO reviews (model_id, user_id, rating, body) VALUES (?, ?, ?, ?)')
      .run(model.id, req.user.id, rating, String(req.body.body || '').slice(0, 2000));
    flash(req, 'success', req.t('review.thanks'));
  }
  res.redirect(`/m/${model.slug}#reviews`);
});

router.get('/u/:username', (req, res, next) => {
  const profile = db.prepare('SELECT id, name, username, bio, country, created_at FROM users WHERE username = ?').get(req.params.username);
  if (!profile) return next();
  const models = withCover(db.prepare(`${CARD_SELECT} WHERE m.designer_id = ? AND m.published = 1 ORDER BY m.created_at DESC`).all(profile.id));
  res.render('profile', { title: profile.name, profile, models });
});

module.exports = router;
module.exports.withCover = withCover;
module.exports.CARD_SELECT = CARD_SELECT;

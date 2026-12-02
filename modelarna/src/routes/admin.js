const express = require('express');
const { db } = require('../db');
const { parsePriceCents } = require('../util');
const { flash, requireAdmin } = require('../middleware');
const payments = require('../payments');

const router = express.Router();
router.use(requireAdmin);

router.get('/', (req, res) => {
  const totals = db.prepare(`
    SELECT COUNT(*) AS orders, COALESCE(SUM(amount_cents), 0) AS gmv, COALESCE(SUM(platform_fee_cents), 0) AS fees
    FROM orders WHERE status = 'paid' AND amount_cents > 0`).get();
  const users = db.prepare('SELECT COUNT(*) AS n FROM users').get().n;
  const modelsCount = db.prepare('SELECT COUNT(*) AS n FROM models').get().n;
  const designers = db.prepare('SELECT id, name, username, email, country, payout_info, stripe_ready FROM users WHERE is_designer = 1 ORDER BY name')
    .all().map((d) => ({ ...d, balance: payments.designerBalance(d.id) }))
    .sort((a, b) => b.balance.owed - a.balance.owed);
  const orders = db.prepare(`
    SELECT o.*, m.title, m.slug, b.email AS buyer_email, d.name AS designer_name
    FROM orders o JOIN models m ON m.id = o.model_id JOIN users b ON b.id = o.buyer_id JOIN users d ON d.id = o.designer_id
    WHERE o.status = 'paid' AND o.amount_cents > 0 ORDER BY o.paid_at DESC LIMIT 50`).all();
  const models = db.prepare(`
    SELECT m.id, m.title, m.slug, m.published, m.price_cents, m.downloads, u.name AS designer_name
    FROM models m JOIN users u ON u.id = m.designer_id ORDER BY m.created_at DESC LIMIT 100`).all();
  res.render('admin', { title: req.t('admin.title'), totals, users, modelsCount, designers, orders, models });
});

router.post('/payouts', (req, res) => {
  const designerId = parseInt(req.body.designer_id, 10);
  const cents = parsePriceCents(req.body.amount);
  if (designerId && cents > 0) {
    db.prepare('INSERT INTO payouts (designer_id, amount_cents, note) VALUES (?, ?, ?)')
      .run(designerId, cents, String(req.body.note || '').slice(0, 200));
    flash(req, 'success', req.t('admin.payoutDone'));
  }
  res.redirect('/admin');
});

router.post('/models/:id/toggle', (req, res) => {
  db.prepare('UPDATE models SET published = 1 - published WHERE id = ?').run(req.params.id);
  res.redirect('/admin#models');
});

module.exports = router;

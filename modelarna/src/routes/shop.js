const fs = require('node:fs');
const express = require('express');
const config = require('../config');
const { db } = require('../db');
const { flash, requireLogin, ah } = require('../middleware');
const payments = require('../payments');
const { publicUrl } = require('../uploads');

const router = express.Router();

const getModel = db.prepare('SELECT * FROM models WHERE id = ?');
const getUser = db.prepare('SELECT * FROM users WHERE id = ?');

/** Buy (or add a free model to the library). */
router.post('/buy/:id', requireLogin, ah(async (req, res, next) => {
  const model = getModel.get(req.params.id);
  if (!model || !model.published) return next();
  if (payments.ownsModel(req.user.id, model)) return res.redirect('/library');
  const designer = getUser.get(model.designer_id);

  if (model.price_cents === 0) {
    payments.createOrder({ buyer: req.user, model, designer, provider: 'free', status: 'paid' });
    flash(req, 'success', req.t('checkout.addedFree'));
    return res.redirect('/library');
  }

  if (config.demoPayments) {
    const order = payments.createOrder({ buyer: req.user, model, designer, provider: 'demo' });
    return res.redirect(`/checkout/demo/${order.id}`);
  }

  const order = payments.createOrder({ buyer: req.user, model, designer, provider: 'stripe' });
  const img = db.prepare('SELECT path FROM model_images WHERE model_id = ? ORDER BY position LIMIT 1').get(model.id);
  try {
    const url = await payments.startStripeCheckout({
      order, model, buyer: req.user, designer, locale: req.locale,
      imageUrl: img && config.baseUrl.startsWith('https') ? config.baseUrl + publicUrl(img.path) : null,
    });
    res.redirect(303, url);
  } catch (err) {
    console.error('Stripe checkout error:', err.message);
    db.prepare("UPDATE orders SET status = 'failed' WHERE id = ?").run(order.id);
    flash(req, 'error', req.t('checkout.error'));
    res.redirect(`/m/${model.slug}`);
  }
}));

function demoOrder(req, res, next) {
  const order = payments.getOrder.get(req.params.orderId);
  if (!config.demoPayments || !order || order.buyer_id !== req.user.id || order.provider !== 'demo') return next();
  req.order = order;
  req.model = getModel.get(order.model_id);
  next();
}

router.get('/checkout/demo/:orderId', requireLogin, demoOrder, (req, res) => {
  res.render('checkout-demo', { title: req.t('checkout.demoTitle'), order: req.order, model: req.model });
});

router.post('/checkout/demo/:orderId', requireLogin, demoOrder, (req, res) => {
  payments.markPaid(req.order.id);
  flash(req, 'success', req.t('checkout.thanks'));
  res.redirect('/library');
});

router.get('/checkout/success', requireLogin, ah(async (req, res) => {
  const order = payments.getOrder.get(req.query.order);
  if (order && order.buyer_id === req.user.id && payments.stripe && req.query.session_id) {
    const confirmed = await payments.confirmStripeSession(String(req.query.session_id)).catch(() => null);
    if (confirmed?.status === 'paid') {
      flash(req, 'success', req.t('checkout.thanks'));
      return res.redirect('/library');
    }
  }
  flash(req, 'info', req.t('checkout.processing'));
  res.redirect('/library');
}));

router.get('/library', requireLogin, (req, res) => {
  const items = db.prepare(`
    SELECT m.*, u.name AS designer_name, u.username AS designer_username, MAX(o.paid_at) AS bought_at,
      (SELECT path FROM model_images i WHERE i.model_id = m.id ORDER BY position LIMIT 1) AS cover
    FROM orders o JOIN models m ON m.id = o.model_id JOIN users u ON u.id = m.designer_id
    WHERE o.buyer_id = ? AND o.status = 'paid'
    GROUP BY m.id ORDER BY bought_at DESC`).all(req.user.id);
  res.render('library', {
    title: req.t('library.title'),
    items: items.map((m) => ({ ...m, coverUrl: m.cover ? publicUrl(m.cover) : null })),
  });
});

router.get('/download/:id', requireLogin, (req, res, next) => {
  const model = getModel.get(req.params.id);
  if (!model) return next();
  if (!payments.ownsModel(req.user.id, model) && !req.user.is_admin) {
    return res.status(403).render('error', { title: '403', message: req.t('err.403') });
  }
  if (!fs.existsSync(model.file_path)) return next();
  if (model.designer_id !== req.user.id) db.prepare('UPDATE models SET downloads = downloads + 1 WHERE id = ?').run(model.id);
  res.download(model.file_path, model.file_name);
});

module.exports = router;

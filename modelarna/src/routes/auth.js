const express = require('express');
const bcrypt = require('bcryptjs');
const config = require('../config');
const { db } = require('../db');
const { flash, requireLogin, rateLimit, ah } = require('../middleware');
const { COUNTRIES } = require('../countries');

const router = express.Router();
const limiter = rateLimit({ windowMs: 10 * 60 * 1000, max: 20 });

const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
const USERNAME_RE = /^[a-z0-9][a-z0-9-]{2,29}$/;

/** Only allow redirects to local paths. */
const safeNext = (n) => (typeof n === 'string' && n.startsWith('/') && !n.startsWith('//') ? n : '/');

function login(req, user, cb) {
  req.session.regenerate((err) => {
    if (err) return cb(err);
    req.session.userId = user.id;
    req.session.locale = req.locale;
    cb();
  });
}

router.get('/register', (req, res) => {
  res.render('register', { title: req.t('auth.registerTitle'), form: { designer: req.query.designer === '1' }, error: null });
});

router.post('/register', limiter, ah(async (req, res, next) => {
  const form = {
    email: String(req.body.email || '').trim().toLowerCase(),
    name: String(req.body.name || '').trim().slice(0, 60),
    username: String(req.body.username || '').trim().toLowerCase(),
    password: String(req.body.password || ''),
    designer: req.body.designer === 'on',
  };
  const fail = (key) => res.status(400).render('register', { title: req.t('auth.registerTitle'), form, error: req.t(key) });

  if (!EMAIL_RE.test(form.email) || !form.name || !USERNAME_RE.test(form.username)) return fail('auth.invalid');
  if (form.password.length < 8) return fail('auth.weakPassword');
  if (db.prepare('SELECT 1 FROM users WHERE email = ?').get(form.email)) return fail('auth.emailTaken');
  if (db.prepare('SELECT 1 FROM users WHERE username = ?').get(form.username)) return fail('auth.usernameTaken');

  const hash = await bcrypt.hash(form.password, 11);
  const isFirstUser = !db.prepare('SELECT 1 FROM users LIMIT 1').get();
  const isAdmin = isFirstUser || (config.adminEmail && form.email === config.adminEmail) ? 1 : 0;
  const { lastInsertRowid } = db.prepare(
    'INSERT INTO users (email, password_hash, name, username, is_designer, is_admin) VALUES (?, ?, ?, ?, ?, ?)'
  ).run(form.email, hash, form.name, form.username, form.designer ? 1 : 0, isAdmin);

  login(req, { id: Number(lastInsertRowid) }, (err) => {
    if (err) return next(err);
    flash(req, 'success', req.t('auth.welcome', { name: form.name }));
    res.redirect(form.designer ? '/dashboard' : safeNext(req.body.next));
  });
}));

router.get('/login', (req, res) => {
  res.render('login', { title: req.t('auth.loginTitle'), email: '', next: safeNext(req.query.next), error: null });
});

router.post('/login', limiter, ah(async (req, res, next) => {
  const email = String(req.body.email || '').trim().toLowerCase();
  const user = db.prepare('SELECT * FROM users WHERE email = ?').get(email);
  const ok = user && (await bcrypt.compare(String(req.body.password || ''), user.password_hash));
  if (!ok) {
    return res.status(401).render('login', {
      title: req.t('auth.loginTitle'), email, next: safeNext(req.body.next), error: req.t('auth.badLogin'),
    });
  }
  login(req, user, (err) => {
    if (err) return next(err);
    flash(req, 'success', req.t('auth.welcome', { name: user.name }));
    res.redirect(safeNext(req.body.next));
  });
}));

router.post('/logout', (req, res, next) => {
  const locale = req.locale;
  req.session.regenerate((err) => {
    if (err) return next(err);
    req.session.locale = locale;
    flash(req, 'info', req.t('auth.loggedOut'));
    res.redirect('/');
  });
});

router.get('/account', requireLogin, (req, res) => {
  res.render('account', { title: req.t('account.title'), countries: COUNTRIES(req.locale) });
});

router.post('/account', requireLogin, (req, res) => {
  const countryCodes = new Set(COUNTRIES('en').map((c) => c.code));
  const country = countryCodes.has(req.body.country) ? req.body.country : '';
  db.prepare('UPDATE users SET name = ?, bio = ?, country = ?, payout_info = ?, is_designer = ? WHERE id = ?').run(
    String(req.body.name || req.user.name).trim().slice(0, 60) || req.user.name,
    String(req.body.bio || '').slice(0, 1000),
    country,
    String(req.body.payout_info || '').slice(0, 300),
    req.body.is_designer === 'on' || req.user.is_designer ? 1 : 0,
    req.user.id
  );
  flash(req, 'success', req.t('account.saved'));
  res.redirect('/account');
});

module.exports = router;

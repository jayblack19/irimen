const crypto = require('node:crypto');
const config = require('./config');
const { db } = require('./db');
const { LOCALES, translate, fromAcceptLanguage } = require('./i18n');
const util = require('./util');

const getUser = db.prepare('SELECT * FROM users WHERE id = ?');

/** Load the user, locale, CSRF token and view helpers for every request. */
function locals(req, res, next) {
  if (req.query.lang && LOCALES[req.query.lang]) req.session.locale = req.query.lang;
  const locale = req.session.locale || fromAcceptLanguage(req.get('accept-language'));
  req.locale = locale;
  req.t = (key, vars) => translate(locale, key, vars);

  req.user = req.session.userId ? getUser.get(req.session.userId) : null;
  if (req.session.userId && !req.user) delete req.session.userId;

  if (!req.session.csrf) req.session.csrf = crypto.randomBytes(24).toString('hex');

  Object.assign(res.locals, {
    user: req.user,
    locale,
    locales: LOCALES,
    t: req.t,
    csrf: req.session.csrf,
    config,
    path: req.path,
    url: req.originalUrl,
    money: (cents) => util.formatMoney(cents, locale),
    price: (cents) => (cents > 0 ? util.formatMoney(cents, locale) : req.t('price.free')),
    date: (d) => util.formatDate(d, locale),
    bytes: util.formatBytes,
    flash: req.session.flash || [],
    langUrl: (code) => {
      const u = new URL(req.originalUrl, 'http://x');
      u.searchParams.set('lang', code);
      return u.pathname + u.search;
    },
  });
  delete req.session.flash;
  next();
}

function flash(req, type, message) {
  (req.session.flash ||= []).push({ type, message });
}

/** Reject state-changing requests without a valid CSRF token. Multipart forms pass it in the query string. */
function csrf(req, res, next) {
  if (['GET', 'HEAD', 'OPTIONS'].includes(req.method)) return next();
  const token = req.body?._csrf || req.query._csrf || req.get('x-csrf-token');
  const expected = req.session.csrf;
  if (token && expected && token.length === expected.length &&
      crypto.timingSafeEqual(Buffer.from(token), Buffer.from(expected))) return next();
  res.status(403).render('error', { title: '403', message: req.t('err.csrf') });
}

function requireLogin(req, res, next) {
  if (req.user) return next();
  flash(req, 'info', req.t('auth.needLogin'));
  res.redirect(`/login?next=${encodeURIComponent(req.originalUrl)}`);
}

function requireDesigner(req, res, next) {
  if (!req.user) return requireLogin(req, res, next);
  if (req.user.is_designer) return next();
  flash(req, 'info', req.t('dash.notDesigner'));
  res.redirect('/account');
}

function requireAdmin(req, res, next) {
  if (req.user?.is_admin) return next();
  res.status(403).render('error', { title: '403', message: req.t('err.403') });
}

function securityHeaders(req, res, next) {
  res.set({
    'X-Content-Type-Options': 'nosniff',
    'X-Frame-Options': 'DENY',
    'Referrer-Policy': 'strict-origin-when-cross-origin',
  });
  next();
}

/** Very small in-memory rate limiter (per IP + key). */
function rateLimit({ windowMs, max }) {
  const hits = new Map();
  setInterval(() => hits.clear(), windowMs).unref();
  return (req, res, next) => {
    const key = req.ip;
    const n = (hits.get(key) || 0) + 1;
    hits.set(key, n);
    if (n > max) {
      flash(req, 'error', req.t('auth.tooMany'));
      return res.redirect('back');
    }
    next();
  };
}

/** Wrap async route handlers so errors reach the error handler. */
const ah = (fn) => (req, res, next) => Promise.resolve(fn(req, res, next)).catch(next);

module.exports = { locals, flash, csrf, requireLogin, requireDesigner, requireAdmin, securityHeaders, rateLimit, ah };

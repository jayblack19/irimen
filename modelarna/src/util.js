const crypto = require('node:crypto');
const config = require('./config');

const CATEGORIES = ['toys', 'home', 'art', 'gadgets', 'tools', 'fashion', 'miniatures', 'cosplay', 'education', 'parts', 'other'];
const LICENSES = ['personal', 'commercial', 'cc-by', 'cc-by-nc'];

const intlLocale = { en: 'en-US', cs: 'cs-CZ' };

function formatMoney(cents, locale = 'en', currency = config.currency) {
  return new Intl.NumberFormat(intlLocale[locale] || locale, { style: 'currency', currency }).format(cents / 100);
}

function formatDate(sqlDate, locale = 'en') {
  if (!sqlDate) return '';
  const d = new Date(sqlDate.replace(' ', 'T') + 'Z');
  return new Intl.DateTimeFormat(intlLocale[locale] || locale, { dateStyle: 'medium' }).format(d);
}

function formatBytes(n) {
  if (n < 1024) return `${n} B`;
  if (n < 1024 ** 2) return `${(n / 1024).toFixed(0)} kB`;
  return `${(n / 1024 ** 2).toFixed(1)} MB`;
}

function slugify(text) {
  const base = text
    .normalize('NFKD')
    .replace(/[̀-ͯ]/g, '')
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
    .slice(0, 60);
  return `${base || 'model'}-${crypto.randomBytes(3).toString('hex')}`;
}

/** Parse a decimal price string ("12,50" or "12.50") into minor units. */
function parsePriceCents(input) {
  const n = Number(String(input ?? '').replace(',', '.').trim() || '0');
  if (!Number.isFinite(n) || n < 0) return null;
  return Math.round(n * 100);
}

/** Split a sale between the platform and the designer. */
function splitAmount(amountCents) {
  const platform = Math.round((amountCents * config.platformFeePercent) / 100);
  return { platform, designer: amountCents - platform };
}

module.exports = { CATEGORIES, LICENSES, formatMoney, formatDate, formatBytes, slugify, parsePriceCents, splitAmount };

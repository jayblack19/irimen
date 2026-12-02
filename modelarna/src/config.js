const path = require('node:path');

const ROOT = path.join(__dirname, '..');

const config = {
  siteName: process.env.SITE_NAME || 'PrintMarket',
  port: Number(process.env.PORT) || 3000,
  baseUrl: (process.env.BASE_URL || `http://localhost:${Number(process.env.PORT) || 3000}`).replace(/\/$/, ''),
  sessionSecret: process.env.SESSION_SECRET || 'dev-secret-change-me',
  platformFeePercent: Math.min(100, Math.max(0, Number(process.env.PLATFORM_FEE_PERCENT ?? 20))),
  currency: (process.env.CURRENCY || 'EUR').toUpperCase(),
  stripeAutomaticTax: process.env.STRIPE_AUTOMATIC_TAX === 'true',
  adminEmail: (process.env.ADMIN_EMAIL || '').trim().toLowerCase(),
  stripeSecretKey: process.env.STRIPE_SECRET_KEY || '',
  stripeWebhookSecret: process.env.STRIPE_WEBHOOK_SECRET || '',
  dataDir: process.env.DATA_DIR || path.join(ROOT, 'data'),
  uploadDir: process.env.UPLOAD_DIR || path.join(ROOT, 'uploads'),
  maxModelFileMb: Number(process.env.MAX_MODEL_FILE_MB) || 200,
  maxImageMb: 10,
  production: process.env.NODE_ENV === 'production',
};

config.demoPayments = !config.stripeSecretKey;
// Nejnižší placená cena v hlavní jednotce měny (Stripe má minimální částku platby).
config.minPrice = Number(process.env.MIN_PRICE) || ({ CZK: 20, JPY: 100, HUF: 200 }[config.currency] ?? 1);

if (config.production && config.sessionSecret === 'dev-secret-change-me') {
  throw new Error('V produkci musíš nastavit SESSION_SECRET.');
}

module.exports = config;

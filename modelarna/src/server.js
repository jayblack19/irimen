const path = require('node:path');
const express = require('express');
const session = require('express-session');
const config = require('./config');
const SqliteStore = require('./session-store');
const mw = require('./middleware');
const payments = require('./payments');
const { dirs } = require('./uploads');

const app = express();
app.set('view engine', 'ejs');
app.set('views', path.join(__dirname, '..', 'views'));
app.set('trust proxy', 1);
app.disable('x-powered-by');

app.use(mw.securityHeaders);

// Stripe webhook needs the raw body, so it goes before the body parsers.
app.post('/webhooks/stripe', express.raw({ type: 'application/json' }), (req, res) => {
  if (!payments.stripe || !config.stripeWebhookSecret) return res.sendStatus(404);
  let event;
  try {
    event = payments.stripe.webhooks.constructEvent(req.body, req.get('stripe-signature'), config.stripeWebhookSecret);
  } catch (err) {
    return res.status(400).send(`Webhook error: ${err.message}`);
  }
  payments.handleStripeEvent(event);
  res.json({ received: true });
});

app.use('/static', express.static(path.join(__dirname, '..', 'public'), { maxAge: '7d' }));
app.use('/static/three', express.static(path.join(__dirname, '..', 'node_modules', 'three'), { maxAge: '30d' }));
app.use('/uploads/images', express.static(dirs.images, { maxAge: '30d' }));
app.use('/uploads/previews', express.static(dirs.previews, { maxAge: '30d' }));

app.use(express.urlencoded({ extended: false, limit: '200kb' }));
app.use(session({
  store: new SqliteStore(),
  secret: config.sessionSecret,
  name: 'sid',
  resave: false,
  saveUninitialized: false,
  cookie: { httpOnly: true, sameSite: 'lax', secure: config.baseUrl.startsWith('https'), maxAge: 30 * 24 * 3600 * 1000 },
}));
app.use(mw.locals);
app.use(mw.csrf);

app.use(require('./routes/public'));
app.use(require('./routes/auth'));
app.use(require('./routes/shop'));
app.use('/dashboard', require('./routes/dashboard'));
app.use('/admin', require('./routes/admin'));

app.use((req, res) => res.status(404).render('error', { title: '404', message: req.t('err.404') }));
// eslint-disable-next-line no-unused-vars
app.use((err, req, res, next) => {
  console.error(err);
  if (!res.locals.t) return res.status(500).send('Internal Server Error');
  res.status(500).render('error', { title: '500', message: req.t('err.500') });
});

if (require.main === module) {
  app.listen(config.port, () => {
    console.log(`Modelárna běží na ${config.baseUrl}`);
    console.log(config.demoPayments ? 'Platby: DEMO režim (bez Stripe klíče)' : 'Platby: Stripe');
    console.log(`Provize tržiště: ${config.platformFeePercent} %, měna: ${config.currency}`);
  });
}

module.exports = app;

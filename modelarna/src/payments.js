const config = require('./config');
const { db, tx } = require('./db');
const { splitAmount } = require('./util');

const stripe = config.stripeSecretKey ? require('stripe')(config.stripeSecretKey) : null;

const insertOrder = db.prepare(`
  INSERT INTO orders (buyer_id, model_id, designer_id, amount_cents, platform_fee_cents, designer_cents, currency, status, provider, paid_out_directly)
  VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`);
const setRef = db.prepare('UPDATE orders SET provider_ref = ? WHERE id = ?');
const getOrder = db.prepare('SELECT * FROM orders WHERE id = ?');
const getOrderByRef = db.prepare('SELECT * FROM orders WHERE provider_ref = ?');
const markPaidStmt = db.prepare(
  "UPDATE orders SET status = 'paid', paid_at = datetime('now') WHERE id = ? AND status != 'paid'"
);
const ownsStmt = db.prepare("SELECT 1 FROM orders WHERE buyer_id = ? AND model_id = ? AND status = 'paid' LIMIT 1");

function ownsModel(userId, model) {
  if (!userId) return false;
  if (model.designer_id === userId) return true;
  return !!ownsStmt.get(userId, model.id);
}

function createOrder({ buyer, model, designer, provider, status = 'pending' }) {
  const { platform, designer: designerCents } = splitAmount(model.price_cents);
  const direct = provider === 'stripe' && designer.stripe_ready && designer.stripe_account_id ? 1 : 0;
  const { lastInsertRowid } = insertOrder.run(
    buyer.id, model.id, designer.id, model.price_cents, platform, designerCents,
    config.currency, status, provider, direct
  );
  return getOrder.get(lastInsertRowid);
}

function markPaid(orderId) {
  return markPaidStmt.run(orderId).changes > 0;
}

/**
 * Start a Stripe Checkout session. If the designer finished Stripe Connect onboarding,
 * the payment is split automatically (destination charge + application fee = your commission).
 * Otherwise the whole amount lands on the platform account and the designer's share is
 * tracked as a balance for manual payout.
 */
async function startStripeCheckout({ order, model, buyer, designer, locale, imageUrl }) {
  const params = {
    mode: 'payment',
    customer_email: buyer.email,
    client_reference_id: String(order.id),
    locale: 'auto',
    line_items: [{
      quantity: 1,
      price_data: {
        currency: config.currency.toLowerCase(),
        unit_amount: order.amount_cents,
        product_data: {
          name: model.title,
          description: `Digital 3D model file by ${designer.name}`,
          ...(imageUrl ? { images: [imageUrl] } : {}),
          tax_code: 'txcd_10000000', // general electronically supplied services
        },
      },
    }],
    metadata: { order_id: String(order.id), model_id: String(model.id) },
    success_url: `${config.baseUrl}/checkout/success?order=${order.id}&session_id={CHECKOUT_SESSION_ID}&lang=${locale}`,
    cancel_url: `${config.baseUrl}/m/${model.slug}?cancelled=1`,
  };
  if (config.stripeAutomaticTax) {
    params.automatic_tax = { enabled: true };
    params.billing_address_collection = 'required';
  }
  if (order.paid_out_directly) {
    params.payment_intent_data = {
      application_fee_amount: order.platform_fee_cents,
      transfer_data: { destination: designer.stripe_account_id },
      metadata: { order_id: String(order.id) },
    };
  }
  const session = await stripe.checkout.sessions.create(params);
  setRef.run(session.id, order.id);
  return session.url;
}

/** Confirm a checkout session directly with Stripe (used on the success redirect). */
async function confirmStripeSession(sessionId) {
  const session = await stripe.checkout.sessions.retrieve(sessionId);
  const order = getOrderByRef.get(session.id);
  if (order && session.payment_status === 'paid') markPaid(order.id);
  return order ? getOrder.get(order.id) : null;
}

function handleStripeEvent(event) {
  if (['checkout.session.completed', 'checkout.session.async_payment_succeeded'].includes(event.type)) {
    const session = event.data.object;
    if (session.payment_status !== 'paid') return;
    const order = getOrderByRef.get(session.id);
    if (order) markPaid(order.id);
  }
  if (event.type === 'account.updated') {
    const acct = event.data.object;
    db.prepare('UPDATE users SET stripe_ready = ? WHERE stripe_account_id = ?')
      .run(acct.charges_enabled && acct.payouts_enabled ? 1 : 0, acct.id);
  }
}

/** Stripe Connect (Express) onboarding link for a designer. */
async function connectOnboardingUrl(user) {
  let accountId = user.stripe_account_id;
  if (!accountId) {
    const account = await stripe.accounts.create({
      type: 'express',
      email: user.email,
      ...(user.country ? { country: user.country } : {}),
      capabilities: { transfers: { requested: true } },
      business_profile: { product_description: '3D model designer selling digital files' },
      metadata: { user_id: String(user.id) },
    });
    accountId = account.id;
    db.prepare('UPDATE users SET stripe_account_id = ? WHERE id = ?').run(accountId, user.id);
  }
  const link = await stripe.accountLinks.create({
    account: accountId,
    refresh_url: `${config.baseUrl}/dashboard/payouts/connect`,
    return_url: `${config.baseUrl}/dashboard/payouts?return=1`,
    type: 'account_onboarding',
  });
  return link.url;
}

async function refreshConnectStatus(user) {
  if (!stripe || !user.stripe_account_id) return user.stripe_ready;
  const acct = await stripe.accounts.retrieve(user.stripe_account_id);
  const ready = acct.charges_enabled && acct.payouts_enabled ? 1 : 0;
  db.prepare('UPDATE users SET stripe_ready = ? WHERE id = ?').run(ready, user.id);
  return ready;
}

/** Designer totals: earnings, what was paid automatically by Stripe, and what we still owe. */
function designerBalance(designerId) {
  const row = db.prepare(`
    SELECT COUNT(*) AS sales,
           COALESCE(SUM(designer_cents), 0) AS earned,
           COALESCE(SUM(CASE WHEN paid_out_directly = 1 THEN designer_cents ELSE 0 END), 0) AS direct
    FROM orders WHERE designer_id = ? AND status = 'paid' AND amount_cents > 0`).get(designerId);
  const manual = db.prepare('SELECT COALESCE(SUM(amount_cents), 0) AS s FROM payouts WHERE designer_id = ?').get(designerId).s;
  return {
    sales: row.sales,
    earned: row.earned,
    paidOut: row.direct + manual,
    owed: row.earned - row.direct - manual,
  };
}

module.exports = {
  stripe, ownsModel, createOrder, markPaid, getOrder, startStripeCheckout, confirmStripeSession,
  handleStripeEvent, connectOnboardingUrl, refreshConnectStatus, designerBalance, tx,
};

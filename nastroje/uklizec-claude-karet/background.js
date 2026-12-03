// Uklízeč Claude karet – zavírá karty ve skupinách „Claude“, které se dlouho nehnuly.

const DEFAULTS = {
  enabled: true,
  idleMinutes: 45,      // po kolika minutách bez pohybu se karta zavře
  studioIdleMinutes: 180, // YouTube Studio (nahrávání) – mnohem delší limit
  keepPatterns: [       // tyto adresy se nikdy nezavřou
    "studio.youtube.com/*/livestreaming",
    "studio.youtube.com/live",
    "youtube.com/live_dashboard",
    "localhost",
    "127.0.0.1"
  ]
};

const ALARM = "uklid";
const CHECK_EVERY_MIN = 5;

async function settings() {
  const s = await chrome.storage.local.get(DEFAULTS);
  return { ...DEFAULTS, ...s };
}

// --- sledování posledního pohybu karty ---------------------------------
async function getActivity() {
  const { activity = {} } = await chrome.storage.session.get("activity");
  return activity;
}
async function touch(tabId) {
  const activity = await getActivity();
  activity[tabId] = Date.now();
  await chrome.storage.session.set({ activity });
}
async function forget(tabId) {
  const activity = await getActivity();
  delete activity[tabId];
  await chrome.storage.session.set({ activity });
}

chrome.tabs.onUpdated.addListener((tabId, info) => {
  if (info.url || info.status || info.title || info.audible !== undefined || info.groupId !== undefined) touch(tabId);
});
chrome.tabs.onActivated.addListener(({ tabId }) => touch(tabId));
chrome.tabs.onCreated.addListener((tab) => touch(tab.id));
chrome.tabs.onRemoved.addListener((tabId) => forget(tabId));

// --- pravidla ------------------------------------------------------------
function isClaudeGroup(group) {
  return !!group && /claude/i.test(group.title || "");
}

function patternToRegex(p) {
  const esc = p.trim().replace(/[.+?^${}()|[\]\\]/g, "\\$&").replace(/\*/g, ".*");
  return new RegExp(esc, "i");
}

function isProtected(tab, s) {
  if (tab.pinned) return "připnutá";
  if (tab.audible) return "hraje zvuk";
  if (tab.active) return "právě otevřená";
  if (tab.status === "loading") return "načítá se";
  const url = tab.url || tab.pendingUrl || "";
  if (s.keepPatterns.some((p) => p.trim() && patternToRegex(p).test(url))) return "chráněná adresa";
  // YouTube Studio během nahrávání ukazuje procenta v názvu karty
  if (/studio\.youtube\.com/i.test(url) && /\d+\s?%|nahráv|upload/i.test(tab.title || "")) return "probíhá nahrávání";
  return null;
}

function idleLimitMs(tab, s) {
  const url = tab.url || "";
  const min = /studio\.youtube\.com/i.test(url) ? s.studioIdleMinutes : s.idleMinutes;
  return min * 60 * 1000;
}

// Vrátí seznam karet ve skupinách Claude s informací, zda se dají zavřít.
async function scan(force) {
  const s = await settings();
  const groups = await chrome.tabGroups.query({});
  const claudeGroupIds = new Set(groups.filter(isClaudeGroup).map((g) => g.id));
  const tabs = await chrome.tabs.query({});
  const activity = await getActivity();
  const now = Date.now();
  const out = [];
  let changed = false;
  for (const tab of tabs) {
    if (!claudeGroupIds.has(tab.groupId)) continue;
    // kartu, kterou ještě neznáme (např. po restartu prohlížeče), začneme měřit od teď
    if (!activity[tab.id]) { activity[tab.id] = now; changed = true; }
    const idle = now - activity[tab.id];
    const reason = isProtected(tab, s);
    const close = !reason && (force || idle >= idleLimitMs(tab, s));
    out.push({ tab, idle, reason, close });
  }
  if (changed) await chrome.storage.session.set({ activity });
  return out;
}

async function cleanup(force = false) {
  const s = await settings();
  if (!force && !s.enabled) return { closed: 0 };
  const list = await scan(force);
  const ids = list.filter((x) => x.close).map((x) => x.tab.id);
  if (ids.length) await chrome.tabs.remove(ids);
  const { stats = { total: 0 } } = await chrome.storage.local.get("stats");
  stats.total += ids.length;
  stats.last = Date.now();
  stats.lastClosed = ids.length;
  await chrome.storage.local.set({ stats });
  await updateBadge();
  return { closed: ids.length, kept: list.length - ids.length };
}

async function updateBadge() {
  try {
    const groups = await chrome.tabGroups.query({});
    const ids = new Set(groups.filter(isClaudeGroup).map((g) => g.id));
    const tabs = await chrome.tabs.query({});
    const n = tabs.filter((t) => ids.has(t.groupId)).length;
    await chrome.action.setBadgeBackgroundColor({ color: n > 10 ? "#c0392b" : "#d68910" });
    await chrome.action.setBadgeText({ text: n ? String(n) : "" });
  } catch (e) { /* nic */ }
}

// --- plánování -----------------------------------------------------------
function ensureAlarm() {
  chrome.alarms.get(ALARM, (a) => {
    if (!a) chrome.alarms.create(ALARM, { periodInMinutes: CHECK_EVERY_MIN, delayInMinutes: 1 });
  });
}
chrome.runtime.onInstalled.addListener(() => { ensureAlarm(); updateBadge(); });
chrome.runtime.onStartup.addListener(() => { ensureAlarm(); updateBadge(); });
chrome.alarms.onAlarm.addListener((a) => { if (a.name === ALARM) cleanup(false); });
chrome.tabGroups.onUpdated.addListener(updateBadge);
chrome.tabs.onRemoved.addListener(updateBadge);
chrome.tabs.onCreated.addListener(updateBadge);

// --- komunikace s oknem rozšíření ---------------------------------------
chrome.runtime.onMessage.addListener((msg, _sender, reply) => {
  (async () => {
    if (msg.type === "status") {
      const list = await scan(false);
      reply({
        total: list.length,
        willClose: list.filter((x) => x.close).length,
        protectedCount: list.filter((x) => x.reason).length,
        settings: await settings(),
        stats: (await chrome.storage.local.get("stats")).stats || { total: 0 }
      });
    } else if (msg.type === "cleanNow") {
      reply(await cleanup(true));
    } else if (msg.type === "save") {
      await chrome.storage.local.set(msg.settings);
      reply({ ok: true });
    }
  })();
  return true;
});

ensureAlarm();
updateBadge();

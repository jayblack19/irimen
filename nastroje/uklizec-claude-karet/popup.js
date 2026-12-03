const $ = (id) => document.getElementById(id);

function karet(n) { return n === 1 ? "kartu" : n >= 2 && n <= 4 ? "karty" : "karet"; }

function load() {
  chrome.runtime.sendMessage({ type: "status" }, (r) => {
    if (!r) return;
    $("total").textContent = r.total;
    $("detail").textContent = `chráněných: ${r.protectedCount}, k zavření při příštím úklidu: ${r.willClose}`;
    $("enabled").checked = r.settings.enabled;
    $("idle").value = r.settings.idleMinutes;
    $("stats").textContent = `Celkem už uklizeno: ${r.stats.total} ${karet(r.stats.total)}.`;
  });
}

$("clean").addEventListener("click", () => {
  chrome.runtime.sendMessage({ type: "cleanNow" }, (r) => {
    $("msg").textContent = r.closed ? `Zavřeno ${r.closed} ${karet(r.closed)}. ✔` : "Nebylo co zavírat.";
    load();
  });
});

function save() {
  const idle = Math.max(5, Math.min(1440, parseInt($("idle").value, 10) || 45));
  chrome.runtime.sendMessage({ type: "save", settings: { enabled: $("enabled").checked, idleMinutes: idle } }, load);
}
$("enabled").addEventListener("change", save);
$("idle").addEventListener("change", save);

load();

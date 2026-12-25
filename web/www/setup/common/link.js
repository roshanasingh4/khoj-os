// "Link with a dashboard" widget: dashboard address, then a QR code tab and a
// pairing code tab. Used by first-boot setup and by Guardian settings.

import { api, normaliseDashboardUrl, normaliseCode, hostOf } from "./api.js";
import { t, applyI18n, mmss } from "./i18n.js";
import { qrSvg } from "./qr.js";
import { showError, clearError } from "./ui.js";

const POLL_MS = 2000;

const TEMPLATE = `
  <div class="field">
    <label for="lk-url" data-i18n="link.url.label"></label>
    <input id="lk-url" class="input" type="url" inputmode="url" autocomplete="off" autocapitalize="off" spellcheck="false"
      aria-describedby="lk-url-hint lk-url-err" data-testid="dashboard-url">
    <span id="lk-url-hint" class="hint" data-i18n="link.url.hint"></span>
    <span id="lk-url-err" class="field-error" aria-live="polite"></span>
  </div>
  <div class="tabs" role="tablist" data-i18n-attr="aria-label:link.tabs">
    <button type="button" class="tab" role="tab" id="lk-tab-qr" aria-controls="lk-panel-qr" aria-selected="true" data-i18n="link.tab.qr"></button>
    <button type="button" class="tab" role="tab" id="lk-tab-code" aria-controls="lk-panel-code" aria-selected="false" tabindex="-1" data-i18n="link.tab.code"></button>
  </div>
  <div class="msg msg-error" role="alert" id="lk-err"></div>
  <div class="msg msg-ok" role="status" id="lk-ok"></div>

  <div role="tabpanel" id="lk-panel-qr" aria-labelledby="lk-tab-qr" class="lk-panel">
    <div class="lk-qr-start">
      <button type="button" class="btn btn-primary" id="lk-qr-show" data-i18n="link.qr.show"></button>
    </div>
    <div class="lk-qr" hidden>
      <div class="lk-qr-tile" data-testid="qr"></div>
      <div class="lk-qr-text">
        <ol class="lk-steps">
          <li data-i18n="link.qr.s1"></li>
          <li data-i18n="link.qr.s2"></li>
          <li data-i18n="link.qr.s3"></li>
        </ol>
        <p class="lk-hint-wrap"><span data-i18n="link.qr.hint"></span>
          <strong class="lk-hint" data-testid="pairing-hint"></strong></p>
        <p class="lk-status" role="status" aria-live="polite" data-testid="qr-status"></p>
        <p class="lk-expiry muted small" aria-live="off" data-testid="qr-expiry"></p>
        <button type="button" class="btn" id="lk-qr-new" hidden data-i18n="link.qr.new"></button>
      </div>
    </div>
  </div>

  <div role="tabpanel" id="lk-panel-code" aria-labelledby="lk-tab-code" class="lk-panel" hidden>
    <div class="field">
      <label for="lk-code" data-i18n="link.code.label"></label>
      <input id="lk-code" class="input input-code" type="text" autocomplete="off" autocapitalize="characters" spellcheck="false"
        maxlength="11" placeholder="ABCD-2345" aria-describedby="lk-code-hint lk-code-err" data-testid="pairing-code">
      <span id="lk-code-hint" class="hint" data-i18n="link.code.hint"></span>
      <span id="lk-code-err" class="field-error" aria-live="polite"></span>
    </div>
    <button type="button" class="btn btn-primary" id="lk-code-go" data-i18n="link.code.submit"></button>
  </div>
`;

export function mountLink(root, { getPin, defaultUrl, onLinked, onBusy }) {
  root.innerHTML = TEMPLATE;
  applyI18n(root);
  const $ = (sel) => root.querySelector(sel);
  const urlInput = $("#lk-url");
  urlInput.value = defaultUrl || "https://";
  const errBox = $("#lk-err");
  const okBox = $("#lk-ok");
  let pollTimer = null, tickTimer = null, session = null, busy = false, done = false, statusKey = "", doneHost = "";
  const setStatus = (key) => { statusKey = key; $(".lk-status").textContent = key ? t(key) : ""; };

  const setBusy = (b) => { busy = b; if (onBusy) onBusy(b); };

  function readUrl() {
    const r = normaliseDashboardUrl(urlInput.value);
    const err = $("#lk-url-err");
    if (r.error) {
      err.textContent = t("link.url.err." + r.error);
      urlInput.setAttribute("aria-invalid", "true");
      urlInput.focus();
      return null;
    }
    err.textContent = "";
    urlInput.removeAttribute("aria-invalid");
    urlInput.value = r.url;
    return r;
  }

  // Tabs
  const tabs = [$("#lk-tab-qr"), $("#lk-tab-code")];
  function selectTab(i, focus) {
    tabs.forEach((tab, j) => {
      const on = i === j;
      tab.setAttribute("aria-selected", String(on));
      tab.tabIndex = on ? 0 : -1;
      root.querySelector("#" + tab.getAttribute("aria-controls")).hidden = !on;
    });
    if (focus) tabs[i].focus();
    clearError(errBox);
  }
  tabs.forEach((tab, i) => {
    tab.addEventListener("click", () => selectTab(i, false));
    tab.addEventListener("keydown", (e) => {
      let n = null;
      if (e.key === "ArrowRight" || e.key === "ArrowLeft") n = (i + 1) % 2;
      if (e.key === "Home") n = 0;
      if (e.key === "End") n = 1;
      if (n !== null) { e.preventDefault(); selectTab(n, true); }
    });
  });

  // QR flow
  function stopQr() {
    clearInterval(pollTimer); clearInterval(tickTimer);
    pollTimer = tickTimer = null;
  }
  function renderExpiry() {
    if (!session) return;
    const left = (session.expiresAt - Date.now()) / 1000;
    if (left <= 0) { expire(); return; }
    $(".lk-expiry").textContent = t("link.qr.expires", { time: mmss(left) });
  }
  function expire(failed) {
    stopQr();
    const qr = $(".lk-qr");
    qr.classList.add("is-expired");
    setStatus(failed ? "link.qr.failed" : "link.qr.expired");
    $(".lk-expiry").textContent = "";
    $("#lk-qr-new").hidden = false;
    session = null;
  }
  async function startQr() {
    if (busy) return;
    const u = readUrl();
    if (!u) return;
    clearError(errBox);
    stopQr();
    setBusy(true);
    const btn = $("#lk-qr-show");
    btn.textContent = t("link.qr.making");
    btn.disabled = true;
    const r = await api("POST", "/v1/link/start", { dashboard_url: u.url, guardian_pin: getPin() });
    setBusy(false);
    btn.disabled = false;
    btn.textContent = t("link.qr.show");
    if (!r.ok || !r.data || !r.data.qr_payload) {
      showError(errBox, r.ok ? { kind: "generic", error: "bad_response" } : r);
      return;
    }
    session = { url: u.url, host: u.host, expiresAt: Date.parse(r.data.expires_at) || Date.now() + 10 * 60000 };
    $(".lk-qr-start").hidden = true;
    const qr = $(".lk-qr");
    qr.hidden = false;
    qr.classList.remove("is-expired");
    $(".lk-qr-tile").innerHTML = qrSvg(r.data.qr_payload, { label: t("link.qr.alt") });
    $(".lk-qr-tile").dataset.payload = r.data.qr_payload;
    $(".lk-hint").textContent = r.data.pairing_hint || "";
    $(".lk-hint-wrap").hidden = !r.data.pairing_hint;
    setStatus("link.qr.waiting");
    $("#lk-qr-new").hidden = true;
    root.classList.add("is-qr");
    renderExpiry();
    requestAnimationFrame(() => $(".lk-qr-text").scrollIntoView({ block: "nearest" }));
    tickTimer = setInterval(renderExpiry, 1000);
    pollTimer = setInterval(poll, POLL_MS);
  }
  async function poll() {
    if (!session) return;
    const r = await api("GET", "/v1/link/status");
    if (!session || !r.ok || !r.data) return; // keep trying; expiry timer ends it
    if (r.data.state === "linked") finish(session.host);
    else if (r.data.state === "expired") expire(false);
    else if (r.data.state === "error") expire(true);
  }
  $("#lk-qr-show").addEventListener("click", startQr);
  $("#lk-qr-new").addEventListener("click", async () => {
    await startQr();
    if (session) $(".lk-qr-tile").focus?.();
  });

  // Code flow
  const codeInput = $("#lk-code");
  codeInput.addEventListener("input", () => {
    const raw = codeInput.value.toUpperCase().replace(/[^A-Z0-9]/g, "").slice(0, 8);
    codeInput.value = raw.length > 4 ? raw.slice(0, 4) + "-" + raw.slice(4) : raw;
  });
  codeInput.addEventListener("keydown", (e) => { if (e.key === "Enter") { e.preventDefault(); submitCode(); } });
  async function submitCode() {
    if (busy) return;
    const u = readUrl();
    if (!u) return;
    const code = normaliseCode(codeInput.value);
    const cerr = $("#lk-code-err");
    if (!code) {
      cerr.textContent = t("link.code.err.format");
      codeInput.setAttribute("aria-invalid", "true");
      codeInput.focus();
      return;
    }
    cerr.textContent = "";
    codeInput.removeAttribute("aria-invalid");
    clearError(errBox);
    const btn = $("#lk-code-go");
    btn.disabled = true;
    btn.textContent = t("link.code.linking");
    setBusy(true);
    const r = await api("POST", "/v1/link/code", { dashboard_url: u.url, pairing_code: code, guardian_pin: getPin() });
    let linked = r.ok && (!r.data || !r.data.state || r.data.state === "linked");
    if (r.ok && r.data && r.data.state === "waiting") {
      for (let i = 0; i < 30 && !linked; i++) {
        await new Promise((res) => setTimeout(res, POLL_MS));
        const s = await api("GET", "/v1/link/status");
        if (s.ok && s.data && s.data.state === "linked") linked = true;
        if (s.ok && s.data && (s.data.state === "error" || s.data.state === "expired")) break;
      }
    }
    setBusy(false);
    btn.disabled = false;
    btn.textContent = t("link.code.submit");
    if (linked) finish(u.host);
    else if (!r.ok) {
      showError(errBox, r);
      if (r.kind === "code_invalid") codeInput.focus();
    } else showError(errBox, { kind: "code_invalid" });
  }
  $("#lk-code-go").addEventListener("click", submitCode);

  function finish(host) {
    if (done) return;
    done = true;
    stopQr();
    doneHost = host;
    okBox.textContent = t("link.done", { host });
    root.querySelectorAll("button, input").forEach((el) => { el.disabled = true; });
    onLinked(host);
  }

  return {
    destroy() { stopQr(); },
    relabel() {
      applyI18n(root);
      if (statusKey) setStatus(statusKey);
      if (doneHost) okBox.textContent = t("link.done", { host: doneHost });
      renderExpiry();
    },
    focusFirst() { urlInput.focus(); },
  };
}

export { hostOf };

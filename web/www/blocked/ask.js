// "Ask for more time" on the time-over screen. The request goes to the
// Requests service on this computer (requests/, through khoj-web at
// /api/requests/v1/*), which sends it to the guardian's dashboard; the
// guardian answers on the dashboard or from the push notification. When
// the answer is yes, policyd allows the computer again and blocked.js goes
// home. The button stays hidden when there is no Requests service, the
// computer is not linked, or a guardian locked it (docs/contracts.md,
// "Guardian notifications").
import { t, onLangChange } from "/setup/common/i18n.js";

const BASE = "/api/requests/v1/requests";
const $ = (s) => document.querySelector(s);

async function call(method, path, body) {
  try {
    const res = await fetch(BASE + path, {
      method, cache: "no-store",
      headers: body ? { "Content-Type": "application/json" } : {},
      body: body ? JSON.stringify(body) : undefined,
    });
    let data = null;
    try { data = await res.json(); } catch (_) { data = null; }
    return { ok: res.ok, status: res.status, data };
  } catch (_) {
    return { ok: false, status: 0, data: null };
  }
}

export function initAsk({ locked }) {
  const box = $("#ask-box"), btn = $("#ask"), choices = $("#ask-choices"), status = $("#ask-status");
  if (!box) return;
  let open = null;      // the open more_time request, if any
  let state = "";       // status key shown
  let canAsk = false;

  const show = () => {
    const hide = locked() || (!canAsk && !open && !state);
    box.hidden = hide;
    btn.hidden = !!open || !canAsk;
    if (btn.hidden) { choices.hidden = true; btn.setAttribute("aria-expanded", "false"); }
    let key = state;
    if (open && open.state === "pending") {
      // Requests' relay: queued (not sent yet), sent, local (no dashboard:
      // a grown-up decides here) or refused.
      key = { queued: "b.ask.offline", local: "b.ask.inPerson", refused: "b.ask.failed" }[open.relay] || "b.ask.waiting";
    }
    status.textContent = key ? t(key, { minutes: open ? open.minutes : "" }) : "";
  };

  async function refresh() {
    const had = !!open;
    const r = await call("GET", "?kind=more_time");
    if (!r.ok || !r.data) { canAsk = false; open = null; show(); return; }
    const reqs = Array.isArray(r.data.requests) ? r.data.requests : [];
    const mine = reqs.filter((q) => q.kind === "more_time").sort((a, b) => String(b.created_at).localeCompare(String(a.created_at)));
    const latest = mine[0] || null;
    open = latest && latest.state === "pending" ? latest : null;
    canAsk = !!r.data.can_ask;
    if (latest && latest.state === "denied" && Date.now() - Date.parse(latest.decided_at || 0) < 30 * 60e3) state = "b.ask.denied";
    else if (latest && latest.state === "approved") state = "b.ask.approved";
    else if (latest && latest.state === "expired" && had) state = "b.ask.expired";
    else if (open) state = "";
    show();
  }

  btn.addEventListener("click", () => {
    const opening = choices.hidden;
    choices.hidden = !opening;
    btn.setAttribute("aria-expanded", String(opening));
    if (opening) choices.querySelector("button").focus();
  });
  for (const b of choices.querySelectorAll("button[data-min]")) {
    b.addEventListener("click", async () => {
      for (const x of choices.querySelectorAll("button")) x.disabled = true;
      const r = await call("POST", "", { kind: "more_time", minutes: Number(b.dataset.min) });
      for (const x of choices.querySelectorAll("button")) x.disabled = false;
      choices.hidden = true;
      btn.setAttribute("aria-expanded", "false");
      if (r.ok && r.data && r.data.request) { open = r.data.request; state = ""; }
      else if (r.status === 409 && r.data && r.data.error === "not_linked") { state = "b.ask.inPerson"; canAsk = false; }
      else if (r.status === 429) state = "b.ask.tooMany";
      else state = "b.ask.failed";
      show();
    });
  }
  onLangChange(show);
  refresh();
  setInterval(refresh, 10000);
}

// Thin client for the khoj-policyd HTTP API (docs/contracts.md), reached
// same-origin through khoj-web at /api/policyd/*.

const BASE = "/api/policyd";

export async function api(method, path, body) {
  let res;
  try {
    res = await fetch(BASE + path, {
      method,
      headers: body ? { "Content-Type": "application/json" } : {},
      body: body ? JSON.stringify(body) : undefined,
      cache: "no-store",
    });
  } catch (_) {
    return { ok: false, status: 0, error: "network", kind: "network" };
  }
  let data = null;
  try {
    const text = await res.text();
    data = text ? JSON.parse(text) : null;
  } catch (_) { data = null; }
  if (res.ok) return { ok: true, status: res.status, data };
  const error = (data && typeof data.error === "string" && data.error) || "http_" + res.status;
  const retryAfter = Number(data && data.retry_after) || Number(res.headers.get("Retry-After")) || 0;
  const attemptsLeft = data && Number.isInteger(data.attempts_left) ? data.attempts_left : null;
  const r = { ok: false, status: res.status, error, retryAfter, attemptsLeft, data };
  r.kind = errorKind(r);
  return r;
}

const PIN_CODES = new Set(["pin_wrong", "bad_pin", "wrong_pin", "invalid_pin", "unauthorized", "forbidden"]);

export function errorKind(r) {
  if (r.error === "network") return "network";
  if (r.status === 429 || r.error === "rate_limited" || r.error === "pin_locked") return "rate_limited";
  if (PIN_CODES.has(r.error) || r.status === 401 || r.status === 403) return "pin_wrong";
  if (r.error === "code_invalid") return "code_invalid";
  if (r.error === "dashboard_unreachable" || r.status === 502 || r.status === 504) return "dashboard_unreachable";
  if (["already_onboarded", "linked", "not_linked", "bad_request"].includes(r.error)) return r.error;
  if (r.status === 503) return "network";
  return "generic";
}

export const getState = () => api("GET", "/v1/state");

// Dashboard addresses: https only, plain http only for loopback (as in the
// browser's dashboard protocol). A bare host gets https:// in front.
export function normaliseDashboardUrl(raw) {
  let s = (raw || "").trim();
  if (!s || s === "https://" || s === "http://") return { error: "empty" };
  if (!/^[a-z][a-z0-9+.-]*:\/\//i.test(s)) s = "https://" + s;
  let u;
  try { u = new URL(s); } catch (_) { return { error: "invalid" }; }
  const host = u.hostname;
  const loopback = host === "localhost" || host === "127.0.0.1" || host === "[::1]";
  if (u.protocol === "http:" && !loopback) return { error: "insecure" };
  if (u.protocol !== "https:" && u.protocol !== "http:") return { error: "invalid" };
  if (u.username || u.password || u.search || u.hash) return { error: "invalid" };
  const labelOk = /^(?=.{1,253}$)([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)*$/i;
  const ipOk = /^\d{1,3}(\.\d{1,3}){3}$/.test(host) || host === "[::1]";
  if (!ipOk && !labelOk.test(host)) return { error: "invalid" };
  if (!ipOk && !loopback && !host.includes(".")) return { error: "invalid" };
  const path = u.pathname.replace(/\/+$/, "");
  return { url: u.origin + path, host: u.host };
}

export function hostOf(url) {
  try { return new URL(url).host; } catch (_) { return url || ""; }
}

// Pairing codes: 8 characters from the dashboard alphabet, shown ABCD-EFGH.
const CODE_ALPHABET = /^[ABCDEFGHJKMNPQRSTVWXYZ23456789]{8}$/;
export function normaliseCode(raw) {
  const s = (raw || "").toUpperCase().replace(/[\s-]/g, "");
  if (!CODE_ALPHABET.test(s)) return null;
  return s.slice(0, 4) + "-" + s.slice(4);
}

/**
 * Gin keeps no "waiting for a code" state the web app can ask about, so the
 * browser remembers the last code it asked for. That lets /register/sent
 * survive a reload (resend timer) and refuse a stale link (no pending code,
 * or the account already exists).
 */
const KEY = 'ht_pending_registration';
const CHANGED = 'ht-pending-registration';

/** Seconds before "Gửi lại mã" is offered again. */
export const RESEND_AFTER = 45;
/** Mirrors `auth.registration_code_ttl` (24h) in config/api/config.yaml. */
const CODE_TTL_MS = 24 * 60 * 60 * 1000;

type Pending = { email: string; sentAt: number };

const normalize = (email: string) => email.trim().toLowerCase();

export const savePending = (email: string) => {
  const pending: Pending = { sentAt: Date.now(), email: normalize(email) };
  localStorage.setItem(KEY, JSON.stringify(pending));
  window.dispatchEvent(new Event(CHANGED));
};

export const clearPending = () => {
  localStorage.removeItem(KEY);
  window.dispatchEvent(new Event(CHANGED));
};

/** For useSyncExternalStore: re-read when this tab or another one changes it. */
export const subscribePending = (onChange: () => void) => {
  window.addEventListener(CHANGED, onChange);
  window.addEventListener('storage', onChange);
  return () => {
    window.removeEventListener(CHANGED, onChange);
    window.removeEventListener('storage', onChange);
  };
};

export const pendingSnapshot = () => localStorage.getItem(KEY);

/** The pending code for this e-mail, or null when there is none or it expired. */
export const parsePending = (raw: null | string, email: string) => {
  try {
    const pending = JSON.parse(raw ?? 'null') as null | Pending;
    if (!pending || pending.email !== normalize(email)) return null;
    if (Date.now() - pending.sentAt > CODE_TTL_MS) return null;
    return pending;
  } catch {
    return null;
  }
};

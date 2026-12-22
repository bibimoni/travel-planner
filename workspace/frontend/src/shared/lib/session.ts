/**
 * The access token lives in memory only (Gin returns it in the response body;
 * the refresh token is an httpOnly cookie). `ht_session` is a readable flag
 * for the route guard in src/proxy.ts: it says "a session probably exists".
 */
export const SESSION_FLAG = 'ht_session';

let accessToken: null | string = null;

export const getAccessToken = () => accessToken;

export const setAccessToken = (token: null | string) => {
  accessToken = token;
};

export const markSignedIn = () => {
  if (typeof document === 'undefined') return;
  document.cookie = `${SESSION_FLAG}=1; path=/; samesite=lax; max-age=${60 * 60 * 24 * 30}`;
};

export const clearSession = () => {
  accessToken = null;
  if (typeof document === 'undefined') return;
  document.cookie = `${SESSION_FLAG}=; path=/; max-age=0`;
};

export const hasSessionFlag = () =>
  typeof document !== 'undefined' &&
  document.cookie.split('; ').some(c => c.startsWith(`${SESSION_FLAG}=`));

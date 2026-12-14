/**
 * The code page checks the code with Gin and hands it to the password page.
 * It lives in sessionStorage (this tab only, gone when it closes) because the
 * password request must send it again; Gin did not use it up when it checked.
 */
type Flow = 'reset' | 'register';

const key = (flow: Flow, email: string) =>
  `ht_code_${flow}_${email.trim().toLowerCase()}`;

export const saveAcceptedCode = (flow: Flow, email: string, code: string) =>
  sessionStorage.setItem(key(flow, email), code);

export const readAcceptedCode = (flow: Flow, email: string) =>
  sessionStorage.getItem(key(flow, email));

export const clearAcceptedCode = (flow: Flow, email: string) =>
  sessionStorage.removeItem(key(flow, email));

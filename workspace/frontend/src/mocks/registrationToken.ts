/**
 * Mock sign-up link token. Gin issues a random single-use token stored
 * server-side; the mock encodes the email in it so the link still works
 * after a page reload. The token `expired` simulates an expired link.
 *
 * No MSW import here: the "check your inbox" screen uses this in mock mode
 * to build the link the email would contain.
 */
export const mockRegistrationToken = (email: string) =>
  `mock.${btoa(encodeURIComponent(email)).replace(/=+$/, '')}`;

export const emailFromMockToken = (token: string) => {
  if (!token.startsWith('mock.')) return null;
  try {
    return decodeURIComponent(atob(token.slice(5)));
  } catch {
    return null;
  }
};

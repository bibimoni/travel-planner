/** Latest terms version; Gin rejects register/login whose accepted_terms_version differs. */
export const TERMS_VERSION =
  process.env.NEXT_PUBLIC_TERMS_VERSION ?? '2026-01-01';

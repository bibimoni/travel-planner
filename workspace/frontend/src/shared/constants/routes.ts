export const ROUTES = {
  HOME: '/',
  DASHBOARD: '/home',
  /** Later rounds (groups 06–11); nav links point here already. */
  EXPLORE: '/explore',
  FRIENDS: '/friends',
  COMMUNITY: '/community',
  TERMS_CONSENT: '/terms',
  INVITATIONS: '/invitations',
  INVITE_LINK: (code: string) => `/invite/${code}`,
  /** Static legal pages in public/legal (plain HTML, not Next routes). */
  LEGAL: {
    TERMS: '/legal/dieu-khoan-su-dung.html',
    PRIVACY: '/legal/chinh-sach-quyen-rieng-tu.html',
  },
  PROFILE: {
    INFO: '/profile/info',
    BANK: '/profile/bank',
    SECURITY: '/profile/security',
    PREFERENCES: '/profile/preferences',
  },
  ONBOARDING: {
    ROOT: '/onboarding',
    DONE: '/onboarding/done',
    REVIEW: '/onboarding/review',
    STEP: (step: number) => `/onboarding/${step}`,
  },
  TRIPS: {
    LIST: '/trips',
    NEW: '/trips/new',
    DETAIL: (tripId: string) => `/trips/${tripId}`,
    TAB: (tripId: string, tab: string) => `/trips/${tripId}?tab=${tab}`,
    PLAN: (tripId: string, planId: string) =>
      `/trips/${tripId}/plans/${planId}`,
    COMPARE: (tripId: string, a?: string, b?: string) =>
      `/trips/${tripId}/compare${a ? `?a=${a}${b ? `&b=${b}` : ''}` : ''}`,
  },
  AUTH: {
    LOGIN: '/login',
    SIGNUP: '/register',
    WELCOME: '/welcome',
    /** Sign-up step 2: "check your inbox". */
    SIGNUP_SENT: '/register/sent',
    RESET_PASSWORD: '/reset-password',
    FORGOT_PASSWORD: '/forgot-password',
    /** Sign-up step 3: page the email link opens (?token=…). */
    SIGNUP_COMPLETE: '/register/complete',
    FORGOT_PASSWORD_SENT: '/forgot-password/sent',
  },
} as const;

/** Routes that need a signed-in user (prefix match in src/proxy.ts). */
export const PROTECTED_PREFIXES = [
  '/home',
  '/friends',
  '/trips',
  '/profile',
  '/onboarding',
  '/invitations',
  '/welcome',
  '/terms',
];

/** Signed-in users are sent from these to the dashboard. */
export const GUEST_ONLY_PREFIXES = [
  '/login',
  '/register',
  '/forgot-password',
  '/reset-password',
];

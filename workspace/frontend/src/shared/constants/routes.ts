export const ROUTES = {
  HOME: '/',
  LOGOUT: '/logout',
  DASHBOARD: '/home',
  /** Later rounds (groups 06–11); nav links point here already. */
  EXPLORE: '/explore',
  FRIENDS: '/friends',
  COMMUNITY: '/community',
  TERMS_CONSENT: '/terms',
  INVITATIONS: '/invitations',
  NOTIFICATIONS: '/notifications',
  PROPOSALS: '/explore/proposals',
  PROPOSAL_NEW: '/explore/proposals/new',
  INVITE_LINK: (code: string) => `/invite/${code}`,
  REFERENCE_TRIP: (id: string) => `/community/${id}`,
  PROPOSAL: (id: string) => `/explore/proposals/${id}`,
  PUBLISH_REFERENCE: (tripId?: string) =>
    `/community/publish${tripId ? `?trip=${tripId}` : ''}`,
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
  AUTH: {
    LOGIN: '/login',
    SIGNUP: '/register',
    WELCOME: '/welcome',
    /** Sign-up step 2: enter the e-mailed code. */
    SIGNUP_SENT: '/register/sent',
    FORGOT_PASSWORD: '/forgot-password',
    /** Sign-up step 3: set a password, only after the code was accepted. */
    SIGNUP_PASSWORD: '/register/password',
    /** Reset step 3: set the new password, only after the code was accepted. */
    FORGOT_PASSWORD_NEW: '/forgot-password/new',
    /** Reset step 2: enter the e-mailed code. */
    FORGOT_PASSWORD_SENT: '/forgot-password/sent',
  },
  TRIPS: {
    LIST: '/trips',
    NEW: '/trips/new',
    DETAIL: (tripId: string) => `/trips/${tripId}`,
    /** A tab or sub-page of the trip screen: itinerary, map/…, members/invite, info, chat. */
    TAB: (tripId: string, tab: string) => `/trips/${tripId}/${tab}`,
    PLAN: (tripId: string, planId: string) =>
      `/trips/${tripId}/plans/${planId}`,
    LIVE: (tripId: string, adjustmentId?: string) =>
      `/trips/${tripId}/live${adjustmentId ? `?adjustment=${adjustmentId}` : ''}`,
    /** Sitemap: "So sánh hai phương án" under "Chi tiết phương án". */
    COMPARE: (tripId: string, a?: string, b?: string) =>
      a
        ? `/trips/${tripId}/plans/${a}/compare${b ? `?b=${b}` : ''}`
        : `/trips/${tripId}/compare`,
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
  '/explore',
  '/community',
  '/notifications',
];

/** Signed-in users are sent from these to the dashboard. */
export const GUEST_ONLY_PREFIXES = [
  '/login',
  '/register',
  '/forgot-password',
  '/reset-password',
];

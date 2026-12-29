/** Gin API paths, relative to NEXT_PUBLIC_API_URL (…/api/v1). */
export const ENDPOINTS = {
  HOME: '/home',
  BANKS: '/banks',
  TERMS_CURRENT: '/terms/current',
  UPLOADS: {
    IMAGE: '/uploads/images',
  },
  MATRIX: {
    LOGIN_TOKEN: '/matrix/login-token',
  },
  PLACES: {
    LIST: '/places',
    DETAIL: (id: string) => `/places/${id}`,
  },
  NOTIFICATIONS: {
    LIST: '/notifications',
    STREAM: '/notifications/stream',
    UNREAD_COUNT: '/notifications/unread-count',
    /** POST: returns it and marks it read (done by the server, UC-05-0014). */
    OPEN: (id: string) => `/notifications/${id}/open`,
  },
  INVITATIONS: {
    MINE: '/invitations',
    LINK: (code: string) => `/invite-links/${code}`,
    ACCEPT: (id: string) => `/invitations/${id}/accept`,
    DECLINE: (id: string) => `/invitations/${id}/decline`,
    JOIN_LINK: (code: string) => `/invite-links/${code}/join`,
  },
  COMMUNITY: {
    PROPOSALS: '/place-proposals',
    MY_PROPOSALS: '/place-proposals/mine',
    PUBLISHABLE: '/community/publishable-trips',
    REFERENCE_TRIPS: '/community/reference-trips',
    PROPOSAL: (id: string) => `/place-proposals/${id}`,
    REFERENCE_TRIP: (id: string) => `/community/reference-trips/${id}`,
    REFERENCE_USE: (id: string) => `/community/reference-trips/${id}/use`,
  },
  FRIENDS: {
    LIST: '/friends',
    SEARCH: '/users/search',
    REQUESTS: '/friends/requests',
    REMOVE: (userId: string) => `/friends/${userId}`,
    /** The id in these paths is the other person's user id. */
    CANCEL: (userId: string) => `/friends/requests/${userId}`,
    ACCEPT: (userId: string) => `/friends/requests/${userId}/accept`,
    DECLINE: (userId: string) => `/friends/requests/${userId}/decline`,
  },
  USERS: {
    ME: '/me',
    AVATAR: '/me/avatar',
    SESSIONS: '/me/sessions',
    PASSWORD: '/me/password',
    BANK: '/users/me/bank-account',
    CONTACTS: '/users/me/contacts',
    PREFERENCES: '/users/me/preferences',
    TOUR_DONE: '/users/me/tour-completed',
    TERMS_CONSENT: '/users/me/terms-consent',
    /** PUT = link (mock) / DELETE = unlink. Real linking is a redirect via Gin. */
    GOOGLE_LINK: '/users/me/identities/google',
    TRACKING_SETTINGS: '/me/tracking-settings',
    SESSION: (id: string) => `/me/sessions/${id}`,
  },
  AUTH: {
    LOGIN: '/auth/login',
    LOGOUT: '/auth/logout',
    GOOGLE: '/auth/google',
    REFRESH: '/auth/refresh',
    /** Step 1: email + terms version → Gin emails a 6-digit code (also resends it). */
    REGISTER: '/auth/register',
    RESET_CODE: '/auth/password/code',
    /** Checks the e-mailed code without using it up, so the password page can still send it. */
    REGISTER_CODE: '/auth/register/code',
    RESET_PASSWORD: '/auth/password/reset',
    FORGOT_PASSWORD: '/auth/password/forgot',
    /** Step 2: email + code + password → account created, session set. */
    REGISTER_VERIFY: '/auth/register/verify',
  },
  TRIPS: {
    LIST: '/trips',
    QUICK: '/trips/quick',
    DETAIL: (id: string) => `/trips/${id}`,
    END: (id: string) => `/trips/${id}/end`,
    LIVE: (id: string) => `/trips/${id}/live`,
    LEAVE: (id: string) => `/trips/${id}/leave`,
    PLANS: (id: string) => `/trips/${id}/plans`,
    POLLS: (id: string) => `/trips/${id}/polls`,
    ARCHIVE: (id: string) => `/trips/${id}/archive`,
    MEMBERS: (id: string) => `/trips/${id}/members`,
    MESSAGES: (id: string) => `/trips/${id}/messages`,
    ARRIVALS: (id: string) => `/trips/${id}/arrivals`,
    ICS: (id: string) => `/trips/${id}/itinerary.ics`,
    MATRIX_JOIN: (id: string) => `/trips/${id}/matrix/join`,
    INVITE_LINK: (id: string) => `/trips/${id}/invite-link`,
    INVITATIONS: (id: string) => `/trips/${id}/invitations`,
    ADJUSTMENTS: (id: string) => `/trips/${id}/adjustments`,
    DECLARATIONS: (id: string) => `/trips/${id}/declarations`,
    PLAN_SUGGEST: (id: string) => `/trips/${id}/plan-suggestions`,
    LEDGER_SUMMARY: (id: string) => `/trips/${id}/ledger/summary`,
    MY_DECLARATION: (id: string) => `/trips/${id}/declarations/me`,
    PLACE_SUGGESTIONS: (id: string) => `/trips/${id}/place-suggestions`,
    PLAN_PARAMS: (id: string) => `/trips/${id}/plan-suggestions/params`,
    PLAN: (id: string, planId: string) => `/trips/${id}/plans/${planId}`,
    MEMBER: (id: string, userId: string) => `/trips/${id}/members/${userId}`,
    VOTE: (id: string, pollId: string) => `/trips/${id}/polls/${pollId}/votes`,
    CONFIRM_DECLARATION: (id: string) => `/trips/${id}/declarations/me/confirm`,
    ADJUSTMENT_ALTERNATIVES: (id: string) =>
      `/trips/${id}/adjustments/alternatives`,
    MESSAGE: (id: string, messageId: string) =>
      `/trips/${id}/messages/${messageId}`,
    POLL_CLOSE: (id: string, pollId: string) =>
      `/trips/${id}/polls/${pollId}/close`,
    PLAN_DETAIL: (id: string, planId: string) =>
      `/trips/${id}/plans/${planId}/detail`,
    POLL_OPTIONS: (id: string, pollId: string) =>
      `/trips/${id}/polls/${pollId}/options`,
    PLAN_FINALIZE: (id: string, planId: string) =>
      `/trips/${id}/plans/${planId}/finalize`,
    PLAN_ITINERARY: (id: string, planId: string) =>
      `/trips/${id}/plans/${planId}/itinerary`,
    ADJUSTMENT_POST: (id: string, adjId: string) =>
      `/trips/${id}/adjustments/${adjId}/post`,
    ADJUSTMENT_APPLY: (id: string, adjId: string) =>
      `/trips/${id}/adjustments/${adjId}/apply`,
    MY_PLACE: (id: string, placeId: string) =>
      `/trips/${id}/declarations/me/places/${placeId}`,
    INVITATION: (id: string, invitationId: string) =>
      `/trips/${id}/invitations/${invitationId}`,
    REMIND_DECLARATION: (id: string, userId: string) =>
      `/trips/${id}/declarations/${userId}/remind`,
  },
} as const;

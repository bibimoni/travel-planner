/** Gin API paths, relative to NEXT_PUBLIC_API_URL (…/api/v1). */
export const ENDPOINTS = {
  HOME: '/home',
  BANKS: '/banks',
  MATRIX: {
    LOGIN_TOKEN: '/matrix/login-token',
  },
  COMMUNITY: {
    REFERENCE_TRIPS: '/community/reference-trips',
  },
  NOTIFICATIONS: {
    LIST: '/notifications',
    READ_ALL: '/notifications/read-all',
  },
  USERS: {
    ME: '/users/me',
    BANK: '/users/me/bank-account',
    CONTACTS: '/users/me/contacts',
    PASSWORD: '/users/me/password',
    PREFERENCES: '/users/me/preferences',
    TOUR_DONE: '/users/me/tour-completed',
    GOOGLE_LINK: '/users/me/identities/google',
  },
  INVITATIONS: {
    MINE: '/invitations',
    LINK: (code: string) => `/invite-links/${code}`,
    ACCEPT: (id: string) => `/invitations/${id}/accept`,
    DECLINE: (id: string) => `/invitations/${id}/decline`,
    JOIN_LINK: (code: string) => `/invite-links/${code}/join`,
  },
  AUTH: {
    LOGIN: '/auth/login',
    LOGOUT: '/auth/logout',
    GOOGLE: '/auth/google',
    REFRESH: '/auth/refresh',
    /** Step 1: email + terms → Gin emails a sign-up link. */
    REGISTER: '/auth/register',
    RESET_PASSWORD: '/auth/password/reset',
    REGISTER_RESEND: '/auth/register/resend',
    FORGOT_PASSWORD: '/auth/password/forgot',
    /** Step 3: token + name + password → account created, session set. */
    REGISTER_COMPLETE: '/auth/register/complete',
    /** Step 3: the link's token → which email it was sent to. */
    REGISTER_TOKEN: (token: string) => `/auth/register/tokens/${token}`,
  },
  TRIPS: {
    LIST: '/trips',
    QUICK: '/trips/quick',
    DETAIL: (id: string) => `/trips/${id}`,
    LEAVE: (id: string) => `/trips/${id}/leave`,
    PLANS: (id: string) => `/trips/${id}/plans`,
    POLLS: (id: string) => `/trips/${id}/polls`,
    ARCHIVE: (id: string) => `/trips/${id}/archive`,
    MEMBERS: (id: string) => `/trips/${id}/members`,
    MESSAGES: (id: string) => `/trips/${id}/messages`,
    INVITE_LINK: (id: string) => `/trips/${id}/invite-link`,
    INVITATIONS: (id: string) => `/trips/${id}/invitations`,
    DECLARATIONS: (id: string) => `/trips/${id}/declarations`,
    LEDGER_SUMMARY: (id: string) => `/trips/${id}/ledger/summary`,
    MY_DECLARATION: (id: string) => `/trips/${id}/declarations/me`,
    MEMBER: (id: string, userId: string) => `/trips/${id}/members/${userId}`,
    VOTE: (id: string, pollId: string) => `/trips/${id}/polls/${pollId}/votes`,
    CONFIRM_DECLARATION: (id: string) => `/trips/${id}/declarations/me/confirm`,
    PLAN_ITINERARY: (id: string, planId: string) =>
      `/trips/${id}/plans/${planId}/itinerary`,
    INVITATION: (id: string, invitationId: string) =>
      `/trips/${id}/invitations/${invitationId}`,
    REMIND_DECLARATION: (id: string, userId: string) =>
      `/trips/${id}/declarations/${userId}/remind`,
  },
} as const;

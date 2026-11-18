export const ENDPOINTS = {
  USERS: {
    PROFILE: '/users/me',
  },
  MATRIX: {
    LOGIN_TOKEN: '/matrix/login-token',
  },
  AUTH: {
    LOGIN: '/auth/login',
    SIGNUP: '/auth/signup',
    LOGOUT: '/auth/logout',
  },
} as const;

export const MATRIX_CONFIG = {
  // Retry delay after a network error during refresh.
  refreshRetryMs: 30_000,
  // Refresh this long before the access token expires.
  refreshMarginMs: 60_000,
  // Synapse custom login type, enabled by `jwt_config` in homeserver.yaml.
  loginType: 'org.matrix.login.jwt',
  deviceDisplayName: 'HarmoTrek Web',
  deviceIdStorageKey: 'matrixDeviceId',
  // Empty = same origin; Nginx routes /_matrix to Synapse.
  homeserverUrl: process.env.NEXT_PUBLIC_MATRIX_HOMESERVER_URL ?? '',
} as const;

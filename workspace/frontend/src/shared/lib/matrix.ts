import {
  MatrixError,
  createClient,
  HttpApiEvent,
  type MatrixClient,
} from 'matrix-js-sdk';

import { MatrixSession } from '@/shared/types/matrix';
import { MATRIX_CONFIG } from '@/shared/config/matrix';

type MatrixClientOptions = {
  // Called when the session cannot be refreshed; log in to Matrix again.
  onSessionExpired?: () => void;
};

type RefreshState = {
  expiresAt?: number;
  refreshToken?: string;
  onSessionExpired?: () => void;
  timer?: ReturnType<typeof setTimeout>;
};

let matrixClient: null | MatrixClient = null;
let appliedSession: null | MatrixSession = null;
let refreshingClient: null | MatrixClient = null;
let refreshState: RefreshState = {};

export const getActiveMatrixClient = () => matrixClient;

const getHomeserverUrl = () =>
  MATRIX_CONFIG.homeserverUrl || window.location.origin;

const assertBrowser = () => {
  if (typeof window === 'undefined') {
    throw new Error('Matrix client can only be used in the browser.');
  }
};

const getStoredDeviceId = () =>
  localStorage.getItem(MATRIX_CONFIG.deviceIdStorageKey) ?? undefined;

// Exchanges a short-lived login JWT from Gin API for a Matrix session.
// Reuses the stored device ID so each browser stays one Matrix device.
export const loginToMatrix = async (
  loginToken: string
): Promise<MatrixSession> => {
  assertBrowser();

  const response = await createClient({
    baseUrl: getHomeserverUrl(),
  }).loginRequest({
    token: loginToken,
    refresh_token: true,
    type: MATRIX_CONFIG.loginType,
    device_id: getStoredDeviceId(),
    initial_device_display_name: MATRIX_CONFIG.deviceDisplayName,
  });

  localStorage.setItem(MATRIX_CONFIG.deviceIdStorageKey, response.device_id);

  return {
    userId: response.user_id,
    deviceId: response.device_id,
    accessToken: response.access_token,
    expiresInMs: response.expires_in_ms,
    refreshToken: response.refresh_token,
  };
};

const clearRefreshTimer = () => {
  clearTimeout(refreshState.timer);
  refreshState.timer = undefined;
};

const expireSession = () => {
  clearRefreshTimer();
  refreshState.onSessionExpired?.();
};

const scheduleRefresh = (delayMs: number) => {
  clearRefreshTimer();
  refreshState.timer = setTimeout(refreshAccessToken, Math.max(delayMs, 0));
};

const scheduleRefreshFromExpiry = (expiresInMs?: number) => {
  if (!expiresInMs || !refreshState.refreshToken) return;

  refreshState.expiresAt = Date.now() + expiresInMs;
  scheduleRefresh(expiresInMs - MATRIX_CONFIG.refreshMarginMs);
};

// matrix-js-sdk only auto-refreshes OAuth-native sessions, so legacy Synapse
// refresh tokens (POST /_matrix/client/v3/refresh) are handled here.
async function refreshAccessToken() {
  const client = matrixClient;
  const { refreshToken } = refreshState;
  if (!client || !refreshToken || refreshingClient === client) return;
  refreshingClient = client;

  try {
    const tokens = await client.refreshToken(refreshToken);
    if (client !== matrixClient) return;

    client.setAccessToken(tokens.access_token);
    refreshState.refreshToken = tokens.refresh_token ?? refreshToken;
    scheduleRefreshFromExpiry(tokens.expires_in_ms);
  } catch (error) {
    if (client !== matrixClient) return;

    // Refresh tokens are single-use; a Matrix error means the session is gone.
    if (error instanceof MatrixError) {
      expireSession();
      return;
    }

    scheduleRefresh(MATRIX_CONFIG.refreshRetryMs);
  } finally {
    if (refreshingClient === client) refreshingClient = null;
  }
}

// Background tabs throttle timers, so check again when the tab is visible.
const handleVisibilityChange = () => {
  const { expiresAt } = refreshState;
  if (document.visibilityState !== 'visible' || !expiresAt) return;

  if (Date.now() >= expiresAt - MATRIX_CONFIG.refreshMarginMs) {
    void refreshAccessToken();
  }
};

const applySession = (
  client: MatrixClient,
  session: MatrixSession,
  { onSessionExpired }: MatrixClientOptions
) => {
  if (client.getAccessToken() !== session.accessToken) {
    client.setAccessToken(session.accessToken);
  }

  clearRefreshTimer();
  refreshState = {
    onSessionExpired,
    refreshToken: session.refreshToken,
  };
  scheduleRefreshFromExpiry(session.expiresInMs);
};

// Browser-only: import this from client components ('use client') only.
export const getMatrixClient = (
  session: MatrixSession,
  options: MatrixClientOptions = {}
) => {
  assertBrowser();

  if (matrixClient?.getUserId() !== session.userId) {
    stopMatrixClient();

    matrixClient = createClient({
      userId: session.userId,
      deviceId: session.deviceId,
      baseUrl: getHomeserverUrl(),
      accessToken: session.accessToken,
    });

    // Fired on M_UNKNOWN_TOKEN, e.g. the tab slept past the token expiry.
    matrixClient.on(HttpApiEvent.SessionLoggedOut, expireSession);
    document.addEventListener('visibilitychange', handleVisibilityChange);
  }

  if (appliedSession !== session) {
    applySession(matrixClient, session, options);
    appliedSession = session;
  }

  return matrixClient;
};

export const stopMatrixClient = () => {
  clearRefreshTimer();
  refreshState = {};

  if (typeof document !== 'undefined') {
    document.removeEventListener('visibilitychange', handleVisibilityChange);
  }

  matrixClient?.removeAllListeners();
  matrixClient?.stopClient();
  matrixClient = null;
  appliedSession = null;
  refreshingClient = null;
};

// Invalidates this device on Synapse, then forgets it locally.
export const logoutMatrixClient = async () => {
  const client = matrixClient;
  stopMatrixClient();
  localStorage.removeItem(MATRIX_CONFIG.deviceIdStorageKey);
  await client?.logout(true);
};

export const downloadMatrixAttachment = async (
  mxcUrl: string,
  filename: string
) => {
  const token = matrixClient?.getAccessToken();
  const url = matrixClient?.mxcUrlToHttp(
    mxcUrl,
    undefined,
    undefined,
    undefined,
    false,
    true,
    true
  );
  if (!url || !token) throw new Error('Chưa kết nối được Matrix.');
  const mediaUrl = new URL(url);
  mediaUrl.searchParams.set('allow_remote', 'false');
  const response = await fetch(mediaUrl, {
    headers: { Authorization: `Bearer ${token}` },
  });
  if (!response.ok) throw new Error('Chưa tải được tệp.');
  const objectUrl = URL.createObjectURL(await response.blob());
  const link = document.createElement('a');
  link.href = objectUrl;
  link.download = filename;
  link.click();
  setTimeout(() => URL.revokeObjectURL(objectUrl), 1000);
};

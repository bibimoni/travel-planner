export type MatrixSession = {
  userId: string;
  deviceId: string;
  accessToken: string;
  expiresInMs?: number;
  // Present when Synapse has `refreshable_access_token_lifetime` set.
  refreshToken?: string;
};

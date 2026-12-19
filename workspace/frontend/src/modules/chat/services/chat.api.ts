import type { MatrixLoginTokenResponse } from '@/modules/chat/types';

import { api } from '@/shared/lib/api';
import { loginToMatrix } from '@/shared/lib/matrix';
import { ENDPOINTS } from '@/shared/constants/endpoints';

export const createMatrixSession = async () => {
  const { token } = await api.post<MatrixLoginTokenResponse>(
    ENDPOINTS.MATRIX.LOGIN_TOKEN
  );
  return loginToMatrix(token);
};

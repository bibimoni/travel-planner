import axiosClient from '@/shared/lib/api';
import { ApiResponse } from '@/shared/types/api';
import { loginToMatrix } from '@/shared/lib/matrix';
import { ENDPOINTS } from '@/shared/constants/endpoints';
import { MatrixLoginTokenResponse } from '@/modules/chat/types';

// Gin API signs a short-lived JWT for the signed-in user.
export const getMatrixLoginToken = async () => {
  return await axiosClient.post<never, ApiResponse<MatrixLoginTokenResponse>>(
    ENDPOINTS.MATRIX.LOGIN_TOKEN
  );
};

export const createMatrixSession = async () => {
  const { data } = await getMatrixLoginToken();
  return await loginToMatrix(data.token);
};

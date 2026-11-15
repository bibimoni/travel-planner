import axiosClient from '@/shared/lib/api';
import { LoginInput } from '@/modules/auth/types';
import { ENDPOINTS } from '@/shared/constants/endpoints';

export const login = async (data: LoginInput) => {
  return await axiosClient.post(ENDPOINTS.AUTH.LOGIN, data);
};

import axios, {
  AxiosError,
  AxiosResponse,
  InternalAxiosRequestConfig,
} from 'axios';

import { ApiErrorResponse } from '@/shared/types/api';

import { toSnakeCase } from './utils';
import { ROUTES } from '../constants/routes';

// Create client
const axiosClient = axios.create({
  baseURL: process.env.NEXT_PUBLIC_API_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Request
axiosClient.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    const accessToken = localStorage.getItem('accessToken');
    if (accessToken) {
      config.headers.set('Authorization', `Bearer ${accessToken}`);
    }

    if (config.data && !(config.data instanceof FormData)) {
      config.data = toSnakeCase(config.data);
    }

    if (config.params) {
      config.params = toSnakeCase(config.params);
    }

    return config;
  },
  (error: AxiosError) => Promise.reject(error)
);

// Response
axiosClient.interceptors.response.use(
  (response: AxiosResponse) => response.data,

  async error => {
    localStorage.removeItem('accessToken');

    window.location.href = ROUTES.AUTH.LOGIN;

    return Promise.reject(error);
  }
);

// Handle Error
export const handleApiError = (error: unknown) => {
  if (axios.isAxiosError(error) && error.response) {
    const resData = error.response.data as ApiErrorResponse;
    console.error(resData.message || 'Network error!');
  } else {
    console.error('Something went wrong. Please try again.');
  }
};

export default axiosClient;

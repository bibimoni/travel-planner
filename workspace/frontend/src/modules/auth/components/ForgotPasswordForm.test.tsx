import { it, vi, expect } from 'vitest';
import userEvent from '@testing-library/user-event';
import { render, screen } from '@testing-library/react';
import { QueryClientProvider } from '@tanstack/react-query';

import { ApiError } from '@/shared/lib/api';
import { makeQueryClient } from '@/shared/lib/queryClient';
import { authApi } from '@/modules/auth/services/auth.api';

import { ForgotPasswordForm } from './ForgotPasswordForm';

vi.mock('next/navigation', () => ({
  useRouter: () => ({ push: vi.fn() }),
  useSearchParams: () => new URLSearchParams('email=nobody@example.com'),
}));

it('says why no code was sent', async () => {
  vi.spyOn(authApi, 'forgotPassword').mockRejectedValue(
    new ApiError(404, 'Email chưa được đăng ký.', 'EMAIL_NOT_REGISTERED')
  );
  render(
    <QueryClientProvider client={makeQueryClient()}>
      <ForgotPasswordForm />
    </QueryClientProvider>
  );

  await userEvent.click(screen.getByRole('button', { name: /Gửi liên kết/ }));

  expect(await screen.findByText('Email chưa được đăng ký.')).toBeTruthy();
});

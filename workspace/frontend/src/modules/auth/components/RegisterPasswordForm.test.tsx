import userEvent from '@testing-library/user-event';
import { QueryClientProvider } from '@tanstack/react-query';
import { it, vi, expect, afterEach, beforeEach } from 'vitest';
import { render, screen, cleanup } from '@testing-library/react';

import { ApiError } from '@/shared/lib/api';
import { makeQueryClient } from '@/shared/lib/queryClient';
import { authApi } from '@/modules/auth/services/auth.api';
import { saveAcceptedCode } from '@/modules/auth/lib/acceptedCode';

import { ResetPasswordForm } from './ResetPasswordForm';
import { RegisterPasswordForm } from './RegisterPasswordForm';

vi.mock('next/navigation', () => ({
  useRouter: () => ({ push: vi.fn(), replace: vi.fn() }),
  useSearchParams: () => new URLSearchParams('email=an@example.com'),
}));

const refused = new ApiError(
  422,
  'Một số thông tin chưa hợp lệ.',
  'INVALID_INPUT',
  {
    password: ['Chưa đúng định dạng'],
  }
);
const send = async (password: string) => {
  const [first, second] = [
    screen.getByLabelText(/^Mật khẩu/),
    screen.getByLabelText('Nhập lại mật khẩu'),
  ];
  await userEvent.type(first, password);
  await userEvent.type(second, password);
  await userEvent.click(
    screen.getByRole('button', { name: /Tạo tài khoản|Lưu mật khẩu mới/ })
  );
};

beforeEach(() => {
  saveAcceptedCode('register', 'an@example.com', '123456');
  saveAcceptedCode('reset', 'an@example.com', '123456');
});
afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

for (const [name, Form, method] of [
  ['register', RegisterPasswordForm, 'verifyRegistration'],
  ['reset', ResetPasswordForm, 'resetPassword'],
] as const) {
  const show = () =>
    render(
      <QueryClientProvider client={makeQueryClient()}>
        <Form />
      </QueryClientProvider>
    );

  it(`${name}: asks for a capital letter before sending`, async () => {
    const sent = vi.spyOn(authApi, method);
    show();
    await send('password1');
    expect(await screen.findByText('Mật khẩu cần có chữ hoa')).toBeTruthy();
    expect(sent).not.toHaveBeenCalled();
  });

  it(`${name}: shows a password the server refuses`, async () => {
    vi.spyOn(authApi, method).mockRejectedValue(refused);
    show();
    await send('Password1');
    expect(await screen.findByText('Chưa đúng định dạng')).toBeTruthy();
  });
}

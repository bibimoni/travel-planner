'use client';

import type { z } from 'zod';

import { useState } from 'react';
import { useForm, useWatch } from 'react-hook-form';

import { toast } from 'sonner';
import { KeyRoundIcon } from 'lucide-react';
import { zodResolver } from '@hookform/resolvers/zod';

import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import { GoogleIcon } from '@/shared/components/GoogleIcon';
import { ApiError, applyApiErrorsToForm } from '@/shared/lib/api';
import { ConfirmDialog } from '@/shared/components/ConfirmDialog';
import { useCurrentUser } from '@/modules/auth/services/auth.query';
import { PasswordHint } from '@/modules/auth/components/PasswordHint';
import { PasswordInput } from '@/modules/auth/components/PasswordInput';
import { changePasswordSchema } from '@/modules/auth/validators/authSchemas';
import { PasswordStrength } from '@/modules/auth/components/PasswordStrength';
import {
  Form,
  FormItem,
  FormLabel,
  FormField,
  FormControl,
  FormMessage,
} from '@/shared/components/ui/form';
import {
  useSessions,
  useEndSession,
  useSetPassword,
  useUnlinkGoogle,
} from '@/modules/profile/services/profile.query';

type PasswordValues = z.infer<typeof changePasswordSchema>;

/** UC-01-0006 link Google, UC-01-0007 unlink, UC-01-0008 change or set password. */
export function SecuritySettings() {
  return (
    <section className='max-w-xl space-y-6'>
      <h1 className='text-[28px] font-bold tracking-[-0.03em]'>
        Đăng nhập và bảo mật
      </h1>
      <GoogleIdentity />
      <PasswordCard />
      <SessionsCard />
    </section>
  );
}

function Card({ children }: { children: React.ReactNode }) {
  return (
    <div className='rounded-lg border bg-card p-5 shadow-card'>{children}</div>
  );
}

function GoogleIdentity() {
  const user = useCurrentUser();
  const unlink = useUnlinkGoogle();
  const [confirm, setConfirm] = useState(false);
  const [refused, setRefused] = useState(false);

  const linked = !!user.googleEmail;

  // UC-01-0007 step 2: refuse when it would leave no way to sign in.
  const onUnlinkClick = () => {
    if (!user.hasPassword) {
      setRefused(true);
      return;
    }
    setRefused(false);
    setConfirm(true);
  };

  // Gin has no Google linking yet (UC-01-0006).
  const onLink = () => toast.info('Liên kết Google chưa được hỗ trợ.');

  return (
    <Card>
      <div className='flex items-center gap-4'>
        <span className='grid size-10 shrink-0 place-items-center rounded-full border bg-card'>
          <GoogleIcon size={22} />
        </span>
        <div className='min-w-0 flex-1'>
          <p className='font-bold'>Google</p>
          <p className='truncate text-sm text-muted-foreground'>
            {linked
              ? `Đã liên kết với ${user.googleEmail}`
              : 'Chưa liên kết. Liên kết để đăng nhập bằng cả hai cách.'}
          </p>
        </div>
        {linked ? (
          <Button variant='outline' onClick={onUnlinkClick}>
            Hủy liên kết
          </Button>
        ) : (
          <Button onClick={onLink} variant='outline'>
            Liên kết
          </Button>
        )}
      </div>

      {refused && (
        <FormAlert className='mt-4'>
          Không thể hủy liên kết Google vì tài khoản chưa có mật khẩu, bạn sẽ
          không còn cách nào để đăng nhập. Hãy đặt mật khẩu trước.
        </FormAlert>
      )}
      {unlink.isError && (
        <FormAlert className='mt-4'>
          {ApiError.from(unlink.error).message}
        </FormAlert>
      )}

      <ConfirmDialog
        destructive
        open={confirm}
        onOpenChange={setConfirm}
        pending={unlink.isPending}
        confirmLabel='Hủy liên kết'
        title='Hủy liên kết Google?'
        onConfirm={() =>
          unlink.mutate(undefined, {
            onSuccess: () => {
              setConfirm(false);
              toast.success('Đã hủy liên kết Google.');
            },
          })
        }
      >
        <p>
          Bạn vẫn đăng nhập được bằng email và mật khẩu. Chỉ liên kết phía
          HarmoTrek bị gỡ, tài khoản Google của bạn không đổi.
        </p>
      </ConfirmDialog>
    </Card>
  );
}

function PasswordCard() {
  const user = useCurrentUser();
  const setPassword = useSetPassword();
  const [open, setOpen] = useState(false);
  const form = useForm<PasswordValues>({
    resolver: zodResolver(changePasswordSchema),
    defaultValues: { password: '', currentPassword: '', confirmPassword: '' },
  });
  const password = useWatch({ name: 'password', control: form.control });

  const onSubmit = ({ password: next, currentPassword }: PasswordValues) => {
    // Google-only accounts have no current password to check.
    if (user.hasPassword && !currentPassword) {
      form.setError('currentPassword', { message: 'Nhập mật khẩu hiện tại' });
      return;
    }
    setPassword.mutate(
      {
        password: next,
        currentPassword: user.hasPassword ? currentPassword : undefined,
      },
      {
        onError: e => applyApiErrorsToForm(e, form.setError),
        onSuccess: () => {
          form.reset();
          setOpen(false);
          toast.success(
            user.hasPassword ? 'Đã đổi mật khẩu.' : 'Đã đặt mật khẩu.',
            {
              description:
                'Các phiên đăng nhập khác đã được đăng xuất. Chúng tôi đã gửi email báo thay đổi tới bạn.',
            }
          );
        },
      }
    );
  };

  return (
    <Card>
      <div className='flex items-center gap-4'>
        <span className='grid size-10 shrink-0 place-items-center rounded-full bg-secondary'>
          <KeyRoundIcon className='size-5' />
        </span>
        <div className='min-w-0 flex-1'>
          <p className='font-bold'>Mật khẩu</p>
          <p className='text-sm text-muted-foreground'>
            {user.hasPassword
              ? 'Đổi mật khẩu để giữ an toàn cho tài khoản.'
              : 'Chưa đặt. Bạn đang đăng nhập bằng Google.'}
          </p>
        </div>
        {!open && (
          <Button variant='outline' onClick={() => setOpen(true)}>
            {user.hasPassword ? 'Đổi mật khẩu' : 'Đặt mật khẩu'}
          </Button>
        )}
      </div>

      {open && (
        <Form {...form}>
          <form
            noValidate
            onSubmit={form.handleSubmit(onSubmit)}
            className='mt-5 space-y-4 border-t pt-5'
          >
            {user.hasPassword && (
              <FormField
                name='currentPassword'
                control={form.control}
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Mật khẩu hiện tại</FormLabel>
                    <FormControl>
                      <PasswordInput
                        {...field}
                        autoFocus
                        autoComplete='current-password'
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            )}
            <FormField
              name='password'
              control={form.control}
              render={({ field }) => (
                <FormItem>
                  <div className='flex items-center gap-1.5'>
                    <FormLabel>Mật khẩu mới</FormLabel>
                    <PasswordHint value={password} />
                  </div>
                  <FormControl>
                    <PasswordInput
                      {...field}
                      autoComplete='new-password'
                      autoFocus={!user.hasPassword}
                    />
                  </FormControl>
                  <PasswordStrength value={password} />
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              name='confirmPassword'
              control={form.control}
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Nhập lại mật khẩu mới</FormLabel>
                  <FormControl>
                    <PasswordInput {...field} autoComplete='new-password' />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <div className='flex gap-3'>
              <Button type='submit' disabled={setPassword.isPending}>
                {setPassword.isPending ? 'Đang lưu…' : 'Lưu mật khẩu'}
              </Button>
              <Button
                type='button'
                variant='outline'
                onClick={() => {
                  form.reset();
                  setOpen(false);
                }}
              >
                Hủy
              </Button>
            </div>
            <p className='text-[13px] text-muted-foreground'>
              Khi đổi mật khẩu, các thiết bị khác sẽ bị đăng xuất và bạn nhận
              một email báo thay đổi.
            </p>
          </form>
        </Form>
      )}
    </Card>
  );
}

function SessionsCard() {
  const sessions = useSessions();
  const end = useEndSession();

  return (
    <Card>
      <p className='font-bold'>Thiết bị đang đăng nhập</p>
      <ul className='mt-3 divide-y'>
        {(sessions.data ?? []).map(s => (
          <li key={s.id} className='flex items-center gap-3 py-3'>
            <div className='min-w-0 flex-1'>
              <p className='truncate text-sm font-semibold'>
                {s.deviceInfo || 'Thiết bị không xác định'}
                {s.current && (
                  <span className='ml-2 text-xs font-medium text-primary'>
                    Thiết bị này
                  </span>
                )}
              </p>
              <p className='text-xs text-muted-foreground'>
                Đăng nhập lúc {new Date(s.createdAt).toLocaleString('vi-VN')}
              </p>
            </div>
            {!s.current && (
              <Button
                size='sm'
                variant='outline'
                disabled={end.isPending}
                onClick={() =>
                  end.mutate(s.id, {
                    onSuccess: () => toast.success('Đã đăng xuất thiết bị.'),
                  })
                }
              >
                Đăng xuất
              </Button>
            )}
          </li>
        ))}
      </ul>
    </Card>
  );
}

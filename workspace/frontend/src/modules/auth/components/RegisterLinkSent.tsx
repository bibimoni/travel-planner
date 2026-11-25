'use client';

import Link from 'next/link';
import { toast } from 'sonner';
import { useSearchParams } from 'next/navigation';
import { MailCheckIcon, ArrowLeftIcon } from 'lucide-react';

import { ROUTES } from '@/shared/constants/routes';
import { MOCKING_ENABLED } from '@/app/mock-provider';
import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import { mockRegistrationToken } from '@/mocks/registrationToken';
import { useResendRegistration } from '@/modules/auth/services/auth.query';
import { useCountdown, formatCountdown } from '@/shared/hooks/useCountdown';

import { AuthHeading } from './AuthShell';

/** Sign-up step 2: "check your inbox" for the sign-up link. */
export function RegisterLinkSent() {
  const params = useSearchParams();
  const email = params.get('email') ?? '';
  const masked = params.get('masked') ?? email;
  const next = params.get('next');
  const resend = useResendRegistration();
  const [left, restart] = useCountdown(45);

  const changeEmailHref = `${ROUTES.AUTH.SIGNUP}?${new URLSearchParams({
    email,
    ...(next ? { next } : {}),
  })}`;

  const mockLink = `${ROUTES.AUTH.SIGNUP_COMPLETE}?${new URLSearchParams({
    token: mockRegistrationToken(email),
    ...(next ? { next } : {}),
  })}`;

  return (
    <>
      <Link
        href={changeEmailHref}
        className='mb-5 inline-flex items-center gap-1.5 text-sm font-semibold hover:underline'
      >
        <ArrowLeftIcon className='size-4' /> Dùng email khác
      </Link>
      <div className='mb-5 grid size-16 place-items-center rounded-xl bg-primary-tint text-primary'>
        <MailCheckIcon className='size-7' />
      </div>
      <AuthHeading title='Kiểm tra hộp thư của bạn'>
        Chúng tôi đã gửi liên kết đăng ký tới{' '}
        <strong className='text-foreground'>{masked}</strong>. Mở liên kết trong
        30 phút để đặt mật khẩu và tạo tài khoản. Hãy kiểm tra cả thư mục Spam.
      </AuthHeading>

      {MOCKING_ENABLED && email && (
        <>
          <FormAlert tone='info' className='mb-4'>
            Bản mock không gửi email thật. Bấm nút dưới để mở liên kết như trong
            email.
          </FormAlert>
          <Button asChild size='xl' variant='outline' className='mb-4 w-full'>
            <Link href={mockLink}>Mở liên kết trong email (bản mẫu)</Link>
          </Button>
        </>
      )}

      <p className='text-center text-sm text-muted-foreground'>
        Không thấy email?{' '}
        {left > 0 ? (
          <span className='tnum font-semibold'>
            Gửi lại sau {formatCountdown(left)}
          </span>
        ) : (
          <Button
            variant='link'
            disabled={resend.isPending || !email}
            onClick={() =>
              resend.mutate(email, {
                onSuccess: r => {
                  restart(r.resendAfter);
                  toast.success('Đã gửi lại liên kết đăng ký.');
                },
              })
            }
          >
            Gửi lại
          </Button>
        )}
      </p>
    </>
  );
}

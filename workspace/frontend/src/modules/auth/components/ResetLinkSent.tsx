'use client';

import Link from 'next/link';
import { toast } from 'sonner';
import { MailCheckIcon } from 'lucide-react';
import { useSearchParams } from 'next/navigation';

import { ROUTES } from '@/shared/constants/routes';
import { MOCKING_ENABLED } from '@/app/mock-provider';
import { Button } from '@/shared/components/ui/button';
import { useForgotPassword } from '@/modules/auth/services/auth.query';

import { AuthHeading } from './AuthShell';
import { BackToLogin } from './ForgotPasswordForm';

/** Frame auth-sent. */
export function ResetLinkSent() {
  const email = useSearchParams().get('email') ?? '';
  const resend = useForgotPassword();

  return (
    <>
      <BackToLogin />
      <div className='mb-5 grid size-16 place-items-center rounded-xl bg-primary-tint text-primary'>
        <MailCheckIcon className='size-7' />
      </div>
      <AuthHeading title='Kiểm tra hộp thư của bạn'>
        Nếu <strong className='text-foreground'>{email}</strong> đã đăng ký
        HarmoTrek, bạn sẽ nhận được email kèm liên kết đặt lại mật khẩu. Hãy
        kiểm tra cả thư mục Spam.
      </AuthHeading>
      {MOCKING_ENABLED && (
        <Button asChild size='xl' variant='outline' className='mb-4 w-full'>
          <Link
            href={`${ROUTES.AUTH.RESET_PASSWORD}?token=${encodeURIComponent(email)}`}
          >
            Mở liên kết trong email (bản mẫu)
          </Link>
        </Button>
      )}
      <p className='text-center text-sm text-muted-foreground'>
        Không thấy email?{' '}
        <Button
          variant='link'
          disabled={resend.isPending}
          onClick={() =>
            resend.mutate(
              { email },
              { onSuccess: () => toast.success('Đã gửi lại email.') }
            )
          }
        >
          Gửi lại
        </Button>
      </p>
    </>
  );
}

'use client';

import { useState } from 'react';

import { useRouter, useSearchParams } from 'next/navigation';

import { ROUTES } from '@/shared/constants/routes';
import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import { Checkbox } from '@/shared/components/ui/checkbox';
import { PageLoader } from '@/shared/components/PageLoader';
import {
  useMe,
  useLogout,
  useAcceptTerms,
} from '@/modules/auth/services/auth.query';

import { TermsLabel } from './TermsLabel';
import { AuthHeading } from './AuthShell';

/**
 * UC-01-0002 2.1: the account agreed to an older terms version. Show the
 * current terms and ask again. Agreeing records the new version and time;
 * declining signs the user out and returns to the start screen.
 */
export function TermsConsent() {
  const router = useRouter();
  const next = useSearchParams().get('next');
  const me = useMe();
  const accept = useAcceptTerms();
  const logout = useLogout();
  const [agreed, setAgreed] = useState(false);

  if (me.isPending) return <PageLoader />;
  if (!me.data) {
    router.replace(ROUTES.AUTH.LOGIN);
    return null;
  }

  const safeNext =
    next && next.startsWith('/') && !next.startsWith('//') ? next : null;

  return (
    <>
      <AuthHeading title='Điều khoản đã được cập nhật'>
        Trước khi tiếp tục, hãy xem và đồng ý với phiên bản mới của Điều khoản
        sử dụng và Chính sách quyền riêng tư.
      </AuthHeading>
      <label className='mb-5 flex cursor-pointer items-start gap-2.5 rounded-md border bg-card p-3.5 text-sm leading-snug text-muted-foreground'>
        <Checkbox
          checked={agreed}
          className='mt-0.5'
          onCheckedChange={v => setAgreed(v === true)}
        />
        <TermsLabel />
      </label>
      {accept.isError && (
        <FormAlert className='mb-4'>{accept.error.message}</FormAlert>
      )}
      <div className='flex flex-col gap-3'>
        <Button
          size='xl'
          disabled={!agreed || accept.isPending}
          onClick={() =>
            accept.mutate(undefined, {
              onSuccess: user =>
                router.replace(
                  safeNext ??
                    (user.onboarded
                      ? ROUTES.DASHBOARD
                      : ROUTES.ONBOARDING.STEP(1))
                ),
            })
          }
        >
          {accept.isPending ? 'Đang lưu…' : 'Đồng ý và tiếp tục'}
        </Button>
        <Button
          size='lg'
          variant='outline'
          disabled={logout.isPending}
          onClick={() => logout.mutate()}
        >
          Không đồng ý
        </Button>
      </div>
    </>
  );
}

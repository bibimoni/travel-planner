'use client';

import { useEffect } from 'react';

import { useRouter, usePathname } from 'next/navigation';

import { ApiError } from '@/shared/lib/api';
import { ROUTES } from '@/shared/constants/routes';
import { useMe } from '@/modules/auth/services/auth.query';
import { PageLoader } from '@/shared/components/PageLoader';

/**
 * Loads the current user before rendering its children. src/proxy.ts only
 * checks that a session cookie exists; this asks the API, so an expired or
 * revoked session is sent to /login (with `?next=`) instead of showing a
 * half-broken page.
 */
export function RequireUser({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const pathname = usePathname();
  const me = useMe();

  const unauthenticated = me.isError && ApiError.from(me.error).status === 401;

  useEffect(() => {
    if (!unauthenticated) return;
    const next = window.location.pathname + window.location.search;
    router.replace(`${ROUTES.AUTH.LOGIN}?next=${encodeURIComponent(next)}`);
  }, [unauthenticated, router, pathname]);

  // Older terms version: agree again before using the app (UC-01-0002 2.1).
  const mustAcceptTerms =
    !!me.data && !me.data.termsAccepted && pathname !== ROUTES.TERMS_CONSENT;

  useEffect(() => {
    if (!mustAcceptTerms) return;
    const next = window.location.pathname + window.location.search;
    router.replace(`${ROUTES.TERMS_CONSENT}?next=${encodeURIComponent(next)}`);
  }, [mustAcceptTerms, router]);

  if (me.isPending || unauthenticated || mustAcceptTerms)
    return <PageLoader className='min-h-dvh' />;
  if (me.isError) {
    return (
      <div className='grid min-h-dvh place-items-center p-6 text-center'>
        <div className='space-y-3'>
          <p className='font-semibold'>Không tải được tài khoản của bạn.</p>
          <button
            onClick={() => me.refetch()}
            className='text-primary underline'
          >
            Thử lại
          </button>
        </div>
      </div>
    );
  }
  return <>{children}</>;
}

'use client';

import { useRef, useEffect } from 'react';

import { PageLoader } from '@/shared/components/PageLoader';
import { useLogout } from '@/modules/auth/services/auth.query';

/** /logout (sitemap "Đăng xuất"): ends the session, then goes to the landing page. */
export function LogoutPage() {
  const logout = useLogout();
  const started = useRef(false);
  useEffect(() => {
    if (started.current) return;
    started.current = true;
    logout.mutate();
  }, [logout]);
  return <PageLoader className='min-h-[60vh]' />;
}

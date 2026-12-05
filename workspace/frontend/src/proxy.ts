import { NextRequest, NextResponse } from 'next/server';

import { SESSION_FLAG } from '@/shared/lib/session';
import {
  ROUTES,
  PROTECTED_PREFIXES,
  GUEST_ONLY_PREFIXES,
} from '@/shared/constants/routes';

export const SESSION_COOKIE = SESSION_FLAG;

const matches = (pathname: string, prefixes: string[]) =>
  prefixes.some(p => pathname === p || pathname.startsWith(`${p}/`));

/**
 * Optimistic check only: the flag cookie (set by the API client after sign-in)
 * may outlive the real session. Gin is the source of
 * truth and the API client refreshes or redirects on 401.
 */
export default function proxy(request: NextRequest) {
  const { search, pathname } = request.nextUrl;
  const hasSession = request.cookies.has(SESSION_COOKIE);

  if (!hasSession && matches(pathname, PROTECTED_PREFIXES)) {
    const url = new URL(ROUTES.AUTH.LOGIN, request.nextUrl);
    url.searchParams.set('next', pathname + search);
    return NextResponse.redirect(url);
  }

  if (
    hasSession &&
    (pathname === ROUTES.HOME || matches(pathname, GUEST_ONLY_PREFIXES))
  ) {
    return NextResponse.redirect(new URL(ROUTES.DASHBOARD, request.nextUrl));
  }

  return NextResponse.next();
}

export const config = {
  matcher: [
    '/((?!api|_next/static|_next/image|images|favicon.ico|mockServiceWorker.js).*)',
  ],
};

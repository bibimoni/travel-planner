import { NextRequest, NextResponse } from 'next/server';

import { ROUTES } from '@/shared/constants/routes';

const protectedRoutes: string[] = [ROUTES.DASHBOARD];
const publicRoutes: string[] = [
  ROUTES.AUTH.LOGIN,
  ROUTES.AUTH.SIGNUP,
  ROUTES.HOME,
];

export default function proxy(request: NextRequest) {
  const { pathname } = request.nextUrl;
  const isProtectedRoute = protectedRoutes.includes(pathname);
  const isPublicRoute = publicRoutes.includes(pathname);

  const token = request.cookies.get('accessToken');

  if (isProtectedRoute && !token) {
    return NextResponse.redirect(new URL(ROUTES.AUTH.LOGIN, request.nextUrl));
  }

  if (isPublicRoute && token && !pathname.startsWith(ROUTES.DASHBOARD)) {
    return NextResponse.redirect(new URL(ROUTES.DASHBOARD, request.nextUrl));
  }

  return NextResponse.next();
}

export const config = {
  runtime: 'nodejs',
  matcher: ['/((?!api|_next/static|_next/image|favicon.ico|.*\\.png$).*)'],
};

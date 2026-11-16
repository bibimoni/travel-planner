import type { Metadata } from 'next';

import { redirect } from 'next/navigation';

import { auth } from '@/shared/lib/auth';
import { ROUTES } from '@/shared/constants/routes';

export const metadata: Metadata = {
  title: 'Home',
};

export default async function Home() {
  const session = await auth();
  if (!session) {
    redirect(ROUTES.AUTH.LOGIN);
  }

  return <h1>App Landing Page</h1>;
}

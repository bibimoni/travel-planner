import { Suspense } from 'react';

import { Metadata } from 'next';

import { Login } from '@/modules/auth/components/LoginForm';
import GoogleSignIn from '@/shared/components/GoogleSignInForm';

export const metadata: Metadata = {
  title: 'Login',
};

export default function LoginPage() {
  return (
    <Suspense>
      <GoogleSignIn />
      <Login />
    </Suspense>
  );
}

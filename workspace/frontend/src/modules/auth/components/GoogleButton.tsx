'use client';

import { useRouter, useSearchParams } from 'next/navigation';

import { MOCKING_ENABLED } from '@/app/mock-provider';
import { Button } from '@/shared/components/ui/button';
import { authApi } from '@/modules/auth/services/auth.api';
import {
  afterSignIn,
  useGoogleMockLogin,
} from '@/modules/auth/services/auth.query';

/**
 * Google sign-in goes through Gin (GET /auth/google → Google → Gin callback
 * sets the session cookie → redirect to `next`). In mock mode there is no
 * redirect to follow, so it signs in as the demo user instead.
 */
export function GoogleButton({
  label = 'Tiếp tục với Google',
}: {
  label?: string;
}) {
  const router = useRouter();
  const next = useSearchParams().get('next');
  const mock = useGoogleMockLogin();

  const onClick = () => {
    if (!MOCKING_ENABLED) {
      window.location.assign(authApi.googleUrl(next ?? undefined));
      return;
    }
    mock.mutate(undefined, {
      onSuccess: user => router.push(afterSignIn(user, next)),
    });
  };

  return (
    <Button
      size='xl'
      type='button'
      variant='outline'
      onClick={onClick}
      disabled={mock.isPending}
      className='w-full font-semibold'
    >
      <span className='grid size-[22px] place-items-center rounded-full border-2 border-ink text-xs font-extrabold'>
        G
      </span>
      {label}
    </Button>
  );
}

export function AuthDivider({ label }: { label: string }) {
  return (
    <div className='my-5 flex items-center gap-3 text-[13px] text-subtle-foreground'>
      <span className='h-px flex-1 bg-border' />
      {label}
      <span className='h-px flex-1 bg-border' />
    </div>
  );
}

import { signIn } from '@/shared/lib/auth';

import { Button } from './ui/button';

export default function GoogleSignIn() {
  return (
    <form
      action={async () => {
        'use server';
        await signIn('google');
      }}
    >
      <Button type='submit' className='w-full'>
        Sign In with Google
      </Button>
    </form>
  );
}

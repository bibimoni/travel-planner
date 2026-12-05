'use client';

import { toast } from 'sonner';

import { Button } from '@/shared/components/ui/button';
import { GoogleIcon } from '@/shared/components/GoogleIcon';

/** Gin has no Google sign-in yet (UC-01-0003), so the button only says so. */
export function GoogleButton({
  label = 'Tiếp tục với Google',
}: {
  label?: string;
}) {
  return (
    <Button
      size='xl'
      type='button'
      variant='outline'
      className='w-full font-semibold'
      onClick={() => toast.info('Đăng nhập bằng Google chưa được hỗ trợ.')}
    >
      <GoogleIcon size={20} />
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

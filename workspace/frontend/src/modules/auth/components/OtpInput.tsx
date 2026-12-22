'use client';

import {
  InputOTP,
  InputOTPSlot,
  InputOTPGroup,
} from '@/shared/components/ui/input-otp';

const LENGTH = 6;

type Props = {
  value: string;
  autoFocus?: boolean;
  onChange: (value: string) => void;
};

/** Six separate boxes that fill the form width and match the 48px text inputs. */
export function OtpInput({ value, onChange, autoFocus }: Props) {
  return (
    <InputOTP
      value={value}
      maxLength={LENGTH}
      inputMode='numeric'
      onChange={onChange}
      autoFocus={autoFocus}
      containerClassName='w-full'
      autoComplete='one-time-code'
    >
      <InputOTPGroup className='w-full gap-2'>
        {Array.from({ length: LENGTH }, (_, i) => (
          <InputOTPSlot
            key={i}
            index={i}
            className='h-12 flex-1 rounded-md border bg-card text-lg font-semibold first:rounded-md first:border-l last:rounded-md'
          />
        ))}
      </InputOTPGroup>
    </InputOTP>
  );
}

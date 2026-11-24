import { InfoIcon, CircleAlertIcon, CircleCheckIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';

const STYLES = {
  success: 'border-[#BBF7D0] bg-[#F0FDF4] text-[#15803D]',
  info: 'border-primary-tint bg-primary-tint-soft text-primary-hover',
  error: 'border-destructive/30 bg-destructive-tint text-destructive-text',
};

const ICONS = {
  info: InfoIcon,
  error: CircleAlertIcon,
  success: CircleCheckIcon,
};

type FormAlertProps = {
  className?: string;
  children: React.ReactNode;
  tone?: keyof typeof STYLES;
};

export function FormAlert({
  children,
  className,
  tone = 'error',
}: FormAlertProps) {
  const Icon = ICONS[tone];
  return (
    <div
      role={tone === 'error' ? 'alert' : 'status'}
      className={cn(
        'flex gap-2.5 rounded-md border px-3.5 py-3 text-sm',
        STYLES[tone],
        className
      )}
    >
      <Icon className='mt-0.5 size-4 shrink-0' />
      <div>{children}</div>
    </div>
  );
}

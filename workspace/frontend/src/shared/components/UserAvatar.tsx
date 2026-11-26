import type { UserBrief } from '@/shared/types/domain';

import { cn, initials } from '@/shared/lib/utils';
import {
  Avatar,
  AvatarImage,
  AvatarFallback,
} from '@/shared/components/ui/avatar';

/** Stable pastel per user, matching the mockup avatar tints. */
const TINTS = [
  'bg-primary-tint text-primary-hover',
  'bg-kinetic-tint text-kinetic-text',
  'bg-warning-tint text-warning-text',
  'bg-[#DCFCE7] text-[#15803D]',
  'bg-private-tint text-private',
  'bg-secondary text-muted-foreground',
];

const tintIndex = (id: string) =>
  [...id].reduce((sum, c) => sum + c.charCodeAt(0), 0) % TINTS.length;
const tintFor = (id: string) => TINTS[tintIndex(id)];

/** Name colour matching the person's avatar (chat sender names). */
const NAME_COLORS = [
  'text-primary-hover',
  'text-kinetic-text',
  'text-warning-text',
  'text-[#15803D]',
  'text-private',
  'text-foreground',
];
export const nameColor = (id: string) => NAME_COLORS[tintIndex(id)];

const SIZES = {
  sm: 'size-8 text-xs',
  xl: 'size-20 text-2xl',
  lg: 'size-12 text-base',
  xs: 'size-6 text-[10px]',
  md: 'size-9 text-[13px]',
};

type UserAvatarProps = {
  user: UserBrief;
  className?: string;
  size?: keyof typeof SIZES;
};

export function UserAvatar({ user, className, size = 'md' }: UserAvatarProps) {
  return (
    <Avatar className={cn(SIZES[size], className)}>
      {user.avatarUrl && (
        <AvatarImage alt={user.fullName} src={user.avatarUrl} />
      )}
      <AvatarFallback className={cn('font-bold', tintFor(user.id))}>
        {initials(user.fullName)}
      </AvatarFallback>
    </Avatar>
  );
}

type AvatarStackProps = {
  max?: number;
  users: UserBrief[];
  className?: string;
  size?: keyof typeof SIZES;
};

export function AvatarStack({
  users,
  max = 4,
  className,
  size = 'sm',
}: AvatarStackProps) {
  const shown = users.slice(0, max);
  const rest = users.length - shown.length;
  return (
    <div
      className={cn(
        'flex items-center',
        size === 'xs' ? '-space-x-0.5' : '-space-x-1',
        className
      )}
    >
      {shown.map(u => (
        <UserAvatar
          user={u}
          key={u.id}
          size={size}
          className='ring-2 ring-card'
        />
      ))}
      {rest > 0 && (
        <span
          className={cn(
            'grid place-items-center rounded-full bg-secondary font-semibold text-muted-foreground ring-2 ring-card',
            SIZES[size]
          )}
        >
          +{rest}
        </span>
      )}
    </div>
  );
}

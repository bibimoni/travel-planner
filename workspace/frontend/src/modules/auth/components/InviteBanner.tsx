'use client';

import { UserAvatar } from '@/shared/components/UserAvatar';
import { useInviteLinkPreview } from '@/modules/invitations/services/invitations.query';

/** Shown on login/register when the user came from an invite link. */
export function InviteBanner({ code }: { code: string }) {
  const { data } = useInviteLinkPreview(code);
  if (!data) return null;
  return (
    <div className='mb-6 flex items-center gap-3 rounded-lg border border-primary-tint bg-primary-tint-soft p-3.5 text-sm'>
      <UserAvatar size='md' user={data.inviter} />
      <p>
        <strong>{data.inviter.fullName}</strong> mời bạn tham gia chuyến đi{' '}
        <strong>{data.trip.name}</strong>. Đăng nhập hoặc tạo tài khoản để tham
        gia.
      </p>
    </div>
  );
}

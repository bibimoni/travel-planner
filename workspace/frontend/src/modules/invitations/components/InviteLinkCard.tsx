'use client';

import Link from 'next/link';
import Image from 'next/image';
import { LockIcon } from 'lucide-react';

import { ApiError } from '@/shared/lib/api';
import { Logo } from '@/shared/components/Logo';
import { ROUTES } from '@/shared/constants/routes';
import { formatDateRange } from '@/shared/lib/format';
import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import { useMe } from '@/modules/auth/services/auth.query';
import { PageLoader } from '@/shared/components/PageLoader';
import { UserAvatar, AvatarStack } from '@/shared/components/UserAvatar';
import {
  useJoinByLink,
  useInviteLinkPreview,
} from '@/modules/invitations/services/invitations.query';

const joinedLabel = (names: string[]) =>
  names.length <= 1
    ? `${names[0] ?? ''} đã tham gia`
    : `${names.slice(0, -1).join(', ')} và ${names.at(-1)} đã tham gia`;

/** Frame inv-link (UC-04-0003): opening an invite link, signed in or not. */
export function InviteLinkCard({ code }: { code: string }) {
  const preview = useInviteLinkPreview(code);
  const me = useMe();
  const join = useJoinByLink();
  const back = ROUTES.INVITE_LINK(code);
  const query = `?invite=${code}&next=${encodeURIComponent(back)}`;

  return (
    <div className='relative grid min-h-dvh place-items-center px-4 py-20'>
      <Image
        fill
        alt=''
        priority
        sizes='100vw'
        className='object-cover'
        src='/images/places/cau-the-huc.jpg'
      />
      <div className='absolute inset-0 bg-[rgba(8,18,38,0.25)]' />
      <Logo inverted className='absolute top-6 left-6 md:left-8' />

      <div className='relative w-full max-w-[460px] rounded-xl bg-card p-6 md:p-8'>
        {preview.isPending ? (
          <PageLoader className='min-h-48' />
        ) : preview.isError ? (
          <FormAlert>
            {ApiError.from(preview.error).status === 401
              ? 'Đăng nhập rồi mở lại liên kết để xem lời mời.'
              : preview.error.message}
          </FormAlert>
        ) : (
          <>
            <p className='mb-4 flex items-center gap-3 text-[15px]'>
              <UserAvatar
                size='lg'
                className='size-10'
                user={preview.data.inviter}
              />
              <span>
                <strong>{preview.data.inviter.fullName}</strong> mời bạn tham
                gia chuyến đi
              </span>
            </p>
            <h1 className='text-[28px] leading-tight font-bold tracking-[-0.03em]'>
              {preview.data.trip.name}
            </h1>
            <p className='mb-4 text-muted-foreground'>
              {preview.data.trip.timeLabel ??
                formatDateRange(
                  preview.data.trip.startDate,
                  preview.data.trip.endDate
                )}{' '}
              · {preview.data.trip.location}
            </p>
            <div className='mb-4 flex items-center gap-3 text-sm'>
              <AvatarStack size='xs' users={preview.data.joinedMembers} />
              {joinedLabel(
                preview.data.joinedMembers.map(m =>
                  m.fullName.split(' ').pop()!
                )
              )}
            </div>
            <p className='mb-5 flex gap-2 rounded-md border border-dashed border-private/40 bg-private-tint p-3 text-sm text-private'>
              <LockIcon className='mt-0.5 size-4 shrink-0' />
              Ngân sách và giới hạn của bạn được giữ riêng tư, bạn tự chọn có
              chia sẻ hay không.
            </p>

            {preview.data.expired ? (
              <FormAlert>
                Liên kết mời đã hết hạn. Hãy xin người mời gửi liên kết mới.
              </FormAlert>
            ) : me.data ? (
              <Button
                size='xl'
                className='w-full'
                disabled={join.isPending}
                onClick={() => join.mutate(code)}
              >
                Tham gia chuyến đi
              </Button>
            ) : (
              <>
                <Button asChild size='xl' className='mb-3 w-full'>
                  <Link href={`${ROUTES.AUTH.LOGIN}${query}`}>
                    Đăng nhập để tham gia
                  </Link>
                </Button>
                <Button asChild size='lg' variant='outline' className='w-full'>
                  <Link href={`${ROUTES.AUTH.SIGNUP}${query}`}>
                    Chưa có tài khoản? Đăng ký
                  </Link>
                </Button>
                <p className='mt-4 text-center text-[13px] text-muted-foreground'>
                  Sau khi đăng nhập, bạn sẽ quay lại lời mời này.
                </p>
              </>
            )}
          </>
        )}
      </div>
    </div>
  );
}

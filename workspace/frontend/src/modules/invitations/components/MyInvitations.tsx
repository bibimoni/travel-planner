'use client';

import Link from 'next/link';

import { ApiError } from '@/shared/lib/api';
import { ROUTES } from '@/shared/constants/routes';
import { Button } from '@/shared/components/ui/button';
import { PageHero } from '@/shared/components/PageHero';
import { FormAlert } from '@/shared/components/FormAlert';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { EmptyState } from '@/shared/components/EmptyState';
import { AvatarStack } from '@/shared/components/UserAvatar';
import { useMediaQuery } from '@/shared/hooks/useMediaQuery';
import { ContentCard } from '@/shared/components/ContentCard';
import { formatRelative, formatDateRange } from '@/shared/lib/format';
import {
  useMyInvitations,
  useAcceptInvitation,
  useDeclineInvitation,
} from '@/modules/invitations/services/invitations.query';

/**
 * UC-04-0003: invitations to join a trip. Accepting makes the person a member;
 * declining is recorded for them alone and grants no access.
 */
export function MyInvitations() {
  return (
    <>
      <PageHero
        eyebrow='Lời mời'
        title='Lời mời tham gia chuyến đi'
        description='Bạn chỉ trở thành thành viên khi chấp nhận lời mời.'
      />
      <div className='container-app max-w-3xl py-8'>
        <InvitationList />
      </div>
    </>
  );
}

export function InvitationList({ compact }: { compact?: boolean }) {
  const { data, isError, refetch, isPending } = useMyInvitations();
  const accept = useAcceptInvitation();
  const decline = useDeclineInvitation();
  // The horizontal card (cover + actions) does not fit a phone or a dialog.
  const wide = useMediaQuery('(min-width: 640px)') && !compact;

  return (
    <>
      {accept.isError && (
        <FormAlert className='mb-4'>
          {ApiError.from(accept.error).message}
        </FormAlert>
      )}

      {isPending ? (
        <Skeleton className='h-48 w-full' />
      ) : isError ? (
        <EmptyState
          title='Chưa tải được lời mời'
          action={
            <Button variant='outline' onClick={() => refetch()}>
              Tải lại
            </Button>
          }
        />
      ) : data.length === 0 ? (
        <EmptyState
          title='Không có lời mời nào đang chờ'
          action={
            <Button asChild variant='outline'>
              <Link href={ROUTES.DASHBOARD}>Về trang của tôi</Link>
            </Button>
          }
        />
      ) : (
        <ul className='space-y-4'>
          {data.map(inv => (
            <li key={inv.id}>
              <ContentCard
                size='lg'
                title={inv.trip.name}
                imageAlt={inv.trip.name}
                image={inv.trip.coverUrl}
                layout={wide ? 'horizontal' : 'vertical'}
                eyebrow={`${inv.inviter.fullName} mời bạn · ${formatRelative(inv.createdAt)}`}
                note={
                  inv.joinedMembers.length > 0 && (
                    <span className='flex items-center gap-2'>
                      <AvatarStack size='xs' users={inv.joinedMembers} />
                      {inv.joinedMembers.length} người đã tham gia
                    </span>
                  )
                }
                subtitle={
                  (inv.trip.timeLabel || inv.trip.startDate) && (
                    <>
                      {inv.trip.timeLabel ??
                        formatDateRange(
                          inv.trip.startDate,
                          inv.trip.endDate
                        )}{' '}
                      {inv.trip.location && `· ${inv.trip.location}`}
                    </>
                  )
                }
                actions={
                  <>
                    <Button
                      size='sm'
                      disabled={accept.isPending}
                      onClick={() => accept.mutate(inv.id)}
                    >
                      Chấp nhận lời mời
                    </Button>
                    <Button
                      size='sm'
                      variant='outline'
                      disabled={decline.isPending}
                      onClick={() => decline.mutate(inv.id)}
                    >
                      Từ chối
                    </Button>
                  </>
                }
              />
              <p className='mt-2 text-[13px] text-muted-foreground'>
                Ngân sách và giới hạn của bạn được giữ riêng tư, bạn tự chọn có
                chia sẻ hay không.
              </p>
            </li>
          ))}
        </ul>
      )}
    </>
  );
}

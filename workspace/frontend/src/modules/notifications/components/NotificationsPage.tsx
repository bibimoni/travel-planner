'use client';

import { useState } from 'react';

import { PageHero } from '@/shared/components/PageHero';
import { InvitationsDialog } from '@/modules/invitations/components/InvitationsDialog';
import {
  ToggleGroup,
  ToggleGroupItem,
} from '@/shared/components/ui/toggle-group';
import { useNotifications } from '@/modules/notifications/services/notifications.query';

import { NotificationList } from './NotificationBell';

/** /notifications (sitemap "Thông báo", UC-05-0014): the full list with an unread filter. */
export function NotificationsPage() {
  const [filter, setFilter] = useState<'all' | 'unread'>('all');
  const [invites, setInvites] = useState(false);
  const unread = useNotifications().data?.filter(n => !n.read).length ?? 0;

  return (
    <div className='pb-16'>
      <PageHero
        title='Thông báo'
        eyebrow='Thông báo'
        description='Mở một thông báo để xem chi tiết; thông báo đã mở được đánh dấu đã đọc.'
      >
        <div className='mx-auto max-w-3xl overflow-hidden rounded-xl bg-card shadow-panel'>
          <div className='flex items-center justify-between gap-3 border-b px-4 py-3'>
            <p className='font-bold'>
              {unread ? `${unread} chưa đọc` : 'Đã đọc hết'}
            </p>
            <ToggleGroup
              type='single'
              value={filter}
              className='rounded-md bg-secondary p-0.5'
              onValueChange={v => v && setFilter(v as 'all' | 'unread')}
            >
              <ToggleGroupItem value='all' className='h-8 px-3 text-sm'>
                Tất cả
              </ToggleGroupItem>
              <ToggleGroupItem value='unread' className='h-8 px-3 text-sm'>
                Chưa đọc
              </ToggleGroupItem>
            </ToggleGroup>
          </div>
          <NotificationList
            filter={filter}
            onInvitations={() => setInvites(true)}
          />
        </div>
      </PageHero>
      <InvitationsDialog open={invites} onClose={() => setInvites(false)} />
    </div>
  );
}

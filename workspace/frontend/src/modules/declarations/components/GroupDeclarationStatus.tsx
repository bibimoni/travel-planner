'use client';

import { toast } from 'sonner';
import { BellIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { isGinTripId } from '@/modules/trips/tripId';
import { Button } from '@/shared/components/ui/button';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { UserAvatar } from '@/shared/components/UserAvatar';
import {
  useRemindDeclaration,
  useDeclarationOverview,
} from '@/modules/declarations/services/declarations.query';

const STATUS = {
  draft: { label: 'Nháp', cls: 'bg-warning-tint text-warning-text' },
  confirmed: { label: 'Đã xác nhận', cls: 'bg-[#DCFCE7] text-[#15803D]' },
  none: { label: 'Chưa khai báo', cls: 'bg-secondary text-muted-foreground' },
};

const PREFIX_LABELS: [RegExp, string][] = [
  [/^rảnh\s+/i, 'Rảnh'],
  [/^ngân sách\s+/i, 'Ngân sách'],
  [/^phải đến\s+/i, 'Phải đến'],
  [/^muốn đến\s+/i, 'Muốn đến'],
];

function SharedSummaryList({ summary }: { summary: string }) {
  const parts = summary
    .split(/\s*·\s*/)
    .flatMap(part => part.split(/\s*;\s*/))
    .map(s => s.trim())
    .filter(Boolean);

  const rows: { label: string; value: string }[] = [];
  const tags: string[] = [];

  for (const part of parts) {
    const matched = PREFIX_LABELS.find(([re]) => re.test(part));
    if (matched) {
      rows.push({ label: matched[1], value: part.replace(matched[0], '') });
      continue;
    }
    const colon = part.indexOf(': ');
    if (colon > 0 && colon < 28) {
      rows.push({
        label: part.slice(0, colon),
        value: part.slice(colon + 2),
      });
      continue;
    }
    tags.push(part);
  }

  return (
    <div className='mt-2 space-y-2'>
      {rows.length > 0 && (
        <dl className='space-y-1.5 text-xs'>
          {rows.map((row, idx) => (
            <div key={`${row.label}-${idx}`} className='leading-relaxed'>
              <dt className='inline font-medium text-muted-foreground'>
                {row.label}:{' '}
              </dt>
              <dd className='inline text-foreground'>{row.value}</dd>
            </div>
          ))}
        </dl>
      )}
      {tags.length > 0 && (
        <div className='flex flex-wrap gap-1.5'>
          {tags.map((tag, idx) => (
            <span
              key={`${tag}-${idx}`}
              className='rounded-md bg-secondary px-2 py-0.5 text-[11px] font-medium text-muted-foreground'
            >
              {tag}
            </span>
          ))}
        </div>
      )}
    </div>
  );
}

/**
 * UC-05-0010: everyone's declaration status. Only fields people chose to
 * share are listed; a draft shows no values at all.
 */
export function GroupDeclarationStatus({
  tripId,
  canRemind,
}: {
  tripId: string;
  canRemind: boolean;
}) {
  const { data, isPending } = useDeclarationOverview(tripId);
  const remind = useRemindDeclaration(tripId);

  if (isPending) return <Skeleton className='h-32 w-full' />;
  if (!data) return null;

  const counts = (['confirmed', 'draft', 'none'] as const).map(
    k => data.members.filter(m => m.status === k).length
  );

  return (
    <section aria-label='Tình trạng khai báo'>
      <h3 className='font-bold'>Tình trạng khai báo</h3>
      <p className='mb-3 text-sm text-muted-foreground'>
        {counts[0]}/{data.members.length} đã xác nhận · {counts[1]} nháp ·{' '}
        {counts[2]} chưa khai báo
      </p>
      <ul className='space-y-3'>
        {data.members.map(m => (
          <li key={m.user.id} className='flex gap-3'>
            <UserAvatar size='sm' user={m.user} />
            <div className='min-w-0 flex-1 text-sm'>
              <p className='flex flex-wrap items-center gap-2'>
                <strong>{m.isMe ? 'Bạn' : m.user.fullName}</strong>
                <span
                  className={cn(
                    'rounded-full px-2 py-0.5 text-[11px] font-bold',
                    STATUS[m.status].cls
                  )}
                >
                  {STATUS[m.status].label}
                </span>
              </p>
              {m.status === 'confirmed' && m.sharedSummary && (
                <SharedSummaryList summary={m.sharedSummary} />
              )}
              {m.status === 'confirmed' && m.privateSummary && (
                <p className='text-[13px] text-subtle-foreground'>
                  {m.privateSummary}
                </p>
              )}
              {m.status === 'draft' && (
                <p className='text-muted-foreground'>Đang lưu nháp.</p>
              )}
              {m.status === 'none' && (
                <>
                  <p className='text-muted-foreground'>Chưa khai báo.</p>
                  {/* The server has no reminder to send yet. */}
                  {canRemind && !m.isMe && !isGinTripId(tripId) && (
                    <Button
                      size='xs'
                      variant='outline'
                      className='mt-1.5'
                      disabled={remind.isPending}
                      onClick={() =>
                        remind.mutate(m.user.id, {
                          onSuccess: () =>
                            toast.success(
                              `Đã nhắc ${m.user.fullName} khai báo.`
                            ),
                        })
                      }
                    >
                      <BellIcon /> Nhắc khai báo
                    </Button>
                  )}
                </>
              )}
            </div>
          </li>
        ))}
      </ul>
      <p className='mt-3 text-[13px] text-muted-foreground'>
        Mỗi người chỉ thấy những mục người khác chọn chia sẻ.
      </p>
    </section>
  );
}

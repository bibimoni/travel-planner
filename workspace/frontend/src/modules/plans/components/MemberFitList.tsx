import type { MemberFit } from '@/modules/plans/types';

import { UserAvatar } from '@/shared/components/UserAvatar';

/** Mức đáp ứng of a plan for each member, within what they share (UC-07-0004 step 2). */
export function MemberFitList({ fits }: { fits: MemberFit[] }) {
  return (
    <section aria-label='Mức hợp với từng thành viên'>
      <h2 className='mb-2 text-sm font-bold'>Mức hợp với từng thành viên</h2>
      <ul className='grid gap-2 sm:grid-cols-2 lg:grid-cols-3'>
        {fits.map(m => (
          <li
            key={m.user.id}
            className='flex items-center gap-3 rounded-lg bg-card p-3 shadow-card'
          >
            <UserAvatar size='sm' user={m.user} />
            <div className='min-w-0 flex-1'>
              <p className='truncate text-sm font-semibold'>
                {m.user.fullName}
              </p>
              <p className='text-xs text-muted-foreground'>
                {m.note ?? 'Theo các mục họ chia sẻ'}
              </p>
            </div>
            <span className='tnum font-bold text-primary'>
              {m.score === null ? '—' : `${m.score}%`}
            </span>
          </li>
        ))}
      </ul>
    </section>
  );
}

'use client';

import type { Plan } from '../types';

import { useState } from 'react';

import { formatVnd } from '@/shared/lib/format';
import { Input } from '@/shared/components/ui/input';
import { Label } from '@/shared/components/ui/label';
import { Button } from '@/shared/components/ui/button';

import { categoryLabel } from '../planView';

const timeFormatter = new Intl.DateTimeFormat('vi-VN', {
  hour12: false,
  hour: '2-digit',
  minute: '2-digit',
  timeZone: 'Asia/Ho_Chi_Minh',
});

export function PlanCard({
  plan,
  onKeep,
}: {
  plan: Plan;
  onKeep?: (name: string) => Promise<void>;
}) {
  const [busy, setBusy] = useState(false);
  const [name, setName] = useState('');

  const keep = async () => {
    if (!onKeep) return;
    setBusy(true);
    try {
      await onKeep(name.trim());
    } finally {
      setBusy(false);
    }
  };

  return (
    <article className='rounded-xl border bg-card p-5 shadow-card'>
      <div className='flex flex-wrap items-start justify-between gap-3'>
        <div>
          <h3 className='text-lg font-bold'>{plan.title}</h3>
          <p className='mt-1 text-sm text-muted-foreground'>
            {plan.startDate} – {plan.endDate} · Ước tính{' '}
            <span className='tnum font-semibold text-foreground'>
              {formatVnd(plan.totalCostVnd)}
            </span>
          </p>
        </div>
        {plan.status === 'kept' && (
          <span className='rounded-full bg-primary-tint px-3 py-1 text-xs font-semibold text-primary'>
            Đã giữ
          </span>
        )}
      </div>

      <div className='mt-5 space-y-5'>
        {plan.days.map(day => (
          <section key={day.day} aria-label={`Ngày ${day.day}`}>
            <h4 className='mb-2 font-semibold'>Ngày {day.day}</h4>
            {day.items.length === 0 ? (
              <p className='text-sm text-muted-foreground'>
                Không có điểm dừng.
              </p>
            ) : (
              <ol className='space-y-2'>
                {day.items.map(item => (
                  <li
                    key={`${day.day}-${item.seq}-${item.placeId}`}
                    className='grid gap-1 rounded-lg bg-secondary/60 p-3 sm:grid-cols-[120px_1fr_auto] sm:items-center'
                  >
                    <span className='tnum text-sm font-semibold'>
                      {timeFormatter.format(new Date(item.arriveAt))} –{' '}
                      {timeFormatter.format(new Date(item.departAt))}
                    </span>
                    <span>
                      <span className='block text-sm font-medium'>
                        {item.seq}. <span>{item.placeName}</span>
                      </span>
                      {item.category && (
                        <span className='text-xs text-muted-foreground'>
                          {categoryLabel(item.category)}
                        </span>
                      )}
                    </span>
                    <span className='tnum text-sm font-semibold'>
                      {formatVnd(item.estCostVnd)}
                    </span>
                  </li>
                ))}
              </ol>
            )}
          </section>
        ))}
      </div>

      {onKeep && plan.status === 'suggested' && (
        <div className='mt-5 flex flex-col gap-2 border-t pt-4 sm:flex-row sm:items-end'>
          <div className='flex-1 space-y-1.5'>
            <Label htmlFor={`plan-name-${plan.id}`}>Tên phương án</Label>
            <Input
              value={name}
              id={`plan-name-${plan.id}`}
              placeholder='Để trống để dùng “Phương án N”'
              onChange={event => setName(event.target.value)}
            />
          </div>
          <Button onClick={keep} disabled={busy}>
            {busy ? 'Đang giữ…' : 'Giữ phương án'}
          </Button>
        </div>
      )}
    </article>
  );
}

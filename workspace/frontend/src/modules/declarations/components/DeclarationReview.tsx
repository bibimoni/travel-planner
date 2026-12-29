'use client';

import type {
  Declaration,
  DeclaredPlace,
  ShareableField,
} from '@/modules/declarations/types';

import { useState } from 'react';

import { cn } from '@/shared/lib/utils';
import { fieldValue } from '@/modules/declarations/format';
import { SHARE_FIELDS } from '@/modules/declarations/constants';
import { useMapPlaces } from '@/modules/assistant-mock/useMapPlaces';
import {
  ToggleGroup,
  ToggleGroupItem,
} from '@/shared/components/ui/toggle-group';

type DeclarationReviewProps = {
  /** Show the choices as plain text (already confirmed). */
  readOnly?: boolean;
  intro?: React.ReactNode;
  /** The server keeps walking inside the limits, so it is shared along with them. */
  walkingFollows?: boolean;
  declaration: Declaration;
  /** Buttons under the list (Xác nhận / Sửa / Lưu nháp). */
  actions?: React.ReactNode;
  shared: Declaration['shared'];
  onSharedChange: (next: Declaration['shared']) => void;
};

const MAX_VISIBLE_PLACES = 6;

function DeclaredPlacesSummary({ places }: { places: DeclaredPlace[] }) {
  const [expanded, setExpanded] = useState(false);
  const shown = expanded ? places : places.slice(0, MAX_VISIBLE_PLACES);
  const extra = places.length - MAX_VISIBLE_PLACES;
  const must = shown.filter(p => p.priority === 'required');
  const prefer = shown.filter(p => p.priority !== 'required');

  const groups: {
    key: string;
    label: string;
    pillClass: string;
    items: DeclaredPlace[];
  }[] = [
    {
      key: 'must',
      items: must,
      label: 'Bắt buộc',
      pillClass: 'border-primary/25 bg-primary-tint-soft text-primary-hover',
    },
    {
      key: 'prefer',
      items: prefer,
      label: 'Ưu tiên',
      pillClass: 'border-border bg-secondary text-foreground',
    },
  ].filter(g => g.items.length > 0);

  return (
    <div className='mt-1.5 space-y-2'>
      {groups.map(group => (
        <div key={group.key} className='space-y-1'>
          <p className='text-[11px] font-semibold text-muted-foreground'>
            {group.label}
          </p>
          <div className='flex flex-wrap gap-1.5'>
            {group.items.map(p => (
              <span
                key={p.placeId}
                className={cn(
                  'rounded-md border px-2 py-0.5 text-xs font-medium',
                  group.pillClass
                )}
              >
                {p.name}
              </span>
            ))}
          </div>
        </div>
      ))}
      {extra > 0 && (
        <button
          type='button'
          onClick={() => setExpanded(v => !v)}
          className='text-xs font-semibold text-primary underline-offset-2 hover:underline'
        >
          {expanded ? 'Thu gọn' : `Xem thêm ${extra} địa điểm`}
        </button>
      )}
    </div>
  );
}

/**
 * Step 5 of UC-05-0008: HarmoTrek read the request into fields; the owner
 * chooses what to share. Everything is private unless they pick "Chia sẻ"
 * (FR-13), and nothing is saved until they confirm.
 */
export function DeclarationReview({
  intro,
  shared,
  actions,
  readOnly,
  declaration,
  onSharedChange,
  walkingFollows,
}: DeclarationReviewProps) {
  // Gin stores only place ids; their names come from the map's list.
  const places = useMapPlaces();
  const named = {
    ...declaration,
    places: declaration.places.map(p => ({
      ...p,
      name: places.data?.find(x => x.id === p.placeId)?.name ?? p.name,
    })),
  };
  const rows = SHARE_FIELDS.map(f => ({
    ...f,
    value: fieldValue(named, f.key),
  }));

  const set = (key: ShareableField, on: boolean) =>
    onSharedChange({ ...shared, [key]: on });

  return (
    <div>
      {intro && <p className='mb-2 text-sm text-muted-foreground'>{intro}</p>}
      <dl className='divide-y'>
        {rows.map(r => (
          <div key={r.key} className='flex items-center gap-3 py-2'>
            <div className='min-w-0 flex-1'>
              <dt className='text-xs text-muted-foreground'>{r.label}</dt>
              {r.key === 'places' && named.places.length > 0 ? (
                <dd>
                  <DeclaredPlacesSummary places={named.places} />
                </dd>
              ) : (
                <dd
                  className={cn(
                    'text-sm font-semibold',
                    !r.value && 'font-normal text-subtle-foreground italic'
                  )}
                >
                  {r.value ?? 'Chưa khai báo'}
                </dd>
              )}
            </div>
            {r.value &&
              (walkingFollows && r.key === 'walking' ? (
                <span className='text-xs text-muted-foreground'>
                  Theo mức chia sẻ của “Giới hạn khác”
                </span>
              ) : readOnly ? (
                <span
                  className={cn(
                    'rounded-full px-2.5 py-0.5 text-xs font-semibold',
                    shared[r.key]
                      ? 'bg-primary-tint text-primary-hover'
                      : 'bg-private-tint text-private'
                  )}
                >
                  {shared[r.key] ? 'Chia sẻ' : 'Riêng tư'}
                </span>
              ) : (
                <ToggleGroup
                  size='sm'
                  type='single'
                  aria-label={`Mức chia sẻ: ${r.label}`}
                  value={shared[r.key] ? 'share' : 'private'}
                  className='shrink-0 rounded-md bg-secondary p-0.5'
                  onValueChange={v => v && set(r.key, v === 'share')}
                >
                  <ToggleGroupItem
                    value='share'
                    className='h-7 px-2.5 text-xs data-[state=on]:bg-primary-tint data-[state=on]:text-primary-hover'
                  >
                    Chia sẻ
                  </ToggleGroupItem>
                  <ToggleGroupItem
                    value='private'
                    className='h-7 px-2.5 text-xs data-[state=on]:bg-private-tint data-[state=on]:text-private'
                  >
                    Riêng tư
                  </ToggleGroupItem>
                </ToggleGroup>
              ))}
          </div>
        ))}
      </dl>
      {actions && <div className='mt-3 flex flex-wrap gap-2'>{actions}</div>}
    </div>
  );
}

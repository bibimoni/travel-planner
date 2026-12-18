import type { Declaration } from '@/modules/declarations/types';
import type { PlanParameters, PlanParameterMessage } from '../types';

import { camelCase } from 'lodash';

import { cn } from '@/shared/lib/utils';
import { formatWeekdayDate } from '@/shared/lib/format';
import { fieldValue } from '@/modules/declarations/format';
import { UserAvatar } from '@/shared/components/UserAvatar';
import { SHARE_FIELDS } from '@/modules/declarations/constants';

import {
  planParameterValueText,
  planParameterFieldLabel,
  planParameterSourceLabel,
} from './planParameterLabels';

const DECLARATIONS: Record<string, { tone: string; label: string }> = {
  confirmed: { label: 'Đã xác nhận', tone: 'text-[#15803D]' },
  draft: { label: 'Nháp, chưa tính', tone: 'text-warning-text' },
  none: { label: 'Chưa khai, chưa tính', tone: 'text-muted-foreground' },
};

const MEMBER_FIELDS = ['place_types', 'activities', 'avoid', 'travel_pace'];
const TRIP_FIELDS = ['budget_vnd', 'plan_count', 'max_leg_minutes'];

const day = (value: unknown) =>
  typeof value === 'string' && value ? formatWeekdayDate(value) : null;

function Row({
  label,
  source,
  children,
}: {
  label: string;
  source?: string;
  children: React.ReactNode;
}) {
  return (
    <div className='grid grid-cols-[9rem_1fr] gap-3 py-3'>
      <dt className='font-semibold text-muted-foreground'>{label}</dt>
      <dd>
        {children}
        {source && (
          <span className='block text-xs text-muted-foreground'>{source}</span>
        )}
      </dd>
    </div>
  );
}

function Messages({
  title,
  messages,
}: {
  title: string;
  messages?: PlanParameterMessage[];
}) {
  if (!messages?.length) return null;
  return (
    <section aria-label={title} className='space-y-2'>
      <h3 className='text-sm font-semibold'>{title}</h3>
      <ul className='space-y-2'>
        {messages.map((message, index) => (
          <li
            key={`${message.text}-${index}`}
            className='rounded-md bg-amber-50 p-3 text-sm text-amber-950'
          >
            <p>{message.text}</p>
            {message.quote && !message.text.includes(message.quote) && (
              <p className='mt-1 text-xs'>Trích: “{message.quote}”</p>
            )}
          </li>
        ))}
      </ul>
    </section>
  );
}

export function CurrentPlanParameters({
  viewerId,
  parameters,
  avatars = {},
  declarations,
}: {
  viewerId?: string;
  parameters: PlanParameters;
  /** Avatar URL by user id; members without one show their initials. */
  avatars?: Record<string, string | undefined>;
  /** Readable declaration by user id; replaces the free-text chips. */
  declarations?: Record<string, undefined | Declaration>;
}) {
  const placeNames = new Map(
    [
      ...(parameters.requiredPlaces ?? []),
      ...(parameters.preferredPlaces ?? []),
    ].map(p => [p.placeId, p.name])
  );
  const fields = parameters.fields ?? {};
  const field = (name: string) => fields[camelCase(name)] ?? fields[name];
  const places = [
    ...(parameters.requiredPlaces ?? []).map(p => ({ ...p, flag: 'Bắt buộc' })),
    ...(parameters.preferredPlaces ?? []).map(p => ({ ...p, flag: 'Ưu tiên' })),
  ];
  const start = field('start_date');
  const end = field('end_date');
  const days = field('days');
  const range = [...new Set([day(start?.value), day(end?.value)])]
    .filter(Boolean)
    .join(' – ');
  return (
    <section className='space-y-4 text-sm' aria-label='Tham số gợi ý hiện tại'>
      <p className='text-muted-foreground'>
        HarmoTrek sẽ lập phương án từ các thông tin dưới đây.
      </p>

      <section aria-label='Thành viên và yêu cầu cá nhân'>
        <h3 className='font-semibold text-muted-foreground'>
          Thành viên được tính
        </h3>
        <ul className='mt-2 space-y-3'>
          {(parameters.members ?? []).map(member => {
            const status = DECLARATIONS[member.declarationStatus];
            const declared = declarations?.[member.userId];
            const chips = [
              ...MEMBER_FIELDS.flatMap(name => {
                const value =
                  member.fields?.[camelCase(name)] ?? member.fields?.[name];
                const empty =
                  !value?.value ||
                  (Array.isArray(value.value) && !value.value.length);
                return empty
                  ? []
                  : [
                      `${planParameterFieldLabel(name)}: ${planParameterValueText(name, value.value)}`,
                    ];
              }),
              ...(member.notes ?? []).flatMap(note =>
                String(note.value).split('; ')
              ),
            ];
            return (
              <li key={member.userId} className='flex gap-3'>
                <UserAvatar
                  user={{
                    id: member.userId,
                    fullName: member.name,
                    username: member.name,
                    avatarUrl: avatars[member.userId],
                  }}
                />
                <div className='min-w-0 flex-1'>
                  <div className='flex min-h-9 flex-wrap items-center justify-between gap-2'>
                    <p className='text-[15px] font-semibold'>{member.name}</p>
                    <span className={cn('font-semibold', status?.tone)}>
                      {status?.label ?? 'Chưa rõ trạng thái'}
                    </span>
                  </div>
                  {declared && (
                    <dl className='divide-y rounded-lg border px-3'>
                      {SHARE_FIELDS.map(({ key, label }) => {
                        const value = fieldValue(
                          {
                            ...declared,
                            places: declared.places.map(p => ({
                              ...p,
                              name: placeNames.get(p.placeId) ?? p.name,
                            })),
                          },
                          key
                        );
                        const hidden =
                          member.userId !== viewerId &&
                          !declared.shared[
                            key === 'walking' ? 'constraints' : key
                          ];
                        return (
                          <div
                            key={key}
                            className='grid grid-cols-[9rem_1fr] gap-2 py-1.5'
                          >
                            <dt className='text-muted-foreground'>{label}</dt>
                            <dd
                              className={cn(
                                value && !hidden
                                  ? 'font-semibold'
                                  : 'text-muted-foreground italic'
                              )}
                            >
                              {hidden ? 'Riêng tư' : (value ?? 'Chưa khai')}
                            </dd>
                          </div>
                        );
                      })}
                      {declared.note && (
                        <div className='grid grid-cols-[9rem_1fr] gap-2 py-1.5'>
                          <dt className='text-muted-foreground'>Ghi chú</dt>
                          <dd>{declared.note}</dd>
                        </div>
                      )}
                    </dl>
                  )}
                  {!declarations && chips.length > 0 && (
                    <ul className='flex flex-wrap gap-1.5'>
                      {chips.map((chip, i) => (
                        <li
                          key={i}
                          className='rounded-full bg-secondary px-2.5 py-0.5 text-xs'
                        >
                          {chip}
                        </li>
                      ))}
                    </ul>
                  )}
                </div>
              </li>
            );
          })}
        </ul>
      </section>

      <dl className='divide-y border-t'>
        {(range || days) && (
          <Row
            label='Thời gian'
            source={planParameterSourceLabel((start ?? days)?.source)}
          >
            {[range, days && `${String(days.value)} ngày`]
              .filter(Boolean)
              .join(' · ')}
          </Row>
        )}
        {TRIP_FIELDS.map(name => {
          const item = field(name);
          if (!item || item.value === null || item.value === '') return null;
          return (
            <Row
              key={name}
              label={planParameterFieldLabel(name)}
              source={planParameterSourceLabel(item.source)}
            >
              {planParameterValueText(name, item.value)}
            </Row>
          );
        })}
        {places.length > 0 && (
          <Row label='Địa điểm đã chọn'>
            <ul className='flex flex-wrap gap-1.5'>
              {places.map(place => (
                <li
                  key={`${place.placeId}-${place.flag}`}
                  className='rounded-full bg-primary/10 px-2.5 py-0.5 text-xs font-medium text-primary'
                >
                  {place.name} · {place.flag}
                </li>
              ))}
            </ul>
          </Row>
        )}
      </dl>

      {(parameters.conditions ?? []).length > 0 && (
        <section className='space-y-2' aria-label='Tình trạng thành viên'>
          <h3 className='text-sm font-semibold'>Tình trạng thành viên</h3>
          {(parameters.conditions ?? []).map(condition => (
            <article
              className='rounded-lg border p-3 text-sm'
              key={`${condition.memberId}-${condition.quote}`}
            >
              <p className='font-medium'>
                {condition.memberName}: {condition.label}
              </p>
              <blockquote className='mt-1 text-xs text-muted-foreground'>
                “{condition.quote}” ·{' '}
                {planParameterSourceLabel(condition.source)}
              </blockquote>
              <ul className='mt-2 space-y-1'>
                {condition.effects.map((effect, index) => (
                  <li key={index}>
                    {effect.text}
                    {effect.level && ` Mức ${effect.level}.`}
                  </li>
                ))}
              </ul>
            </article>
          ))}
        </section>
      )}

      <Messages title='Lưu ý trước khi gợi ý' messages={parameters.warnings} />
      <Messages
        messages={parameters.unapplied}
        title='Ghi chú chưa được áp dụng'
      />
      <Messages title='Xung đột cần xử lý' messages={parameters.conflicts} />

      {(parameters.missingFields ?? []).length > 0 && (
        <p className='text-sm text-amber-900'>
          Còn thiếu:{' '}
          {(parameters.missingFields ?? [])
            .map(planParameterFieldLabel)
            .join(', ')}
          .
        </p>
      )}
    </section>
  );
}

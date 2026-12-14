import type { PlanParameters, PlanParameterMessage } from '../types';

import { camelCase } from 'lodash';

import {
  planParameterValueText,
  planParameterFieldLabel,
  planParameterSourceLabel,
} from './planParameterLabels';

const DECLARATION_LABELS: Record<string, string> = {
  draft: 'Bản nháp',
  confirmed: 'Đã xác nhận',
  none: 'Chưa có yêu cầu cá nhân',
};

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
  parameters,
}: {
  parameters: PlanParameters;
}) {
  const fields = parameters.fields ?? {};
  const memberFields = ['place_types', 'activities', 'avoid', 'travel_pace'];
  const places = [
    ...((parameters.requiredPlaces ?? []).map(place => ({
      ...place,
      flag: 'Bắt buộc',
    })) ?? []),
    ...((parameters.preferredPlaces ?? []).map(place => ({
      ...place,
      flag: 'Ưu tiên',
    })) ?? []),
  ];
  return (
    <section
      aria-label='Tham số gợi ý hiện tại'
      className='space-y-5 rounded-xl border bg-card p-5'
    >
      <div>
        <h2 className='text-lg font-bold'>Tham số gợi ý hiện tại</h2>
        <p className='mt-1 text-sm text-muted-foreground'>
          Dữ liệu hiện có của chuyến đi và nguồn của từng giá trị.
        </p>
      </div>

      <dl className='grid gap-3 sm:grid-cols-2 lg:grid-cols-4'>
        {[
          'days',
          'plan_count',
          'budget_vnd',
          'start_date',
          'end_date',
          'max_leg_minutes',
        ].map(name => {
          const field = fields[camelCase(name)] ?? fields[name];
          if (!field) return null;
          return (
            <div key={name} className='rounded-lg bg-secondary/50 p-3'>
              <dt className='text-xs font-medium text-muted-foreground'>
                {planParameterFieldLabel(name)}
              </dt>
              <dd className='mt-1 text-sm font-semibold'>
                {planParameterValueText(name, field.value)}
              </dd>
              <dd className='mt-1 text-xs text-muted-foreground'>
                {planParameterSourceLabel(field.source)}
              </dd>
            </div>
          );
        })}
      </dl>

      <section aria-label='Thành viên và yêu cầu cá nhân'>
        <h3 className='text-sm font-semibold'>Thành viên và yêu cầu cá nhân</h3>
        <ul className='mt-2 grid gap-3 md:grid-cols-2'>
          {(parameters.members ?? []).map(member => (
            <li key={member.userId} className='rounded-lg border p-3 text-sm'>
              <div className='flex flex-wrap items-center justify-between gap-2'>
                <p className='font-semibold'>{member.name}</p>
                <span className='text-xs text-muted-foreground'>
                  {DECLARATION_LABELS[member.declarationStatus] ??
                    'Chưa rõ trạng thái'}
                </span>
              </div>
              <p className='mt-1 text-xs text-muted-foreground'>
                {planParameterSourceLabel(member.source)}
              </p>
              <dl className='mt-2 space-y-1'>
                {memberFields.map(name => {
                  const field =
                    member.fields?.[camelCase(name)] ?? member.fields?.[name];
                  if (!field) return null;
                  return (
                    <div key={name} className='flex gap-2 text-xs'>
                      <dt className='shrink-0 text-muted-foreground'>
                        {planParameterFieldLabel(name)}:
                      </dt>
                      <dd>{planParameterValueText(name, field.value)}</dd>
                    </div>
                  );
                })}
              </dl>
              {(member.notes ?? []).map((note, index) => (
                <p key={index} className='mt-2 text-xs'>
                  Ghi chú: {note.value}
                </p>
              ))}
            </li>
          ))}
        </ul>
      </section>

      {places.length > 0 && (
        <section aria-label='Địa điểm đã chọn'>
          <h3 className='text-sm font-semibold'>Địa điểm đã chọn</h3>
          <ul className='mt-2 space-y-2'>
            {places.map(place => (
              <li
                key={`${place.placeId}-${place.flag}`}
                className='flex flex-wrap items-center gap-2 text-sm'
              >
                <span>{place.name}</span>
                <span className='rounded-full bg-primary/10 px-2 py-0.5 text-xs font-medium text-primary'>
                  {place.flag}
                </span>
                <span className='text-xs text-muted-foreground'>
                  {planParameterSourceLabel(place.source)}
                </span>
              </li>
            ))}
          </ul>
        </section>
      )}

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

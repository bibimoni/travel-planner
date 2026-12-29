import { useState } from 'react';

import { it, expect, afterEach } from 'vitest';
import userEvent from '@testing-library/user-event';
import { render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

import { http } from '@/shared/lib/api';
import { serveGin } from '@/tests/ginStub';

import { DeclarationPanel } from './DeclarationPanel';

const tripId = '60a74da1-56c2-4763-afcd-35b1498a3c6e';
const base = `/trips/${tripId}`;

/** The step lives in the URL on the trip screen; here it lives in state. */
function Panel() {
  const [step, setStep] = useState<'form' | 'review'>('form');
  return (
    <DeclarationPanel
      step={step}
      tripId={tripId}
      readOnly={false}
      canRemind={false}
      onStepChange={setStep}
    />
  );
}

const previousAdapter = http.defaults.adapter;
afterEach(() => {
  http.defaults.adapter = previousAdapter;
});

it('opens the review of a saved draft that was not changed', async () => {
  serveGin({
    'GET /map/places': () => ({ data: { places: [] } }),
    [`GET ${base}/requirements`]: () => ({
      data: { members: [], confirmed_count: 0, my_status: 'draft' },
    }),
    [`GET ${base}`]: () => ({
      data: {
        id: tripId,
        members: [],
        name: 'Hà Nội',
        status: 'planning',
        end_date: '2030-05-11',
        start_date: '2030-05-10',
      },
    }),
    [`GET ${base}/requirements/me`]: () => ({
      data: {
        user_id: 'an',
        condition: '',
        status: 'draft',
        constraints: '',
        shared_fields: [],
        confirmed_at: null,
        budget_max: 500000,
        required_place_ids: [],
        preferred_place_ids: [],
        dates: [{ end_date: '2030-05-11', start_date: '2030-05-10' }],
      },
    }),
  });
  render(
    <QueryClientProvider
      client={
        new QueryClient({ defaultOptions: { queries: { retry: false } } })
      }
    >
      <Panel />
    </QueryClientProvider>
  );

  await userEvent.click(await screen.findByRole('button', { name: 'Xem lại' }));

  expect(screen.getByRole('button', { name: 'Xác nhận' })).toBeInTheDocument();
});

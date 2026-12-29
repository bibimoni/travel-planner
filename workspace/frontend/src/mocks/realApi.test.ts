import { it, expect } from 'vitest';
import { matchRequestUrl } from 'msw';

import { REAL_API_PATHS } from './realApi';

const GIN = '/trips/60a74da1-56c2-4763-afcd-35b1498a3c6e';
const MOCK = '/trips/t-phoco';

const reachesGin = (method: string, path: string) =>
  REAL_API_PATHS.some(route => {
    const { params, matches } = matchRequestUrl(
      new URL(`http://localhost/api/v1${path}`),
      `http://localhost${route.url}`
    );
    return (
      matches &&
      (!route.method || route.method === method) &&
      (!route.when || route.when(params ?? {}))
    );
  });

it.each([
  ['POST', '/plans/suggest'],
  ['GET', '/plans/plan-1/paths'],
  ['POST', '/plans/plan-1/finalize'],
  ['GET', '/live'],
  ['GET', '/itinerary.ics'],
  ['QUERY', '/adjustments/alternatives'],
  ['POST', '/adjustments'],
  ['POST', '/adjustments/adj-1/post'],
  ['POST', '/adjustments/adj-1/apply'],
  ['POST', '/end'],
])('%s %s goes to Gin for a real trip only', (method, path) => {
  expect(reachesGin(method, GIN + path)).toBe(true);
  expect(reachesGin(method, MOCK + path)).toBe(false);
});

it('keeps tracking settings with Gin: they belong to the person, not to a trip', () => {
  expect(reachesGin('GET', '/me/tracking-settings')).toBe(true);
  expect(reachesGin('PUT', '/me/tracking-settings')).toBe(true);
});

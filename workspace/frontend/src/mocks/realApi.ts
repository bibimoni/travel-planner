import { api } from './http';

type RealRoute = {
  url: string;
  method?: string;
  /** Extra check on path params; false leaves the request to the mocks. */
  when?: (
    params: Record<string, string | undefined | readonly string[]>
  ) => boolean;
};

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

/**
 * Routes served by the Gin API (first slice): MSW lets them through, the rest
 * of the app stays mocked. Trip ids from Gin are UUIDs; mock trips are not.
 */
export const REAL_API_PATHS: RealRoute[] = [
  { url: api('/auth/login') },
  { url: api('/auth/logout') },
  { url: api('/auth/refresh') },
  { url: api('/auth/register') },
  { url: api('/auth/register/verify') },
  { url: api('/auth/password/forgot') },
  { url: api('/auth/password/reset') },
  { url: api('/me') },
  { url: api('/me/*') },
  { url: api('/users/search') },
  { url: api('/friends') },
  { url: api('/friends/*') },
  { url: api('/notifications') },
  { url: api('/notifications/*') },
  { method: 'POST', url: api('/trips') },
  { method: 'POST', url: api('/uploads/images') },
  {
    method: 'GET',
    url: api('/trips/:tripId'),
    when: p => UUID.test(String(p.tripId)),
  },
  {
    method: 'PATCH',
    url: api('/trips/:tripId'),
    when: p => UUID.test(String(p.tripId)),
  },
];

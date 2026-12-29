import { isGinTripId } from '@/modules/trips/tripId';

import { api } from './http';

type RealRoute = {
  url: string;
  method?: string;
  /** Extra check on path params; false leaves the request to the mocks. */
  when?: (
    params: Record<string, string | undefined | readonly string[]>
  ) => boolean;
};

const ginTrip: NonNullable<RealRoute['when']> = p =>
  typeof p.tripId === 'string' && isGinTripId(p.tripId);

/**
 * Routes served by the Gin API: MSW lets them through, the rest
 * of the app stays mocked. Trip ids from Gin are UUIDs; mock trips are not.
 */
export const REAL_API_PATHS: RealRoute[] = [
  { url: api('/terms/current') },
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
  { method: 'GET', url: api('/map/places') },
  { url: api('/friends/*') },
  { url: api('/notifications') },
  { url: api('/notifications/*') },
  { method: 'POST', url: api('/matrix/login-token') },
  { when: ginTrip, method: 'POST', url: api('/trips/:tripId/matrix/join') },
  { method: 'POST', url: api('/trips') },
  { method: 'QUERY', url: api('/trips') },
  { method: 'POST', url: api('/uploads/images') },
  { method: 'GET', when: ginTrip, url: api('/trips/:tripId/requirements') },
  { when: ginTrip, url: api('/trips/:tripId/requirements/me') },
  {
    method: 'GET',
    when: ginTrip,
    url: api('/trips/:tripId'),
  },
  { method: 'GET', when: ginTrip, url: api('/trips/:tripId/plan-parameters') },
  { when: ginTrip, url: api('/trips/:tripId/system-requests') },
  { when: ginTrip, url: api('/trips/:tripId/system-requests/*') },
  { method: 'GET', when: ginTrip, url: api('/trips/:tripId/plans') },
  { method: 'GET', when: ginTrip, url: api('/trips/:tripId/plans/:planId') },
  {
    method: 'GET',
    when: ginTrip,
    url: api('/trips/:tripId/plans/:planId/paths'),
  },
  {
    when: ginTrip,
    method: 'POST',
    url: api('/trips/:tripId/plans/:planId/keep'),
  },
  {
    when: ginTrip,
    method: 'PATCH',
    url: api('/trips/:tripId'),
  },
  // Members and the trip's lifecycle.
  { method: 'POST', url: api('/trips/quick') },
  { when: ginTrip, method: 'POST', url: api('/trips/:tripId/leave') },
  { when: ginTrip, method: 'POST', url: api('/trips/:tripId/leader') },
  { when: ginTrip, method: 'POST', url: api('/trips/:tripId/deputy') },
  { when: ginTrip, method: 'POST', url: api('/trips/:tripId/end') },
  { when: ginTrip, method: 'POST', url: api('/trips/:tripId/archive') },
  {
    when: ginTrip,
    method: 'DELETE',
    url: api('/trips/:tripId/members/:userId'),
  },
  {
    when: ginTrip,
    method: 'POST',
    url: api('/trips/:tripId/members/:userId/role'),
  },
  // Invitations.
  {
    when: ginTrip,
    method: 'QUERY',
    url: api('/trips/:tripId/invite-candidates'),
  },
  { when: ginTrip, url: api('/trips/:tripId/invitations') },
  { when: ginTrip, method: 'POST', url: api('/trips/:tripId/invite-link') },
  { when: ginTrip, method: 'PATCH', url: api('/trips/:tripId/invite-link') },
  { url: api('/invitations/*') },
  { when: ginTrip, method: 'DELETE', url: api('/trips/:tripId/plans/:planId') },
  // Chốt and the chuyến đi under way.
  { when: ginTrip, method: 'POST', url: api('/trips/:tripId/plans/suggest') },
  {
    when: ginTrip,
    method: 'POST',
    url: api('/trips/:tripId/plans/:planId/finalize'),
  },
  { when: ginTrip, method: 'GET', url: api('/trips/:tripId/live') },
  { when: ginTrip, method: 'GET', url: api('/trips/:tripId/itinerary.ics') },
  { when: ginTrip, url: api('/trips/:tripId/adjustments') },
  { when: ginTrip, url: api('/trips/:tripId/adjustments/*') },
];

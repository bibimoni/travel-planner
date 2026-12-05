import { http, passthrough } from 'msw';
import { setupWorker } from 'msw/browser';

import { resetDb } from './db';
import { REAL_API_PATHS } from './realApi';
import { chatHandlers } from './handlers/chat';
import { planHandlers } from './handlers/plans';
import { userHandlers } from './handlers/users';
import { tripHandlers } from './handlers/trips';
import { placeHandlers } from './handlers/places';
import { trackingHandlers } from './handlers/tracking';
import { communityHandlers } from './handlers/community';
import { invitationHandlers } from './handlers/invitations';
import { declarationHandlers } from './handlers/declarations';

// Routes the Gin API already serves go through to it; MSW mocks the rest.
const realApi = REAL_API_PATHS.map(({ url, when, method }) =>
  http.all(url, ({ params, request }) =>
    (!method || request.method === method) && (!when || when(params))
      ? passthrough()
      : undefined
  )
);

export const worker = setupWorker(
  ...realApi,
  ...userHandlers,
  ...tripHandlers,
  ...invitationHandlers,
  ...declarationHandlers,
  ...chatHandlers,
  ...planHandlers,
  ...communityHandlers,
  ...trackingHandlers,
  ...placeHandlers
);

export const startMocking = async () => {
  (window as unknown as { __resetMockDb: () => void }).__resetMockDb = () => {
    resetDb();
    window.location.reload();
  };
  await worker.start({ quiet: true, onUnhandledFrame: 'bypass' });
};

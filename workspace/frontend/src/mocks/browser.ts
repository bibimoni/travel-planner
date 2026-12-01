import { setupWorker } from 'msw/browser';

import { resetDb } from './db';
import { chatHandlers } from './handlers/chat';
import { authHandlers } from './handlers/auth';
import { planHandlers } from './handlers/plans';
import { userHandlers } from './handlers/users';
import { tripHandlers } from './handlers/trips';
import { placeHandlers } from './handlers/places';
import { friendHandlers } from './handlers/friends';
import { trackingHandlers } from './handlers/tracking';
import { communityHandlers } from './handlers/community';
import { invitationHandlers } from './handlers/invitations';
import { declarationHandlers } from './handlers/declarations';
import { notificationHandlers } from './handlers/notifications';

export const worker = setupWorker(
  ...authHandlers,
  ...userHandlers,
  ...tripHandlers,
  ...invitationHandlers,
  ...notificationHandlers,
  ...declarationHandlers,
  ...chatHandlers,
  ...planHandlers,
  ...communityHandlers,
  ...trackingHandlers,
  ...placeHandlers,
  ...friendHandlers
);

export const startMocking = async () => {
  (window as unknown as { __resetMockDb: () => void }).__resetMockDb = () => {
    resetDb();
    window.location.reload();
  };
  await worker.start({ quiet: true, onUnhandledFrame: 'bypass' });
};

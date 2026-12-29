'use client';

import { useEffect } from 'react';

import { resuggestedOf } from './MessageItem';
import { useMessages } from '../services/chat.query';

/**
 * Calls back when the server says it suggested again (UC-07-0001 1.2). It
 * listens on its own, because the chat panel is not on screen while the
 * conversation is closed.
 */
export function ResuggestionWatcher({
  tripId,
  onResuggested,
}: {
  tripId: string;
  onResuggested: () => void;
}) {
  const { data } = useMessages(tripId);
  const latest = data
    ?.filter(m => m.kind === 'event' && resuggestedOf(m.text))
    .at(-1)?.id;
  useEffect(() => {
    if (latest) onResuggested();
  }, [latest, onResuggested]);
  return null;
}

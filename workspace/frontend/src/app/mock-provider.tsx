'use client';

import { useState, useEffect } from 'react';

export const MOCKING_ENABLED = process.env.NEXT_PUBLIC_API_MOCKING === 'on';

/**
 * Starts MSW in the browser before rendering, so the first request already
 * hits the mock handlers. Does nothing when NEXT_PUBLIC_API_MOCKING is off,
 * and the mocks are not bundled in that case.
 */
export function MockProvider({ children }: { children: React.ReactNode }) {
  const [ready, setReady] = useState(!MOCKING_ENABLED);

  useEffect(() => {
    if (!MOCKING_ENABLED) return;
    import('@/mocks/browser')
      .then(({ startMocking }) => startMocking())
      .then(() => setReady(true));
  }, []);

  return ready ? children : null;
}

'use client';

import { useState, useEffect } from 'react';

/** Seconds left, ticking down to 0. `restart(n)` starts again from n. */
export function useCountdown(seconds: number) {
  const [left, setLeft] = useState(seconds);

  useEffect(() => {
    if (left <= 0) return;
    const timer = setTimeout(() => setLeft(l => l - 1), 1000);
    return () => clearTimeout(timer);
  }, [left]);

  return [left, setLeft] as const;
}

/** 45 → "00:45" */
export const formatCountdown = (s: number) =>
  `${String(Math.floor(s / 60)).padStart(2, '0')}:${String(s % 60).padStart(2, '0')}`;

import { useState, useEffect } from 'react';

/** The value once it has stopped changing for `ms`, for search as you type. */
export function useDebouncedValue<T>(value: T, ms = 250) {
  const [settled, setSettled] = useState(value);
  useEffect(() => {
    const timer = setTimeout(() => setSettled(value), ms);
    return () => clearTimeout(timer);
  }, [ms, value]);
  return settled;
}

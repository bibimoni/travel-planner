import { useState, useEffect } from 'react';

export type Fix = { lat: number; lon: number; accuracy: number };

/**
 * The device position while GPS tracking runs (UC-08-0001 step 3): 'lost' when
 * there is no signal, 'denied' when the browser refuses or has no location.
 * The position never leaves the device.
 */
export function usePosition(active: boolean): Fix | null | 'lost' | 'denied' {
  const [fix, setFix] = useState<Fix | null | 'lost' | 'denied'>(null);
  useEffect(() => {
    const device = navigator.geolocation;
    if (!active || !device) return;
    const watch = device.watchPosition(
      ({ coords }) =>
        setFix({
          lat: coords.latitude,
          lon: coords.longitude,
          accuracy: coords.accuracy,
        }),
      e => setFix(e.code === e.PERMISSION_DENIED ? 'denied' : 'lost'),
      { timeout: 30_000, maximumAge: 10_000, enableHighAccuracy: true }
    );
    return () => device.clearWatch(watch);
  }, [active]);
  if (!active) return null;
  return typeof navigator !== 'undefined' && !navigator.geolocation
    ? 'denied'
    : fix;
}

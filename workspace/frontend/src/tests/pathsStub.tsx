import type { LeafletLeg } from '@/shared/components/LeafletMap';

import { screen } from '@testing-library/react';

/** Stands in for Leaflet: writes down the chặng a map was given. */
export const StubMap = (props: {
  legs?: unknown;
  routes?: { legs?: unknown }[];
}) => (
  <pre data-testid='map'>
    {/* Only the legs: stop names here would show up in text queries. */}
    {JSON.stringify(
      props.routes?.map(r => ({ legs: r.legs })) ?? props.legs ?? null
    )}
  </pre>
);

const given = () => JSON.parse(screen.getByTestId('map').textContent!);

export const drawnLegs = (): undefined | LeafletLeg[] => given() ?? undefined;

export const drawnRoutes = (): { legs?: LeafletLeg[] }[] => given();

/** A chặng as Gin sends it, starting at latitude `lat`. */
export const wireLeg = (lat: number, straight = false) => ({
  straight,
  to_place_id: 'b',
  mode: 'motorbike',
  from_place_id: 'a',
  path: [
    [lat, 105.8],
    [Number((lat + 0.001).toFixed(3)), 105.9],
  ],
});

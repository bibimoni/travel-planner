import type { ReactNode } from 'react';

import { it, vi, expect, afterEach } from 'vitest';
import { render, screen, cleanup } from '@testing-library/react';

import CompareMap from './CompareMap';
import LeafletMap from './LeafletMap';

// jsdom cannot draw Leaflet, so each line writes down what it was given.
vi.mock('react-leaflet', () => {
  const none = () => null;
  return {
    Popup: none,
    Marker: none,
    TileLayer: none,
    CircleMarker: none,
    MapContainer: ({ children }: { children: ReactNode }) => children,
    useMap: () => ({
      flyTo: none,
      fitBounds: none,
      getZoom: () => 15,
      invalidateSize: none,
      getContainer: () => document.createElement('div'),
    }),
    Polyline: (p: {
      positions: unknown;
      pathOptions: { color?: string; dashArray?: string };
    }) =>
      p.pathOptions.color === '#fff' ? null : (
        <pre data-testid='line'>
          {JSON.stringify([p.positions, !!p.pathOptions.dashArray])}
        </pre>
      ),
  };
});

afterEach(cleanup);

const lines = () =>
  screen.getAllByTestId('line').map(l => JSON.parse(l.textContent!));

const stops = [
  { lat: 1, lon: 2, id: 'a', title: 'A' },
  { lat: 3, lon: 4, id: 'b', title: 'B' },
];
const road: [number, number][] = [
  [1, 2],
  [1.5, 2.5],
  [3, 4],
];
const gap: [number, number][] = [
  [3, 4],
  [5, 6],
];
const legs = [
  { path: road, straight: false },
  { path: gap, straight: true },
];
const joined = [
  [1, 2],
  [3, 4],
];

const map = { stops, current: 0, onSelect: vi.fn() };

it('draws one line per chặng, dashed only where no road is known', () => {
  render(<LeafletMap {...map} legs={legs} />);
  expect(lines()).toEqual([
    [road, false],
    [gap, true],
  ]);
});

it('joins the stops with a dashed line without chặng', () => {
  render(<LeafletMap {...map} />);
  expect(lines()).toEqual([[joined, true]]);
});

it('compares along the chặng and keeps B, and only B, dashed', () => {
  const route = { stops, color: 'red' };
  render(
    <CompareMap
      routes={[
        { ...route, legs, tag: 'A' },
        { ...route, tag: 'B', dashed: true },
      ]}
    />
  );
  expect(lines()).toEqual([
    [road, false],
    [gap, false],
    [joined, true],
  ]);
});

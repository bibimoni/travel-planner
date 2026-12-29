'use client';

import { useEffect } from 'react';
import {
  useMap,
  Marker,
  Polyline,
  TileLayer,
  MapContainer,
} from 'react-leaflet';

import { divIcon, latLngBounds } from 'leaflet';

import { TILE_URL, type LeafletLeg, type LeafletPoint } from './LeafletMap';

import 'leaflet/dist/leaflet.css';

export type CompareRoute = {
  /** Short text on every marker, so that colour is not the only difference. */
  tag: string;
  color: string;
  dashed?: boolean;
  /** The chặng along the streets; without them the stops are joined. */
  legs?: LeafletLeg[];
  stops: LeafletPoint[];
};

function Fit({ route }: { route: string }) {
  const map = useMap();
  useEffect(() => {
    if (route)
      map.fitBounds(
        latLngBounds(
          route
            .split(';')
            .map(p => p.split(',').map(Number) as [number, number])
        ),
        { maxZoom: 17, padding: [40, 40] }
      );
  }, [map, route]);
  return null;
}

/** The same day of two plans on one map (UC-07-0005 step 4). */
export default function CompareMap({ routes }: { routes: CompareRoute[] }) {
  return (
    <MapContainer
      zoom={15}
      center={[21.0285, 105.8522]}
      className='isolate size-full'
    >
      <TileLayer
        maxZoom={19}
        url={TILE_URL}
        attribution='&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors'
      />
      {routes.flatMap(r =>
        // The dash tells A from B, so a straight chặng does not change it here.
        (
          r.legs?.map(leg => leg.path) ?? [
            r.stops.map(s => [s.lat, s.lon] as [number, number]),
          ]
        ).map((positions, i) => (
          <Polyline
            key={`${r.tag}-${i}`}
            positions={positions}
            pathOptions={{
              weight: 3,
              color: r.color,
              dashArray: r.dashed ? '8 6' : undefined,
            }}
          />
        ))
      )}
      {routes.flatMap((r, side) =>
        r.stops.map((s, i) => (
          <Marker
            title={s.title}
            key={`${r.tag}-${s.id}`}
            position={[s.lat, s.lon]}
            icon={divIcon({
              className: '',
              iconSize: [32, 24],
              // Side by side when both plans visit the same place.
              iconAnchor: [side ? 0 : 32, 12],
              html: `<span class="grid h-6 w-8 place-items-center rounded-full border-2 border-white text-xs font-bold text-white shadow-md" style="background:${r.color}">${r.tag}${i + 1}</span>`,
            })}
          />
        ))
      )}
      <Fit
        route={routes
          .flatMap(r => r.stops.map(s => `${s.lat},${s.lon}`))
          .join(';')}
      />
    </MapContainer>
  );
}

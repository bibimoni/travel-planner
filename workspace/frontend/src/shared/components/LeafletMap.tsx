'use client';

import { useRef, useEffect } from 'react';
import {
  Popup,
  useMap,
  Marker,
  Polyline,
  TileLayer,
  MapContainer,
  CircleMarker,
} from 'react-leaflet';

import { divIcon, latLngBounds } from 'leaflet';
import { ChevronLeftIcon, ChevronRightIcon } from 'lucide-react';

import { Button } from '@/shared/components/ui/button';

import 'leaflet/dist/leaflet.css';

export type LeafletPoint = {
  id: string;
  lat: number;
  lon: number;
  title: string;
  detail?: string;
};

/** One chặng as Gin draws it: `[lat, lon]` points, `straight` when no road is known. */
export type LeafletLeg = {
  straight: boolean;
  path: [number, number][];
};

type LeafletMapProps = {
  /** Index of the highlighted stop. */
  current: number;
  /** Lodging: the route starts and ends here. */
  base?: LeafletPoint;
  /** The chặng along the streets; missing while they load or when they fail. */
  legs?: LeafletLeg[];
  /** Plan stops in visit order, joined by a straight line unless there are `legs`. */
  stops: LeafletPoint[];
  /** Browsing: the highlighted dot, and what clicking a dot does. */
  picked?: null | string;
  /** Places outside the plan, drawn as small grey dots. */
  others?: LeafletPoint[];
  onPick?: (id: string) => void;
  onSelect: (index: number) => void;
};

// The German OSM community's tiles: tile.openstreetmap.org does not resolve on some networks.
export const TILE_URL =
  process.env.NEXT_PUBLIC_MAP_TILE_URL ||
  'https://tile.openstreetmap.de/{z}/{x}/{y}.png';

const pin = (order: number, active: boolean) =>
  divIcon({
    className: '',
    iconSize: [28, 28],
    iconAnchor: [14, 14],
    popupAnchor: [0, -14],
    html: `<span class="grid size-7 place-items-center rounded-full border-2 border-white text-xs font-bold text-white shadow-md ${active ? 'bg-kinetic' : 'bg-primary'}">${order}</span>`,
  });

const line = (dashed: boolean) => ({
  weight: 3,
  color: '#0B72B9',
  dashArray: dashed ? '8 6' : undefined,
});

const home = divIcon({
  className: '',
  iconSize: [30, 30],
  iconAnchor: [15, 15],
  popupAnchor: [0, -15],
  html: '<span class="grid size-[30px] place-items-center rounded-full border-2 border-white bg-ink text-sm text-white shadow-md">⌂</span>',
});

/** Fits a new route; afterwards glides to whichever stop gets picked. */
function Viewport({
  stops,
  current,
}: Pick<LeafletMapProps, 'stops' | 'current'>) {
  const map = useMap();
  const route = stops.map(s => `${s.lat},${s.lon}`).join(';');
  const shown = useRef({ route: '', current: 0 });

  useEffect(() => {
    if (!route) return;
    const points = route
      .split(';')
      .map(p => p.split(',').map(Number) as [number, number]);
    if (shown.current.route !== route) {
      map.fitBounds(latLngBounds(points), { maxZoom: 17, padding: [56, 56] });
    } else if (shown.current.current !== current && points[current]) {
      map.flyTo(points[current], Math.max(map.getZoom(), 17), {
        duration: 0.8,
      });
    }
    shown.current = { route, current };
  }, [map, route, current]);

  return null;
}

function FlyTo({ point }: { point?: LeafletPoint }) {
  const map = useMap();
  const lat = point?.lat;
  const lon = point?.lon;
  useEffect(() => {
    if (lat !== undefined && lon !== undefined)
      map.flyTo([lat, lon], Math.max(map.getZoom(), 17), { duration: 0.8 });
  }, [map, lat, lon]);
  return null;
}

export default function LeafletMap({
  base,
  legs,
  stops,
  picked,
  onPick,
  current,
  onSelect,
  others = [],
}: LeafletMapProps) {
  const at = stops[current];

  return (
    <div className='relative isolate size-full'>
      <MapContainer
        zoom={15}
        scrollWheelZoom
        center={[21.0285, 105.8522]}
        className='isolate size-full'
      >
        <TileLayer
          maxZoom={19}
          url={TILE_URL}
          attribution='&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors'
        />
        {others.map(p => (
          <CircleMarker
            key={p.id}
            center={[p.lat, p.lon]}
            radius={p.id === picked ? 10 : 6}
            eventHandlers={{ click: () => onPick?.(p.id) }}
            pathOptions={{
              fillOpacity: 0.7,
              weight: p.id === picked ? 3 : 1,
              color: p.id === picked ? '#EA580C' : '#475569',
            }}
          >
            {!onPick && (
              <Popup>
                <strong>{p.title}</strong>
                {p.detail && <span className='block'>{p.detail}</span>}
              </Popup>
            )}
          </CircleMarker>
        ))}
        <FlyTo point={others.find(p => p.id === picked)} />
        {legs ? (
          legs.map((leg, i) => (
            <Polyline
              key={i}
              positions={leg.path}
              pathOptions={line(leg.straight)}
            />
          ))
        ) : (
          <Polyline
            pathOptions={line(true)}
            positions={(base ? [base, ...stops, base] : stops).map(s => [
              s.lat,
              s.lon,
            ])}
          />
        )}
        {base && (
          <Marker
            icon={home}
            title={base.title}
            position={[base.lat, base.lon]}
          >
            <Popup>
              <strong>{base.title}</strong>
              <span className='block'>Điểm xuất phát và về</span>
            </Popup>
          </Marker>
        )}
        {stops.map((s, i) => (
          <Marker
            title={s.title}
            key={`${s.id}-${i}`}
            position={[s.lat, s.lon]}
            icon={pin(i + 1, i === current)}
            zIndexOffset={i === current ? 1000 : 0}
            eventHandlers={{ click: () => onSelect(i) }}
          />
        ))}
        <Viewport stops={stops} current={current} />
      </MapContainer>
      {at && (
        <div className='absolute inset-x-3 bottom-7 z-[1000] flex items-center gap-2 rounded-lg bg-card p-2.5 shadow-panel'>
          <span className='grid size-7 shrink-0 place-items-center rounded-full bg-kinetic text-xs font-bold text-white'>
            {current + 1}
          </span>
          <div aria-live='polite' className='min-w-0 flex-1'>
            <p className='truncate text-sm font-bold'>{at.title}</p>
            {at.detail && (
              <p className='tnum truncate text-xs text-muted-foreground'>
                {at.detail}
              </p>
            )}
          </div>
          <Button
            size='icon-sm'
            variant='outline'
            aria-label='Điểm trước'
            disabled={current === 0}
            onClick={() => onSelect(current - 1)}
          >
            <ChevronLeftIcon />
          </Button>
          <Button
            size='icon-sm'
            variant='outline'
            aria-label='Điểm sau'
            onClick={() => onSelect(current + 1)}
            disabled={current >= stops.length - 1}
          >
            <ChevronRightIcon />
          </Button>
        </div>
      )}
    </div>
  );
}

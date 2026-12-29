'use client';

import { memo, useRef, useState, useEffect } from 'react';
import {
  Popup,
  useMap,
  Marker,
  Polyline,
  TileLayer,
  MapContainer,
  CircleMarker,
} from 'react-leaflet';

import { divIcon, latLngBounds, type Map as LMap } from 'leaflet';
import { RouteIcon, ChevronLeftIcon, ChevronRightIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { Button } from '@/shared/components/ui/button';

import 'leaflet/dist/leaflet.css';

export type LeafletPoint = {
  id: string;
  lat: number;
  lon: number;
  title: string;
  /** Dot colour of a place outside the plan. */
  color?: string;
  detail?: string;
  /** A stop already behind the traveller: its pin goes grey. */
  passed?: boolean;
};

/** One chặng as Gin draws it: `[lat, lon]` points, `straight` when no road is known. */
export type LeafletLeg = {
  straight: boolean;
  path: [number, number][];
};

type LeafletMapProps = {
  /** Off where the page itself already shows the current stop. */
  card?: boolean;
  /** Index of the highlighted stop. */
  current: number;
  /** The page floats a bar over the top edge: keep clear of it. */
  underBar?: boolean;
  /** Lodging: the route starts and ends here. */
  base?: LeafletPoint;
  /** Browsing: a card covers the lower half, so the picked dot sits higher. */
  cardBelow?: boolean;
  /** Off where the map sits in a page that scrolls. */
  wheelZoom?: boolean;
  /** The chặng along the streets; missing while they load or when they fail. */
  legs?: LeafletLeg[];
  /** Plan stops in visit order, joined by a straight line unless there are `legs`. */
  stops: LeafletPoint[];
  /** Browsing: the highlighted dot, and what clicking a dot does. */
  picked?: null | string;
  /** Places outside the plan, drawn as small dots. */
  others?: LeafletPoint[];
  onPick?: (id: string) => void;
  onSelect: (index: number) => void;
};

// The German OSM community's tiles: tile.openstreetmap.org does not resolve on some networks.
export const TILE_URL =
  process.env.NEXT_PUBLIC_MAP_TILE_URL ||
  'https://tile.openstreetmap.de/{z}/{x}/{y}.png';

const makePin = (order: number, tone: string) =>
  divIcon({
    className: '',
    iconSize: [28, 28],
    iconAnchor: [14, 14],
    popupAnchor: [0, -14],
    html: `<span class="grid size-7 place-items-center rounded-full border-2 border-white text-xs font-bold text-white shadow-md ${tone}">${order}</span>`,
  });

// Leaflet rebuilds a marker whenever it gets a new icon object, so reuse them.
const pins = new Map<string, ReturnType<typeof makePin>>();
const pin = (order: number, active: boolean, passed = false) => {
  const tone = active
    ? 'bg-kinetic-hover'
    : passed
      ? 'bg-[#6B7280]'
      : 'bg-primary';
  const key = `${order}:${tone}`;
  const icon = pins.get(key) ?? makePin(order, tone);
  pins.set(key, icon);
  return icon;
};

const CASING = { weight: 7, opacity: 0.9, color: '#fff' };

const lineStyle = (dashed: boolean) => ({
  weight: 3,
  color: '#0B72B9',
  dashArray: dashed ? '8 6' : undefined,
});

const home = divIcon({
  className: '',
  iconSize: [30, 30],
  iconAnchor: [15, 15],
  popupAnchor: [0, -15],
  html: '<span class="grid size-[30px] place-items-center rounded-full border-2 border-white bg-ink text-white shadow-md"><svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M3 10.5 12 3l9 7.5V20a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1z"/><path d="M9 21v-7h6v7"/></svg></span>',
});

// Room for the zoom buttons and for the card with the current stop.
const routePadding = (card: boolean, underBar: boolean) => ({
  maxZoom: 17,
  paddingTopLeft: [48, underBar ? 112 : 40] as [number, number],
  paddingBottomRight: [48, card ? 104 : 40] as [number, number],
});

/** Glides to a point; jumps when the reader asked for less motion. */
const goTo = (
  map: LMap,
  point: [number, number],
  zoom: number,
  /** Share of the map's height to keep the point above the middle. */
  lift = 0
) => {
  const target = Math.max(map.getZoom(), zoom);
  const at = map.unproject(
    map.project(point, target).add([0, map.getSize().y * lift]),
    target
  );
  if (window.matchMedia('(prefers-reduced-motion: reduce)').matches)
    map.setView(at, target, { animate: false });
  else map.flyTo(at, target, { duration: 0.6 });
};

const parse = (route: string) =>
  route.split(';').map(p => p.split(',').map(Number) as [number, number]);

/** Leaflet only follows the window; the panels around the map resize too. */
function FollowSize() {
  const map = useMap();
  useEffect(() => {
    const watch = new ResizeObserver(() => map.invalidateSize({ pan: false }));
    watch.observe(map.getContainer());
    return () => watch.disconnect();
  }, [map]);
  return null;
}

/** Fits a new route, lodging included; afterwards glides to the picked stop. */
function Viewport({
  base,
  card,
  fits,
  stops,
  current,
  underBar,
}: Pick<LeafletMapProps, 'base' | 'stops' | 'current'> & {
  /** Goes up each time the reader asks for the whole route again. */
  fits: number;
  card: boolean;
  underBar: boolean;
}) {
  const map = useMap();
  const route = stops.map(s => `${s.lat},${s.lon}`).join(';');
  const lodging = base ? `;${base.lat},${base.lon}` : '';
  const shown = useRef({ fits: 0, area: '', current: 0 });
  const room = useRef(routePadding(card, underBar));

  useEffect(() => {
    if (!route) return;
    const area = route + lodging;
    const at = parse(route)[current];
    if (shown.current.area !== area || shown.current.fits !== fits)
      map.fitBounds(latLngBounds(parse(area)), room.current);
    else if (shown.current.current !== current && at) goTo(map, at, 15);
    shown.current = { fits, area, current };
  }, [map, fits, route, lodging, current]);

  return null;
}

/** Browsing: frames whatever the filters leave, and goes to the picked one. */
function Browse({
  picked,
  places,
  cardBelow,
}: {
  cardBelow: boolean;
  places: LeafletPoint[];
  picked?: null | string;
}) {
  const map = useMap();
  const point = places.find(p => p.id === picked);
  const lat = point?.lat;
  const lon = point?.lon;

  const area = places.map(p => `${p.lat},${p.lon}`).join(';');
  const framed = useRef('');

  useEffect(() => {
    if (!area || framed.current === area) return;
    framed.current = area;
    // The picked place keeps the view until its card is closed.
    if (picked) return;
    map.fitBounds(latLngBounds(parse(area)), {
      maxZoom: 16,
      padding: [32, 32],
    });
  }, [map, area, picked]);
  useEffect(() => {
    if (lat !== undefined && lon !== undefined)
      goTo(map, [lat, lon], 16, cardBelow ? 0.22 : 0);
  }, [map, lat, lon, cardBelow]);
  return null;
}

const NONE: LeafletPoint[] = [];

function LeafletMap({
  base,
  legs,
  stops,
  picked,
  onPick,
  current,
  onSelect,
  card = true,
  others = NONE,
  underBar = false,
  wheelZoom = true,
  cardBelow = false,
}: LeafletMapProps) {
  const at = stops[current];
  const [fits, setFits] = useState(0);
  const fallback = (base ? [base, ...stops, base] : stops).map(
    s => [s.lat, s.lon] as [number, number]
  );
  const segments: LeafletLeg[] =
    legs ?? (fallback.length ? [{ straight: true, path: fallback }] : []);

  return (
    <div className='relative isolate size-full'>
      <MapContainer
        zoom={15}
        scrollWheelZoom={wheelZoom}
        center={[21.0285, 105.8522]}
        className={cn(
          'isolate size-full',
          underBar && '[&_.leaflet-top]:top-16!'
        )}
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
            radius={p.id === picked ? 12 : 8}
            eventHandlers={{ click: () => onPick?.(p.id) }}
            pathOptions={{
              color: '#fff',
              fillOpacity: 1,
              weight: p.id === picked ? 3 : 2,
              fillColor: p.id === picked ? '#C2410C' : (p.color ?? '#475569'),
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
        <FollowSize />
        {onPick && (
          <Browse picked={picked} places={others} cardBelow={cardBelow} />
        )}
        {/* White casing keeps the route readable over busy streets. */}
        {segments.map((seg, i) => (
          <Polyline
            key={`casing-${i}`}
            pathOptions={CASING}
            positions={seg.path}
          />
        ))}
        {segments.map((seg, i) => (
          <Polyline
            key={`leg-${i}`}
            positions={seg.path}
            pathOptions={lineStyle(seg.straight)}
          />
        ))}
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
            zIndexOffset={i === current ? 1000 : 0}
            icon={pin(i + 1, i === current, s.passed)}
            eventHandlers={{ click: () => onSelect(i) }}
          />
        ))}
        <Viewport
          base={base}
          card={card}
          fits={fits}
          stops={stops}
          current={current}
          underBar={underBar}
        />
      </MapContainer>
      {stops.length > 1 && (
        <Button
          variant='outline'
          onClick={() => setFits(n => n + 1)}
          className={cn(
            'absolute right-3 z-[1000] h-11 bg-card shadow-card',
            underBar ? 'top-18' : 'top-3'
          )}
        >
          <RouteIcon /> Xem cả tuyến
        </Button>
      )}
      {card && at && (
        <div className='absolute inset-x-3 bottom-7 z-[1000] flex items-center gap-2 rounded-lg bg-card p-2.5 shadow-panel'>
          <span className='grid size-7 shrink-0 place-items-center rounded-full bg-kinetic-hover text-xs font-bold text-white'>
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
            size='icon-lg'
            variant='outline'
            aria-label='Điểm trước'
            disabled={current === 0}
            onClick={() => onSelect(current - 1)}
          >
            <ChevronLeftIcon />
          </Button>
          <Button
            size='icon-lg'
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

export default memo(LeafletMap);

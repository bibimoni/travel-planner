import { cn } from '@/shared/lib/utils';

export type RouteStop = {
  x: number;
  y: number;
  label?: string;
  /** A stop already behind the traveller: its pin goes grey. */
  passed?: boolean;
};

export type MapRoute = {
  color: string;
  /** Text label too, so routes differ by more than colour (NFR-17). */
  label: string;
  dashed?: boolean;
  stops: RouteStop[];
};

export type MapPin = {
  x: number;
  y: number;
  id: string;
  label: string;
  color?: string;
};

type RouteMapProps = {
  /** Animate the route line drawing in. */
  drawn?: boolean;
  /** Plain place pins (Khám phá). */
  pins?: MapPin[];
  /** Index of the highlighted stop (orange pin). */
  current?: number;
  className?: string;
  /** One route in the default blue. */
  stops?: RouteStop[];
  /** Several routes, each with its colour and label (compare screen). */
  routes?: MapRoute[];
  activePin?: null | string;
  onPin?: (id: string) => void;
};

/**
 * Stylised map of the Hồ Hoàn Kiếm area (frame ws-map), drawn in SVG so the
 * landing page needs no map library. Coordinates are in a 320×240 box.
 */
export function RouteMap({
  pins,
  onPin,
  routes,
  activePin,
  className,
  stops = [],
  current = 0,
  drawn = true,
}: RouteMapProps) {
  const all: MapRoute[] =
    routes ??
    (stops.length ? [{ stops, label: 'Tuyến', color: '#0B72B9' }] : []);
  const path = (st: RouteStop[]) =>
    st.map((s, i) => `${i ? 'L' : 'M'}${s.x} ${s.y}`).join(' ');

  return (
    <svg
      role='img'
      viewBox='0 0 320 240'
      className={cn('h-full w-full', className)}
      aria-label='Bản đồ tuyến đi quanh Hồ Hoàn Kiếm'
    >
      <rect width='320' height='240' fill='#EEF2F6' />
      {/* Street blocks */}
      <g fill='#E2E8F0'>
        {[
          [8, 10, 56, 26],
          [72, 10, 64, 26],
          [148, 10, 72, 26],
          [232, 10, 80, 26],
          [8, 46, 40, 40],
          [248, 46, 64, 44],
          [8, 150, 70, 70],
          [250, 110, 62, 60],
          [232, 186, 80, 46],
        ].map(([x, y, w, h], i) => (
          <rect x={x} y={y} rx='3' key={i} width={w} height={h} />
        ))}
      </g>
      <g fill='none' strokeWidth='5' stroke='#FFFFFF'>
        <path d='M0 40 H320' />
        <path d='M60 0 V240' />
        <path d='M240 0 V240' />
        <path d='M0 140 L320 210' />
      </g>
      {/* Railway */}
      <path
        fill='none'
        strokeWidth='2'
        stroke='#94A3B8'
        strokeDasharray='6 4'
        d='M0 120 C80 130 200 170 320 205'
      />
      <text x='6' y='114' fontSize='7' fill='#64748B'>
        Đường tàu
      </text>
      <text
        y='30'
        x='112'
        fontSize='9'
        fill='#64748B'
        fontWeight='700'
        letterSpacing='3'
      >
        PHỐ CỔ
      </text>
      {/* Lake + walking street ring */}
      <ellipse
        rx='46'
        ry='74'
        cx='160'
        cy='130'
        fill='#D9F99D'
        opacity='0.55'
      />
      <ellipse rx='38' ry='66' cx='160' cy='130' fill='#BAE6FD' />
      <ellipse
        rx='54'
        ry='84'
        cx='160'
        cy='130'
        fill='none'
        stroke='#EA580C'
        strokeWidth='1.5'
        strokeDasharray='2 3'
      />
      <text x='136' y='128' fontSize='8' fill='#075689' fontStyle='italic'>
        Hồ Hoàn Kiếm
      </text>
      <circle r='3' cx='162' cy='146' fill='#A3E635' />

      {/* Routes */}
      {all.map((r, ri) => (
        <g key={ri}>
          <path
            fill='none'
            pathLength={1}
            strokeWidth='3'
            stroke={r.color}
            d={path(r.stops)}
            strokeLinecap='round'
            strokeLinejoin='round'
            strokeDashoffset={drawn ? 0 : 1}
            strokeDasharray={r.dashed ? '0.02 0.015' : 1}
            style={{
              transition: 'stroke-dashoffset 1.4s cubic-bezier(0.2,0.7,0.2,1)',
            }}
          />
          {r.stops.map((s, i) => (
            <g
              key={i}
              opacity={drawn ? 1 : 0}
              style={{
                transition: 'opacity .4s',
                transitionDelay: `${drawn ? 200 + i * 120 : 0}ms`,
              }}
            >
              <circle
                cx={s.x}
                cy={s.y}
                stroke='#fff'
                strokeWidth='2'
                r={routes ? 7 : 9}
                fill={
                  !routes && i === current
                    ? '#EE5A24'
                    : s.passed
                      ? '#6B7280'
                      : r.color
                }
              />
              <text
                x={s.x}
                y={s.y + 3}
                fill='#fff'
                fontWeight='700'
                textAnchor='middle'
                fontSize={routes ? 8 : 9}
              >
                {i + 1}
              </text>
            </g>
          ))}
        </g>
      ))}

      {/* Place pins (Khám phá) */}
      {pins?.map(pin => {
        const active = pin.id === activePin;
        return (
          <g
            key={pin.id}
            aria-label={pin.label}
            onClick={() => onPin?.(pin.id)}
            tabIndex={onPin ? 0 : undefined}
            role={onPin ? 'button' : undefined}
            className={onPin ? 'cursor-pointer outline-none' : undefined}
            onKeyDown={e =>
              (e.key === 'Enter' || e.key === ' ') && onPin?.(pin.id)
            }
          >
            <circle
              cx={pin.x}
              cy={pin.y}
              stroke='#fff'
              strokeWidth='2'
              r={active ? 10 : 7}
              fill={active ? '#EE5A24' : (pin.color ?? '#0B72B9')}
            />
            <circle r='2.5' cx={pin.x} cy={pin.y} fill='#fff' />
          </g>
        );
      })}
    </svg>
  );
}

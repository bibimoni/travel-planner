import { cn } from '@/shared/lib/utils';

export type RouteStop = { x: number; y: number; label?: string };

type RouteMapProps = {
  /** Animate the route line drawing in. */
  drawn?: boolean;
  /** Index of the highlighted stop (orange pin). */
  current?: number;
  stops: RouteStop[];
  className?: string;
};

/**
 * Stylised map of the Hồ Hoàn Kiếm area (frame ws-map), drawn in SVG so the
 * landing page needs no map library. Coordinates are in a 320×240 box.
 */
export function RouteMap({
  stops,
  className,
  current = 0,
  drawn = true,
}: RouteMapProps) {
  const path = stops.map((s, i) => `${i ? 'L' : 'M'}${s.x} ${s.y}`).join(' ');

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

      {/* Route */}
      <path
        d={path}
        fill='none'
        pathLength={1}
        strokeWidth='3'
        stroke='#0B72B9'
        strokeDasharray={1}
        strokeLinecap='round'
        strokeLinejoin='round'
        strokeDashoffset={drawn ? 0 : 1}
        style={{
          transition: 'stroke-dashoffset 1.4s cubic-bezier(0.2,0.7,0.2,1)',
        }}
      />
      {stops.map((s, i) => (
        <g
          key={i}
          opacity={drawn ? 1 : 0}
          style={{
            transition: 'opacity .4s',
            transitionDelay: `${drawn ? 200 + i * 120 : 0}ms`,
          }}
        >
          <circle
            r='9'
            cx={s.x}
            cy={s.y}
            stroke='#fff'
            strokeWidth='2'
            fill={i === current ? '#EE5A24' : '#0B72B9'}
          />
          <text
            x={s.x}
            fill='#fff'
            fontSize='9'
            y={s.y + 3.2}
            fontWeight='700'
            textAnchor='middle'
          >
            {i + 1}
          </text>
        </g>
      ))}
    </svg>
  );
}

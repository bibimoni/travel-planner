import type { SummaryAxis } from '@/modules/preferences/summary';

const SIZE = 220;
const C = SIZE / 2;
const R = 70;

const point = (i: number, n: number, value: number) => {
  const angle = (Math.PI * 2 * i) / n - Math.PI / 2;
  const r = (R * value) / 100;
  return [C + r * Math.cos(angle), C + r * Math.sin(angle)] as const;
};

/** Radar chart drawn in SVG; also readable as text for screen readers. */
export function RadarChart({ axes }: { axes: SummaryAxis[] }) {
  const n = axes.length;
  const poly = (values: number[]) =>
    values.map((v, i) => point(i, n, v).join(',')).join(' ');

  return (
    <figure>
      <svg
        role='img'
        viewBox={`0 0 ${SIZE} ${SIZE}`}
        className='mx-auto w-full max-w-[240px]'
        aria-label={`Tóm tắt sở thích: ${axes.map(a => `${a.label} ${a.value} trên 100`).join(', ')}`}
      >
        {[25, 50, 75, 100].map(ring => (
          <polygon
            key={ring}
            fill='none'
            stroke='#E2E8F0'
            points={poly(axes.map(() => ring))}
          />
        ))}
        {axes.map((a, i) => {
          const [x, y] = point(i, n, 100);
          const [lx, ly] = point(i, n, 128);
          return (
            <g key={a.key}>
              <line x1={C} y1={C} x2={x} y2={y} stroke='#E2E8F0' />
              <text
                x={lx}
                y={ly}
                fontSize='9.5'
                fill='#475569'
                fontWeight='600'
                textAnchor='middle'
                dominantBaseline='middle'
              >
                {a.label}
              </text>
            </g>
          );
        })}
        <polygon
          fill='#1FABEC'
          strokeWidth='2'
          stroke='#0B72B9'
          fillOpacity='0.25'
          strokeLinejoin='round'
          points={poly(axes.map(a => a.value))}
        />
        {axes.map((a, i) => {
          const [x, y] = point(i, n, a.value);
          return (
            <circle
              r='3'
              cx={x}
              cy={y}
              key={a.key}
              stroke='#fff'
              fill='#0B72B9'
              strokeWidth='1.5'
            />
          );
        })}
      </svg>
    </figure>
  );
}

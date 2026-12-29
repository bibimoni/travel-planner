'use client';

import { useRef, useState, useEffect } from 'react';

import {
  LockIcon,
  CopyIcon,
  DownloadIcon,
  CloudRainIcon,
  CheckCircle2Icon,
} from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { QrCode } from '@/shared/components/QrCode';
import { Reveal } from '@/shared/components/Reveal';
import { Badge } from '@/shared/components/ui/badge';
import { Button } from '@/shared/components/ui/button';
import { RouteMap } from '@/shared/components/RouteMap';

const STEP_MS = 7000;

const STEPS = [
  {
    title: 'Tạo chuyến đi và mời bạn bè',
    desc: 'Gửi liên kết hoặc mã QR, bạn bè tham gia ngay không cần cài ứng dụng.',
  },
  {
    title: 'Mỗi người khai báo yêu cầu riêng',
    desc: 'Ngân sách, sức đi bộ và món không ăn được đều được giữ kín; bạn tự chọn phần muốn chia sẻ với nhóm.',
  },
  {
    title: 'So sánh phương án trên bản đồ',
    desc: 'Xem lịch trình, quãng đường và mức hợp ý cả nhóm của từng phương án trước khi Trưởng nhóm chốt.',
  },
  {
    title: 'Điều chỉnh ngay trong chuyến đi',
    desc: 'Trời mưa hay đến trễ, HarmoTrek gợi ý phương án thay thế cho phần còn lại của ngày.',
  },
];

const AVATAR_TINT: Record<string, string> = {
  MA: 'bg-[#FDE68A] text-warning-text',
  LH: 'bg-kinetic-tint text-kinetic-text',
  KN: 'bg-primary-tint text-primary-hover',
  QT: 'bg-secondary text-muted-foreground',
};

function Avatar({ who, className }: { who: string; className?: string }) {
  return (
    <span
      className={cn(
        'grid size-7 shrink-0 place-items-center rounded-full text-[10px] font-bold ring-2 ring-card',
        AVATAR_TINT[who],
        className
      )}
    >
      {who}
    </span>
  );
}

/* ---------- Step panels (content from frames ws, grp-link, ws-map, on-alts) ---------- */

function InvitePanel() {
  return (
    <div className='grid gap-4 p-5 sm:grid-cols-[1fr_auto]'>
      <div className='space-y-3'>
        <p className='text-sm font-semibold'>Mời bạn vào chuyến đi</p>
        <div className='flex items-center gap-2 rounded-md border bg-background p-2 pl-3 text-sm'>
          <span className='flex-1 truncate font-medium'>
            harmotrek.app/m/HK7Q2
          </span>
          <Button size='xs' variant='outline'>
            <CopyIcon /> Sao chép
          </Button>
        </div>
        <p className='text-xs text-muted-foreground'>
          Hết hạn sau 7 ngày. Ai có liên kết đều có thể đăng nhập và tham gia.
        </p>
        <ul className='space-y-2 pt-1 text-sm'>
          {[
            ['MA', 'Minh Anh', 'đã tạo chuyến đi', 'Trưởng nhóm'],
            ['LH', 'Linh Hà', 'đã tham gia', ''],
            ['QT', 'Quân Trần', 'vừa tham gia qua liên kết', ''],
            ['KN', 'Bạn', 'đã tham gia', ''],
          ].map(([who, name, what, role]) => (
            <li key={who} className='flex items-center gap-2'>
              <Avatar who={who!} />
              <span>
                <strong>{name}</strong>{' '}
                <span className='text-muted-foreground'>{what}</span>
              </span>
              {role && (
                <Badge size='sm' variant='warning' className='ml-auto'>
                  {role}
                </Badge>
              )}
            </li>
          ))}
        </ul>
      </div>
      <div className='hidden flex-col items-center gap-2 sm:flex'>
        <QrCode
          value='https://harmotrek.app/m/HK7Q2'
          label='Mã QR liên kết mời harmotrek.app/m/HK7Q2'
          className='size-32 rounded-md border bg-white p-1.5'
        />
        <span className='inline-flex items-center gap-1.5 rounded-md border bg-card px-2.5 py-1 text-xs font-semibold'>
          <DownloadIcon className='size-3.5' /> Lưu ảnh QR
        </span>
      </div>
    </div>
  );
}

const DECLARATION = [
  ['Thời gian rảnh', 'Thứ 7, 01/11 · CN, 02/11', true],
  ['Ngân sách tối đa', '800.000đ / ngày', false],
  ['Mức đi bộ mỗi ngày', 'Khoảng 3 km', true],
  ['Giới hạn khác', 'Về trước 22h, tránh chỗ quá đông', false],
] as const;

function DeclarePanel() {
  return (
    <div className='space-y-3 p-5 text-sm'>
      <div className='flex items-center justify-between gap-2'>
        <p className='font-bold'>Khai báo của bạn</p>
        <span className='rounded-full bg-primary-tint px-2.5 py-0.5 text-xs font-semibold text-primary'>
          3/4 đã xác nhận
        </span>
      </div>
      <div className='rounded-lg border bg-card p-3'>
        <p className='mb-2 text-xs font-semibold text-muted-foreground'>
          Thời gian rảnh
        </p>
        <div className='flex flex-wrap gap-2'>
          {['Thứ 7, 01/11', 'CN, 02/11'].map(day => (
            <span
              key={day}
              className='rounded-full border border-primary bg-primary-tint-soft px-3 py-1 text-xs font-semibold text-primary'
            >
              {day}
            </span>
          ))}
        </div>
      </div>
      <div className='rounded-lg border bg-card p-3'>
        <p className='mb-2 flex items-center gap-1.5 text-xs text-muted-foreground'>
          <LockIcon className='size-3.5 text-private' /> Chọn mục bạn muốn chia
          sẻ với nhóm. Mục riêng tư chỉ mình bạn thấy.
        </p>
        <dl className='divide-y'>
          {DECLARATION.map(([label, value, shared]) => (
            <div key={label} className='flex items-center gap-3 py-1.5'>
              <div className='min-w-0 flex-1'>
                <dt className='text-[11px] text-muted-foreground'>{label}</dt>
                <dd className='truncate font-semibold'>{value}</dd>
              </div>
              <Badge
                className='border border-current/20'
                variant={shared ? 'tint' : 'private'}
              >
                {shared ? 'Chia sẻ' : 'Riêng tư'}
              </Badge>
            </div>
          ))}
        </dl>
        <div className='mt-2.5 flex items-center gap-2'>
          <Button size='xs'>Xác nhận</Button>
          <Button size='xs' variant='outline'>
            Lưu nháp
          </Button>
        </div>
      </div>
    </div>
  );
}

const ROUTE = [
  { y: 88, x: 150 },
  { y: 70, x: 228 },
  { x: 86, y: 52 },
  { x: 84, y: 150 },
  { x: 214, y: 190 },
  { x: 186, y: 172 },
  { x: 36, y: 128 },
];

const ITINERARY = [
  ['07:30', 'Đền Ngọc Sơn', 'Di tích · 45 phút'],
  ['09:00', 'Cà phê trứng', 'Đi bộ 8 phút · 550 m'],
  ['11:30', 'Bún chả Hàng Mành', 'Xe điện phố cổ 10 phút'],
  ['14:00', 'Nhà thờ Lớn', 'Đi bộ 12 phút'],
];

function PlansPanel({ active }: { active: boolean }) {
  return (
    <div className='grid gap-4 p-5 md:grid-cols-[1.1fr_1fr]'>
      <div className='space-y-3'>
        <div className='grid grid-cols-2 gap-2 text-xs'>
          <div className='rounded-md border-2 border-primary bg-primary-tint-soft p-2.5'>
            <div className='flex items-center justify-between gap-1'>
              <p className='font-bold'>Phương án A</p>
              <span className='rounded-full bg-primary px-1.5 py-0.5 text-[10px] font-semibold text-white'>
                Đang chốt
              </span>
            </div>
            <p className='mt-0.5 text-muted-foreground'>Di sản & ẩm thực</p>
            <p className='tnum mt-1 font-semibold text-primary'>
              ~1.050.000đ/người
            </p>
          </div>
          <div className='rounded-md border bg-card p-2.5'>
            <div className='flex items-center justify-between gap-1'>
              <p className='font-bold'>Phương án B</p>
              <span className='rounded-full bg-secondary px-1.5 py-0.5 text-[10px] font-semibold text-muted-foreground'>
                Đã giữ
              </span>
            </div>
            <p className='mt-0.5 text-muted-foreground'>Ăn chơi buổi tối</p>
            <p className='tnum mt-1 font-semibold text-muted-foreground'>
              ~920.000đ/người
            </p>
          </div>
        </div>
        <div className='aspect-[4/3] overflow-hidden rounded-md border'>
          <RouteMap stops={ROUTE} drawn={active} />
        </div>
        <p className='tnum text-xs text-muted-foreground'>
          7 điểm · 6,8 km đi bộ · ~1.050.000đ/người
        </p>
      </div>
      <ol className='space-y-3 text-sm'>
        <p className='font-semibold'>Thứ 7, 01/11 · Phương án A</p>
        {ITINERARY.map(([time, name, detail], i) => (
          <li
            key={name}
            className='grid grid-cols-[42px_22px_1fr] items-start gap-2'
          >
            <span className='tnum pt-0.5 text-xs text-muted-foreground'>
              {time}
            </span>
            <span
              className={cn(
                'grid size-[22px] place-items-center rounded-full text-[11px] font-bold text-white',
                i === 0 ? 'bg-kinetic' : 'bg-primary'
              )}
            >
              {i + 1}
            </span>
            <span>
              <strong>{name}</strong>
              <br />
              <span className='text-xs text-muted-foreground'>{detail}</span>
            </span>
          </li>
        ))}
        <li className='pl-[72px] text-xs text-muted-foreground'>
          + 3 điểm nữa
        </li>
      </ol>
    </div>
  );
}

const ALTERNATIVES = [
  [
    'Bảo tàng Phụ nữ Việt Nam',
    'Trong nhà · 650 m · mở tới 21:00',
    '+0,2 km · +40.000đ/người',
  ],
  [
    'Cà phê ngắm hồ tầng 3',
    'Có mái che · 300 m · nhìn ra Hồ Gươm',
    'Đi bộ ít hơn · +50.000đ/người',
  ],
  [
    'Dời Phố đi bộ sang tối CN',
    'Giữ nguyên điểm · đổi ngày',
    'Không đổi chi phí',
  ],
];

function AdjustPanel() {
  return (
    <div className='space-y-3 p-5 text-sm'>
      <div className='flex items-start gap-2.5 rounded-md border border-warning/40 bg-warning-tint p-3 text-warning-text'>
        <CloudRainIcon className='mt-0.5 size-4 shrink-0' />
        <p>
          <strong>Mưa từ 15:00.</strong> Điểm tiếp theo là Phố đi bộ Hồ Gươm,
          ngoài trời. HarmoTrek tìm được 3 lựa chọn đã kiểm tra giờ mở cửa:
        </p>
      </div>
      <ul className='space-y-2'>
        {ALTERNATIVES.map(([name, detail, cost], i) => (
          <li
            key={name}
            className={cn(
              'flex items-center gap-3 rounded-md border bg-card p-3',
              i === 0 && 'border-2 border-primary bg-primary-tint-soft'
            )}
          >
            <span className='min-w-0 flex-1'>
              <strong>{name}</strong>
              <br />
              <span className='text-xs text-muted-foreground'>{detail}</span>
              <br />
              <span className='text-xs font-semibold text-primary'>{cost}</span>
            </span>
            {i === 0 && (
              <CheckCircle2Icon className='size-5 shrink-0 text-primary' />
            )}
          </li>
        ))}
      </ul>
      <Button size='sm' className='w-full'>
        Gửi đề xuất cho nhóm
      </Button>
      <p className='text-center text-[11px] text-muted-foreground'>
        Lịch trình chỉ đổi khi Trưởng nhóm bấm Áp dụng.
      </p>
    </div>
  );
}

/* ---------- Section ---------- */

/**
 * "Cả nhóm cùng lên kế hoạch": the four steps on the right drive a mock of
 * the trip screen on the left. It advances by itself while the section is on
 * screen (progress bar per step), pauses on hover/focus, and stays put for
 * users who prefer reduced motion.
 */
export function HowItWorks() {
  const sectionRef = useRef<HTMLElement>(null);
  const [active, setActive] = useState(0);
  const [inView, setInView] = useState(false);
  const [paused, setPaused] = useState(false);

  useEffect(() => {
    const el = sectionRef.current;
    if (!el) return;
    const observer = new IntersectionObserver(
      ([entry]) => setInView(!!entry?.isIntersecting),
      {
        threshold: 0.35,
      }
    );
    observer.observe(el);
    return () => observer.disconnect();
  }, []);

  const running = inView && !paused;
  const next = () => setActive(i => (i + 1) % STEPS.length);

  return (
    <section
      ref={sectionRef}
      id='cach-hoat-dong'
      onFocus={() => setPaused(true)}
      onBlur={() => setPaused(false)}
      onMouseEnter={() => setPaused(true)}
      onMouseLeave={() => setPaused(false)}
      className='border-y border-primary-tint bg-primary-tint-soft py-20 md:py-28'
    >
      <div className='container-app grid items-center gap-10 md:grid-cols-[1.6fr_1fr]'>
        <Reveal direction='left' className='order-2 md:order-1'>
          {/* Window of the trip screen, matching the real compact header + tabs. */}
          <div className='overflow-hidden rounded-xl border bg-background shadow-panel transition-[translate,box-shadow] duration-300 hover:-translate-y-1 hover:shadow-card-hover motion-reduce:hover:translate-0'>
            <div className='bg-[linear-gradient(90deg,#0B2A44_0%,#0B72B9_100%)] px-5 py-3.5 text-white'>
              <div className='flex items-center justify-between gap-3'>
                <div className='min-w-0'>
                  <span className='inline-block rounded-full bg-white/15 px-2 py-0.5 text-[10px] font-semibold tracking-wide uppercase'>
                    {active === 3 ? 'Đang diễn ra' : 'Đang lên kế hoạch'}
                  </span>
                  <p className='mt-1 truncate text-base font-bold'>
                    Hồ Gươm 2 ngày 1 đêm
                  </p>
                  <p className='text-xs text-white/80'>
                    Thứ 7 01/11 – CN 02/11 · 3/4 đã xác nhận khai báo
                  </p>
                </div>
                <div className='flex shrink-0 -space-x-1'>
                  {['MA', 'KN', 'LH', 'QT'].map(w => (
                    <Avatar key={w} who={w} className='ring-ink/60' />
                  ))}
                </div>
              </div>
            </div>
            <div className='flex items-center gap-1 overflow-x-auto border-b bg-card px-4 text-xs font-semibold'>
              {(
                [
                  ['Lịch trình', active === 2],
                  ['Bản đồ', false],
                  ['Khai báo', active === 1],
                  ['Chi tiêu', false],
                  ['Thông tin', active === 0],
                ] as const
              ).map(([label, isCurrent]) => (
                <span
                  key={label}
                  className={cn(
                    '-mb-px shrink-0 border-b-2 px-2.5 py-2.5 transition-colors',
                    isCurrent
                      ? 'border-primary text-primary'
                      : 'border-transparent text-muted-foreground'
                  )}
                >
                  {label}
                </span>
              ))}
              {active === 3 && (
                <span className='ml-auto shrink-0 rounded-full bg-kinetic px-2 py-0.5 text-[10px] font-bold text-white'>
                  Đang theo dõi
                </span>
              )}
            </div>
            {/* All panels share one grid cell so the box keeps the tallest height. */}
            <div className='grid min-h-[430px]'>
              {[
                <InvitePanel key={0} />,
                <DeclarePanel key={1} />,
                <PlansPanel key={2} active={active === 2} />,
                <AdjustPanel key={3} />,
              ].map((panel, i) => (
                <div
                  key={i}
                  role='tabpanel'
                  id={`htw-panel-${i}`}
                  aria-hidden={active !== i}
                  aria-labelledby={`htw-tab-${i}`}
                  className={cn(
                    '[grid-area:1/1] transition-[opacity,translate] duration-500 motion-reduce:transition-none',
                    active === i
                      ? 'translate-y-0 opacity-100'
                      : 'pointer-events-none translate-y-2 opacity-0'
                  )}
                >
                  {panel}
                </div>
              ))}
            </div>
          </div>
        </Reveal>

        <div className='order-1 md:order-2'>
          <Reveal>
            <h2 className='mb-6 text-[32px] leading-[1.05] font-bold tracking-[-0.035em] md:text-[44px]'>
              Cả nhóm cùng
              <br />
              lên kế hoạch.
            </h2>
          </Reveal>
          <div
            role='tablist'
            aria-label='Các bước'
            className='space-y-2'
            aria-orientation='vertical'
          >
            {STEPS.map((step, i) => {
              const selected = active === i;
              return (
                <Reveal index={i} key={step.title}>
                  <button
                    role='tab'
                    type='button'
                    id={`htw-tab-${i}`}
                    aria-selected={selected}
                    onClick={() => setActive(i)}
                    aria-controls={`htw-panel-${i}`}
                    className={cn(
                      'relative flex w-full gap-4 overflow-hidden rounded-lg border px-4 py-4 text-left transition-[background-color,border-color,translate,box-shadow] duration-200 outline-none focus-visible:ring-2 focus-visible:ring-ring',
                      selected
                        ? 'border-border bg-card shadow-card'
                        : 'border-transparent hover:-translate-y-0.5 hover:border-border hover:bg-card hover:shadow-card'
                    )}
                  >
                    <span
                      className={cn(
                        'tnum grid size-7 shrink-0 place-items-center rounded-full text-sm font-bold transition-colors',
                        selected
                          ? 'bg-kinetic text-kinetic-foreground'
                          : 'bg-primary-tint text-primary-hover'
                      )}
                    >
                      {i + 1}
                    </span>
                    <span>
                      <span
                        className={cn(
                          'block font-semibold',
                          !selected && 'text-muted-foreground'
                        )}
                      >
                        {step.title}
                      </span>
                      <span
                        className={cn(
                          'grid text-sm text-muted-foreground transition-[grid-template-rows,opacity] duration-300',
                          selected
                            ? 'grid-rows-[1fr] opacity-100'
                            : 'grid-rows-[0fr] opacity-0'
                        )}
                      >
                        <span className='overflow-hidden'>{step.desc}</span>
                      </span>
                    </span>
                    {selected && (
                      // Progress of the current step; when it ends, the next step starts.
                      <span
                        aria-hidden
                        key={`progress-${i}`}
                        onAnimationEnd={next}
                        className='absolute bottom-0 left-0 h-[3px] w-full origin-left bg-kinetic motion-reduce:hidden'
                        style={{
                          animationFillMode: 'forwards',
                          animationName: 'step-progress',
                          animationDuration: `${STEP_MS}ms`,
                          animationTimingFunction: 'linear',
                          animationPlayState: running ? 'running' : 'paused',
                        }}
                      />
                    )}
                  </button>
                </Reveal>
              );
            })}
          </div>
          <Button asChild className='mt-5' variant='kinetic'>
            <a href='#tham-khao'>Xem chuyến đi mẫu</a>
          </Button>
        </div>
      </div>
    </section>
  );
}

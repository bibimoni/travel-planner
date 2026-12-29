'use client';

import { useRef, useState, useEffect, useLayoutEffect } from 'react';

import { cn } from '@/shared/lib/utils';
import { Button } from '@/shared/components/ui/button';

type Step = { body: string; title: string; target: string };

const STEPS: Step[] = [
  {
    target: 'hero',
    title: 'Tạo chuyến đi nhanh',
    body: 'Nhập điểm đến hoặc chọn một gợi ý, rồi bấm Tạo chuyến đi. Bạn sẽ là Trưởng nhóm của chuyến đi đó.',
  },
  {
    target: 'steps',
    title: 'Các bước lên kế hoạch',
    body: 'Tạo chuyến đi, mời bạn bè, mỗi người khai báo, rồi chốt phương án hợp ý cả nhóm. Bước nào xong sẽ được đánh dấu.',
  },
  {
    target: 'reference',
    title: 'Chưa có ý tưởng?',
    body: 'Tạo chuyến đi từ lịch trình mà nhóm khác đã đi, rồi chỉnh lại cho nhóm bạn.',
  },
  {
    target: 'bell',
    title: 'Thông báo',
    body: 'Lời mời, phương án mới và nhắc nhở trước chuyến đi sẽ hiện ở đây.',
  },
  {
    target: 'tour-replay',
    title: 'Xem lại hướng dẫn',
    body: 'Bấm vào đây bất cứ lúc nào để xem lại các bước này.',
  },
];

type Box = { top: number; left: number; width: number; height: number };

const PAD = 8;
/** Sticky app header height. */
const HEADER = 61;

/**
 * First-visit tour (frames home-tour1…5). A flat navy dim with a cut-out
 * around the target (no blur), and a card next to it. Esc or "Bỏ qua" ends it.
 */
export function HomeTour({ onFinish }: { onFinish: () => void }) {
  // Only steps whose target is on this page (the reference trips exist only
  // on the first-visit home, not on the dashboard).
  const [steps, setSteps] = useState(STEPS);
  useEffect(() => {
    // One frame later the page sections are rendered.
    const raf = requestAnimationFrame(() =>
      setSteps(
        STEPS.filter(x => document.querySelector(`[data-tour="${x.target}"]`))
      )
    );
    return () => cancelAnimationFrame(raf);
  }, []);
  const [index, setIndex] = useState(0);
  const [box, setBox] = useState<Box | null>(null);
  const step = steps[index] ?? STEPS[0]!;
  const last = index >= steps.length - 1;

  const cardRef = useRef<HTMLDivElement>(null);
  const [cardH, setCardH] = useState(220);

  // Real card height (the text differs per step).
  useLayoutEffect(() => {
    const el = cardRef.current;
    if (!el) return;
    const ro = new ResizeObserver(() => setCardH(el.offsetHeight));
    ro.observe(el);
    return () => ro.disconnect();
  }, []);

  const targetEl = () =>
    document.querySelector<HTMLElement>(`[data-tour="${step.target}"]`);

  // Scroll once per step.
  useLayoutEffect(() => {
    const el = targetEl();
    if (!el) return;
    // Header items (bell, help) are always visible: no scrolling.
    if (el.closest('header')) return;
    // Put the target just below the card, so the card sits above it and
    // covers nothing; tall targets are cut at the bottom, not the top.
    const want = HEADER + 12 + cardH + 16 + PAD;
    window.scrollBy({
      behavior: 'instant' as ScrollBehavior,
      top: el.getBoundingClientRect().top - want,
    });
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [step.target]);

  // Re-measure on scroll/resize without scrolling again, so the user can scroll.
  useLayoutEffect(() => {
    const measure = () => {
      const el = targetEl();
      if (!el) return setBox(null);
      const r = el.getBoundingClientRect();
      setBox({
        top: r.top - PAD,
        left: r.left - PAD,
        width: r.width + PAD * 2,
        height: r.height + PAD * 2,
      });
    };
    measure();
    window.addEventListener('resize', measure);
    window.addEventListener('scroll', measure, true);
    return () => {
      window.removeEventListener('resize', measure);
      window.removeEventListener('scroll', measure, true);
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [step.target]);

  useLayoutEffect(() => {
    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && onFinish();
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [onFinish]);

  // Above the target if it fits, else below, else over the target; always
  // kept inside the viewport (never under the header or off-screen).
  const cardWidth = 340;
  const GAP = 16;
  let cardStyle: React.CSSProperties = {
    top: '40%',
    left: '50%',
    width: cardWidth,
    transform: 'translateX(-50%)',
  };
  if (box) {
    const vh = window.innerHeight;
    const bottom = box.top + box.height;
    const minTop = HEADER + 12;
    const maxTop = vh - cardH - 12;
    let top: number;
    if (box.top - GAP - cardH >= minTop - 2) top = box.top - GAP - cardH;
    else if (bottom + GAP + cardH <= vh - 12) top = bottom + GAP;
    else top = Math.max(box.top + GAP, minTop);
    cardStyle = {
      width: cardWidth,
      top: Math.min(Math.max(top, minTop), Math.max(minTop, maxTop)),
      left: Math.min(
        Math.max(12, box.left + GAP),
        window.innerWidth - cardWidth - 12
      ),
    };
  }

  return (
    <div
      role='dialog'
      aria-modal='true'
      aria-label='Hướng dẫn'
      className='fixed inset-0 z-[60]'
    >
      {box ? (
        <div
          aria-hidden
          style={{ ...box, boxShadow: '0 0 0 9999px rgba(15,23,42,0.45)' }}
          className='pointer-events-none fixed rounded-lg border-2 border-brand transition-all duration-300'
        />
      ) : (
        <div aria-hidden className='fixed inset-0 bg-ink/45' />
      )}
      <div
        ref={cardRef}
        style={cardStyle}
        className='fixed max-w-[calc(100vw-24px)] rounded-lg border bg-card p-4 shadow-card-hover'
      >
        <p className='text-xs font-bold text-primary'>
          Hướng dẫn {index + 1}/{steps.length}
        </p>
        <p className='mt-1 font-bold'>{step.title}</p>
        <p className='mt-1.5 text-sm text-muted-foreground'>{step.body}</p>
        <div className='mt-4 flex items-center gap-3'>
          <span aria-hidden className='flex gap-1'>
            {steps.map((_, i) => (
              <span
                key={i}
                className={cn(
                  'h-1.5 rounded-full transition-all',
                  i === index ? 'w-4 bg-primary' : 'w-1.5 bg-border'
                )}
              />
            ))}
          </span>
          <div className='ml-auto flex items-center gap-2'>
            <Button size='sm' variant='ghost' onClick={onFinish}>
              Bỏ qua
            </Button>
            {index > 0 && (
              <Button
                size='sm'
                variant='outline'
                onClick={() => setIndex(i => i - 1)}
              >
                Quay lại
              </Button>
            )}
            <Button
              size='sm'
              autoFocus
              onClick={() => (last ? onFinish() : setIndex(i => i + 1))}
            >
              {last ? 'Xong' : 'Tiếp theo'}
            </Button>
          </div>
        </div>
      </div>
    </div>
  );
}

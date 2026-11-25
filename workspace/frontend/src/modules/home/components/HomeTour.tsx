'use client';

import { useState, useLayoutEffect } from 'react';

import { cn } from '@/shared/lib/utils';
import { Button } from '@/shared/components/ui/button';

type Step = { body: string; title: string; target: string };

const STEPS: Step[] = [
  {
    target: 'hero',
    title: 'Bắt đầu từ câu này',
    body: 'Điền nốt câu, hoặc chọn một gợi ý, rồi bấm Tạo chuyến đi. Bạn sẽ là Trưởng nhóm của chuyến đi đó.',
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

/**
 * First-visit tour (frames home-tour1…5). A flat navy dim with a cut-out
 * around the target (no blur), and a card next to it. Esc or "Bỏ qua" ends it.
 */
export function HomeTour({ onFinish }: { onFinish: () => void }) {
  const [index, setIndex] = useState(0);
  const [box, setBox] = useState<Box | null>(null);
  const step = STEPS[index]!;
  const last = index === STEPS.length - 1;

  useLayoutEffect(() => {
    const measure = () => {
      const el = document.querySelector<HTMLElement>(
        `[data-tour="${step.target}"]`
      );
      if (!el) return setBox(null);
      el.scrollIntoView({
        block: 'center',
        behavior: 'instant' as ScrollBehavior,
      });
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
  }, [step.target]);

  useLayoutEffect(() => {
    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && onFinish();
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [onFinish]);

  // Card below the target, or above when there is no room.
  const cardWidth = 340;
  const below = box
    ? box.top + box.height + 16 + 200 < window.innerHeight
    : true;
  const cardStyle: React.CSSProperties = box
    ? {
        width: cardWidth,
        left: Math.min(
          Math.max(12, box.left),
          window.innerWidth - cardWidth - 12
        ),
        ...(below
          ? { top: box.top + box.height + 16 }
          : { bottom: window.innerHeight - box.top + 16 }),
      }
    : {
        top: '40%',
        left: '50%',
        width: cardWidth,
        transform: 'translateX(-50%)',
      };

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
        style={cardStyle}
        className='fixed max-w-[calc(100vw-24px)] rounded-lg border bg-card p-4 shadow-card-hover'
      >
        <p className='text-xs font-bold text-primary'>
          Hướng dẫn {index + 1}/{STEPS.length}
        </p>
        <p className='mt-1 font-bold'>{step.title}</p>
        <p className='mt-1.5 text-sm text-muted-foreground'>{step.body}</p>
        <div className='mt-4 flex items-center gap-3'>
          <span aria-hidden className='flex gap-1'>
            {STEPS.map((_, i) => (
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

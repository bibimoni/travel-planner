'use client';

import { useRef, useEffect } from 'react';

import { Loader2Icon } from 'lucide-react';

import { Button } from '@/shared/components/ui/button';

/**
 * End of a paged list: loads the next page when it scrolls into view
 * (infinite scroll), with a button as a fallback.
 */
export function LoadMore({
  onLoad,
  hasMore,
  loading,
  remaining,
  doneLabel = 'Đã hiện hết.',
}: {
  hasMore: boolean;
  loading: boolean;
  doneLabel?: string;
  remaining?: number;
  onLoad: () => void;
}) {
  const ref = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const el = ref.current;
    if (!el || !hasMore) return;
    const io = new IntersectionObserver(
      ([e]) => e?.isIntersecting && !loading && onLoad(),
      { rootMargin: '200px' }
    );
    io.observe(el);
    return () => io.disconnect();
  }, [hasMore, loading, onLoad]);

  if (!hasMore) {
    return (
      <p className='py-3 text-center text-xs text-muted-foreground'>
        {doneLabel}
      </p>
    );
  }
  return (
    <div ref={ref} className='flex justify-center py-2'>
      <Button size='sm' onClick={onLoad} variant='outline' disabled={loading}>
        {loading ? (
          <>
            <Loader2Icon className='animate-spin' /> Đang tải…
          </>
        ) : (
          `Tải thêm${remaining ? ` (còn ${remaining})` : ''}`
        )}
      </Button>
    </div>
  );
}

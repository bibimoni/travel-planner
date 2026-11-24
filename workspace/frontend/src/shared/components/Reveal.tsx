'use client';

import { useRef, useState, useEffect } from 'react';

import { cn } from '@/shared/lib/utils';

type Direction = 'up' | 'left' | 'fade' | 'zoom' | 'right';

const HIDDEN: Record<Direction, string> = {
  fade: 'opacity-0',
  up: 'translate-y-6 opacity-0',
  zoom: 'scale-[0.97] opacity-0',
  left: '-translate-x-8 opacity-0',
  right: 'translate-x-8 opacity-0',
};

/**
 * One IntersectionObserver for every <Reveal> on the page. Each element is
 * revealed once, the first time 15% of it enters the viewport.
 */
const callbacks = new WeakMap<Element, () => void>();
let observer: null | IntersectionObserver = null;

const observe = (el: Element, onEnter: () => void) => {
  observer ??= new IntersectionObserver(
    entries => {
      entries.forEach(entry => {
        if (!entry.isIntersecting) return;
        callbacks.get(entry.target)?.();
        callbacks.delete(entry.target);
        observer?.unobserve(entry.target);
      });
    },
    { threshold: 0.15, rootMargin: '0px 0px -8% 0px' }
  );
  callbacks.set(el, onEnter);
  observer.observe(el);
  return () => {
    callbacks.delete(el);
    observer?.unobserve(el);
  };
};

type RevealProps = {
  /** Stagger items in a grid: pass the index, each step adds 80 ms. */
  index?: number;
  /** Extra delay in ms. */
  delay?: number;
  className?: string;
  direction?: Direction;
  children: React.ReactNode;
  as?: 'li' | 'div' | 'figure' | 'section';
};

/**
 * Scroll reveal: content slides or fades in when it scrolls into view.
 * IntersectionObserver + Tailwind transitions, no animation library.
 * Users with "reduce motion" turned on see the content without movement.
 */
export function Reveal({
  children,
  className,
  index = 0,
  delay = 0,
  as: Tag = 'div',
  direction = 'up',
}: RevealProps) {
  const ref = useRef<HTMLElement>(null);
  const [visible, setVisible] = useState(false);

  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    return observe(el, () => setVisible(true));
  }, []);

  return (
    <Tag
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      ref={ref as any}
      style={{ transitionDelay: `${delay + index * 80}ms` }}
      className={cn(
        'transition-[opacity,translate,scale] duration-700 ease-[cubic-bezier(0.2,0.7,0.2,1)] motion-reduce:translate-0 motion-reduce:scale-100 motion-reduce:opacity-100 motion-reduce:transition-none',
        visible ? 'translate-0 scale-100 opacity-100' : HIDDEN[direction],
        className
      )}
    >
      {children}
    </Tag>
  );
}

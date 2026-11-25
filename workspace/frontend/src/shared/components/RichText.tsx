import { Fragment } from 'react';

import { cn } from '@/shared/lib/utils';

const REF = /([@#!])\[([^\]]+)\]\(([a-z]+):([^)]+)\)|\*\*([^*]+)\*\*/g;

const REF_STYLE: Record<string, string> = {
  '@': 'text-primary',
  '!': 'bg-kinetic-tint text-kinetic-text',
  '#': 'bg-primary-tint text-primary-hover',
};

/**
 * Renders message text with references (CONTEXT.md "Tham chiếu"):
 * `@[name](user:id)`, `#[place](place:id)`, `![plan](plan:id)`, and `**bold**`.
 */
export function RichText({
  text,
  className,
}: {
  text: string;
  className?: string;
}) {
  const parts: React.ReactNode[] = [];
  let last = 0;
  for (const m of text.matchAll(REF)) {
    if (m.index > last) parts.push(text.slice(last, m.index));
    if (m[5]) {
      parts.push(<strong key={m.index}>{m[5]}</strong>);
    } else {
      const [, sigil, label] = m;
      parts.push(
        <span
          key={m.index}
          className={cn(
            'rounded px-1 font-semibold whitespace-nowrap',
            REF_STYLE[sigil!]
          )}
        >
          {sigil}
          {label}
        </span>
      );
    }
    last = m.index + m[0].length;
  }
  parts.push(text.slice(last));
  return (
    <span className={className}>
      {parts.map((p, i) => (
        <Fragment key={i}>{p}</Fragment>
      ))}
    </span>
  );
}

/** Plain text of a message: `@[Name](user:id)` becomes `@Name` (for previews and lists). */
export const stripRefs = (text: string) =>
  text
    .replace(/([@#!])\[([^\]]+)\]\([a-z]+:[^)]+\)/g, '$1$2')
    .replace(/\*\*([^*]+)\*\*/g, '$1');

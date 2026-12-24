import { Fragment } from 'react';

import { cn } from '@/shared/lib/utils';

const REF =
  /([@#!])\[([^\]]+)\]\(([a-z]+):([^)]+)\)|\*\*([^*]+)\*\*|(@HarmoTrek AI)/g;

const REF_STYLE: Record<string, string> = {
  '!': 'bg-kinetic-tint text-kinetic-text',
  '@': 'bg-primary-tint text-primary-hover',
  '#': 'bg-primary-tint text-primary-hover',
};

/**
 * Renders message text with references (CONTEXT.md "Tham chiếu"):
 * `@[name](user:id)`, `#[place](place:id)`, `![plan](plan:id)`, and `**bold**`.
 */
/** On a dark (own, blue) bubble references need light colours. */
const REF_STYLE_ON_DARK: Record<string, string> = {
  '@': 'bg-white/20 text-white',
  '!': 'bg-white text-kinetic-text',
  '#': 'bg-white text-primary-hover',
};

export function RichText({
  text,
  onDark,
  gonePlan,
  className,
}: {
  text: string;
  onDark?: boolean;
  className?: string;
  /** True for a phương án no longer in the kept list (UC-07-0003). */
  gonePlan?: (id: string) => boolean;
}) {
  const parts: React.ReactNode[] = [];
  let last = 0;
  for (const m of text.matchAll(REF)) {
    if (m.index > last) parts.push(text.slice(last, m.index));
    if (m[6]) {
      parts.push(
        <span
          key={m.index}
          className={cn(
            'rounded px-1 font-semibold whitespace-nowrap',
            (onDark ? REF_STYLE_ON_DARK : REF_STYLE)['@']
          )}
        >
          {m[6]}
        </span>
      );
    } else if (m[5]) {
      parts.push(<strong key={m.index}>{m[5]}</strong>);
    } else {
      const [, sigil, label, type, id] = m;
      parts.push(
        <span
          key={m.index}
          className={cn(
            'rounded px-1 font-semibold whitespace-nowrap',
            (onDark ? REF_STYLE_ON_DARK : REF_STYLE)[sigil!]
          )}
        >
          {sigil}
          {label}
          {type === 'plan' && gonePlan?.(id!) && (
            <span className='font-normal italic'> (phương án không còn)</span>
          )}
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

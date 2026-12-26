import { cn } from '@/shared/lib/utils';

import { categoryStyle } from '../categoryStyle';

/** The colour and icon of a kind of place, as its dot on the map. */
export function CategoryMark({
  category,
  className,
}: {
  category?: string;
  className?: string;
}) {
  const { Icon, color } = categoryStyle(category);
  return (
    <span
      aria-hidden
      style={{ background: color }}
      className={cn(
        'grid size-10 shrink-0 place-items-center rounded-lg text-white',
        className
      )}
    >
      <Icon className='size-5' />
    </span>
  );
}

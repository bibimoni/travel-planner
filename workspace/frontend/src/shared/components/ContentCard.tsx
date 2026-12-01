import Link from 'next/link';
import Image from 'next/image';
import { ImageIcon } from 'lucide-react';
import { cva } from 'class-variance-authority';

import { cn } from '@/shared/lib/utils';
import { Skeleton } from '@/shared/components/ui/skeleton';

/**
 * ContentCard: the design-system card for places, trips, plans… Built from
 * the card patterns in the mockup (landing page, Trang của tôi).
 *
 * Layouts
 * - vertical:   media on top, text below (place / food / trip cards)
 * - horizontal: thumbnail left, text right (lists, "Sắp vào mùa")
 * - overlay:    text on top of a full-bleed photo (featured, moments)
 *
 * Every text slot is optional except `title`. Without `image` the media area
 * shows a flat placeholder; with `loading` the whole card is a skeleton of
 * the same shape. See /design-system for every combination.
 *
 * shadcn's `Card` (ui/card.tsx) stays as the plain container for forms and
 * panels; use ContentCard for anything with a picture and a title.
 */

export type ContentCardLayout = 'overlay' | 'vertical' | 'horizontal';
export type ContentCardSize = 'sm' | 'md' | 'lg';
export type ContentCardAspect = 'video' | 'square' | 'portrait' | 'landscape';

const root = cva('group/card relative isolate flex min-w-0 text-left', {
  defaultVariants: {
    size: 'md',
    tone: 'default',
    layout: 'vertical',
    surface: 'outline',
  },
  variants: {
    size: { sm: '', md: '', lg: '' },
    tone: {
      // Text on a dark section background.
      inverse: 'text-white',
      default: 'text-foreground',
    },
    layout: {
      vertical: 'flex-col',
      horizontal: 'flex-row items-start',
      overlay:
        'flex-col justify-end overflow-hidden rounded-lg bg-ink text-white',
    },
    surface: {
      // No box: just media + text, for editorial sections.
      plain: '',
      // White card with a 1px border (DESIGN.md Level 1).
      outline: 'rounded-lg border bg-card shadow-card',
    },
  },
  compoundVariants: [
    {
      size: 'sm',
      layout: 'vertical',
      surface: 'outline',
      className: 'gap-2 p-2',
    },
    {
      size: 'md',
      layout: 'vertical',
      surface: 'outline',
      className: 'gap-3 p-2.5 pb-3',
    },
    {
      size: 'lg',
      layout: 'vertical',
      surface: 'outline',
      className: 'gap-4 p-3 pb-4',
    },
    { size: 'sm', surface: 'plain', layout: 'vertical', className: 'gap-2' },
    { size: 'md', surface: 'plain', layout: 'vertical', className: 'gap-3' },
    { size: 'lg', surface: 'plain', layout: 'vertical', className: 'gap-3' },
    { size: 'sm', className: 'gap-3', layout: 'horizontal' },
    { size: 'md', className: 'gap-4', layout: 'horizontal' },
    { size: 'lg', className: 'gap-5', layout: 'horizontal' },
    { size: 'sm', className: 'p-2', surface: 'outline', layout: 'horizontal' },
    { size: 'md', className: 'p-3', surface: 'outline', layout: 'horizontal' },
    { size: 'lg', className: 'p-4', surface: 'outline', layout: 'horizontal' },
    { size: 'sm', layout: 'overlay', className: 'min-h-[200px] p-3' },
    { size: 'md', layout: 'overlay', className: 'min-h-[300px] p-5' },
    {
      size: 'lg',
      layout: 'overlay',
      className: 'min-h-[360px] p-5 md:min-h-[420px] md:p-6',
    },
    // Overlay is always a photo box; surface does not apply.
    { layout: 'overlay', surface: 'outline', className: 'border-0 bg-ink' },
  ],
});

const ASPECT: Record<ContentCardAspect, string> = {
  video: 'aspect-video',
  square: 'aspect-square',
  portrait: 'aspect-[4/5]',
  landscape: 'aspect-[4/3]',
};

const THUMB: Record<ContentCardSize, string> = {
  sm: 'w-16',
  md: 'w-24',
  lg: 'w-40',
};

const titleSize = cva('font-bold tracking-[-0.01em]', {
  variants: {
    size: { sm: '', md: '', lg: '' },
    layout: { vertical: '', horizontal: '', overlay: 'tracking-[-0.03em]' },
  },
  compoundVariants: [
    { size: 'sm', layout: 'vertical', className: 'text-sm' },
    { size: 'md', layout: 'vertical', className: 'text-base' },
    { size: 'lg', layout: 'vertical', className: 'text-xl' },
    { size: 'sm', layout: 'horizontal', className: 'text-sm' },
    { size: 'md', layout: 'horizontal', className: 'text-base' },
    { size: 'lg', layout: 'horizontal', className: 'text-lg' },
    { size: 'sm', layout: 'overlay', className: 'text-base' },
    { size: 'md', layout: 'overlay', className: 'text-2xl' },
    { size: 'lg', layout: 'overlay', className: 'text-3xl md:text-4xl' },
  ],
});

export type ContentCardProps = {
  title: React.ReactNode;
  size?: ContentCardSize;
  layout?: ContentCardLayout;
  tone?: 'default' | 'inverse';
  surface?: 'plain' | 'outline';

  /** Set to false for a text-only card (no media, no placeholder). */
  media?: boolean;
  imageAlt?: string;
  /** `sizes` for next/image; defaults suit a 3–4 column grid. */
  imageSizes?: string;
  /** Photo URL. `null`/omitted shows the placeholder (except `media={false}`). */
  image?: null | string;
  imagePriority?: boolean;
  /** Media ratio for vertical/horizontal layouts. */
  aspect?: ContentCardAspect;

  /** Meta line, e.g. icon + "Tháng 11 – 4" or "6 điểm · ~350.000đ". */
  note?: React.ReactNode;
  /** Badge on the photo (top-left). Use <Badge>. */
  badge?: React.ReactNode;
  /** Right-aligned info (horizontal layout), e.g. duration and price. */
  aside?: React.ReactNode;
  /** Small line above the title: region, time, status. */
  eyebrow?: React.ReactNode;
  /** Buttons / links. They stay clickable when `href` makes the card a link. */
  actions?: React.ReactNode;
  /** One or two lines under the title. */
  subtitle?: React.ReactNode;

  /** Makes the whole card clickable (stretched link on the title). */
  href?: string;
  /** Render a skeleton of the same shape. */
  loading?: boolean;
  /**
   * Hover feedback: photo zoom, and for outline cards the DESIGN.md Level 2
   * lift (4px up + a deeper soft shadow). Defaults to on when `href` is set.
   */
  interactive?: boolean;

  className?: string;
  mediaClassName?: string;
  /** Clamp the subtitle to this many lines (default 2). */
  subtitleLines?: 1 | 2 | 3;
  as?: 'li' | 'div' | 'article';
  headingAs?: 'p' | 'h2' | 'h3' | 'h4';
};

function MediaPlaceholder({ inverse }: { inverse?: boolean }) {
  return (
    <div
      aria-hidden
      className={cn(
        'absolute inset-0 grid place-items-center',
        inverse
          ? 'bg-white/10 text-white/40'
          : 'bg-secondary text-subtle-foreground'
      )}
    >
      <ImageIcon className='size-1/4 max-h-10 max-w-10' />
    </div>
  );
}

/** Hover styles per surface: lift + deeper soft shadow, or title colour for plain cards. */
const HOVER = {
  plain:
    '[&_h2,&_h3,&_h4]:transition-colors hover:[&_h2,&_h3,&_h4]:text-primary',
  // Plain card on a dark section: light blue (inverse-primary) title.
  plainInverse:
    '[&_h2,&_h3,&_h4]:transition-colors hover:[&_h2,&_h3,&_h4]:text-[#7CCFF5]',
  overlay:
    'transition-[translate,box-shadow] duration-300 hover:-translate-y-1 hover:shadow-card-hover motion-reduce:hover:translate-0',
  outline:
    'transition-[translate,box-shadow] duration-300 hover:-translate-y-1 hover:shadow-card-hover motion-reduce:hover:translate-0',
};

const CLAMP = { 1: 'line-clamp-1', 2: 'line-clamp-2', 3: 'line-clamp-3' };

export function ContentCard({
  note,
  href,
  title,
  image,
  badge,
  aside,
  eyebrow,
  actions,
  loading,
  subtitle,
  className,
  imageSizes,
  size = 'md',
  media = true,
  imageAlt = '',
  imagePriority,
  mediaClassName,
  tone = 'default',
  subtitleLines = 2,
  layout = 'vertical',
  surface = 'outline',
  as: Tag = 'article',
  aspect = 'landscape',
  interactive = !!href,
  headingAs: Heading = 'h3',
}: ContentCardProps) {
  if (loading) {
    return (
      <ContentCardSkeleton
        size={size}
        media={media}
        layout={layout}
        aspect={aspect}
        surface={surface}
        className={className}
      />
    );
  }

  const overlay = layout === 'overlay';
  const inverse = overlay || tone === 'inverse';
  const muted = inverse ? 'text-white/80' : 'text-muted-foreground';

  const titleNode = href ? (
    <Link
      href={href}
      className='outline-none after:absolute after:inset-0 after:z-0 after:rounded-[inherit] focus-visible:after:ring-2 focus-visible:after:ring-ring'
    >
      {title}
    </Link>
  ) : (
    title
  );

  const mediaNode = media && (
    <div
      className={cn(
        'relative shrink-0 overflow-hidden bg-secondary',
        overlay
          ? 'absolute inset-0 -z-10 rounded-none'
          : layout === 'horizontal'
            ? cn('aspect-square rounded-md', THUMB[size])
            : cn(
                'w-full',
                ASPECT[aspect],
                surface === 'outline' ? 'rounded-md' : 'rounded-lg'
              ),
        mediaClassName
      )}
    >
      {image ? (
        <Image
          fill
          src={image}
          alt={imageAlt}
          priority={imagePriority}
          className={cn(
            'object-cover',
            interactive &&
              'transition-transform duration-700 ease-out group-hover/card:scale-[1.05] motion-reduce:transition-none'
          )}
          sizes={
            imageSizes ??
            (layout === 'horizontal'
              ? '160px'
              : overlay && size === 'lg'
                ? '(min-width: 768px) 50vw, 100vw'
                : '(min-width: 1024px) 25vw, (min-width: 640px) 50vw, 100vw')
          }
        />
      ) : (
        <MediaPlaceholder inverse={overlay} />
      )}
      {overlay && (
        // Navy scrim so white text stays readable (DESIGN.md photo scrims).
        <div
          className={cn(
            'absolute inset-0 bg-[linear-gradient(rgba(8,18,38,0)_35%,rgba(8,18,38,0.88))] transition-opacity duration-500',
            // Slightly deeper scrim on hover so the text pops.
            interactive && 'group-hover/card:opacity-95'
          )}
        />
      )}
      {badge && !overlay && (
        <div className='absolute top-2 left-2'>{badge}</div>
      )}
    </div>
  );

  return (
    <Tag
      className={cn(
        root({ size, tone, layout, surface }),
        interactive &&
          HOVER[
            layout === 'overlay'
              ? 'overlay'
              : surface === 'plain' && tone === 'inverse'
                ? 'plainInverse'
                : surface
          ],
        className
      )}
    >
      {mediaNode}
      {overlay && badge && (
        <div
          className={cn(
            'absolute',
            size === 'sm' ? 'top-3 left-3' : 'top-4 left-4'
          )}
        >
          {badge}
        </div>
      )}
      {!media && badge && <div className='mb-1'>{badge}</div>}

      <div
        className={cn(
          'flex min-w-0 flex-col',
          // Overlay text sits at the bottom of the photo; others fill the row.
          !overlay && 'flex-1',
          layout === 'horizontal' && 'self-center',
          layout === 'vertical' && surface === 'outline' && 'px-1',
          size === 'sm' ? 'gap-0.5' : 'gap-1'
        )}
      >
        {eyebrow && (
          <div
            className={cn(
              'text-xs font-semibold',
              overlay
                ? 'text-white/80'
                : inverse
                  ? 'text-white/70'
                  : 'text-primary',
              size === 'lg' && 'text-sm'
            )}
          >
            {eyebrow}
          </div>
        )}
        <Heading className={titleSize({ size, layout })}>{titleNode}</Heading>
        {subtitle && (
          <div
            className={cn(
              CLAMP[subtitleLines],
              overlay ? 'text-white/90' : muted,
              size === 'sm' ? 'text-xs' : 'text-sm',
              overlay && size === 'lg' && 'max-w-md text-base'
            )}
          >
            {subtitle}
          </div>
        )}
        {(note || actions) && (
          <div
            className={cn(
              'flex flex-wrap items-center gap-x-3 gap-y-2',
              size === 'lg' ? 'mt-3' : 'mt-1.5'
            )}
          >
            {note && (
              <div
                className={cn(
                  'flex items-center gap-1.5 text-xs [&_svg]:size-3.5',
                  overlay ? 'font-semibold text-[#FDE68A]' : muted,
                  size === 'lg' && 'text-sm [&_svg]:size-4'
                )}
              >
                {note}
              </div>
            )}
            {actions && (
              <div className='relative z-10 ml-auto flex items-center gap-2'>
                {actions}
              </div>
            )}
          </div>
        )}
      </div>

      {aside && (
        <div
          className={cn('tnum shrink-0 self-center text-right text-xs', muted)}
        >
          {aside}
        </div>
      )}
    </Tag>
  );
}

type SkeletonProps = Pick<
  ContentCardProps,
  'size' | 'media' | 'layout' | 'aspect' | 'surface' | 'className'
>;

/** Loading placeholder with the same footprint as the card. */
export function ContentCardSkeleton({
  className,
  size = 'md',
  media = true,
  layout = 'vertical',
  surface = 'outline',
  aspect = 'landscape',
}: SkeletonProps) {
  if (layout === 'overlay') {
    return (
      <Skeleton
        aria-label='Đang tải'
        className={cn(
          root({ size, layout, surface }),
          'bg-secondary',
          className
        )}
      />
    );
  }
  return (
    <div
      aria-label='Đang tải'
      className={cn(root({ size, layout, surface }), className)}
    >
      {media && (
        <Skeleton
          className={cn(
            'shrink-0',
            layout === 'horizontal'
              ? cn('aspect-square', THUMB[size])
              : cn('w-full', ASPECT[aspect])
          )}
        />
      )}
      <div className='flex flex-1 flex-col gap-2 self-center px-1 py-1'>
        <Skeleton className='h-3 w-1/3' />
        <Skeleton className='h-4 w-3/4' />
        <Skeleton className='h-3 w-full' />
      </div>
    </div>
  );
}

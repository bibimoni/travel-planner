import * as React from 'react';

import { Slot } from 'radix-ui';
import { cva, type VariantProps } from 'class-variance-authority';

import { cn } from '@/shared/lib/utils';

/**
 * Tones follow DESIGN.md: kinetic (orange) for urgency / "đang vào mùa",
 * primary tint for neutral info, warning for leader/budget/pending, private
 * (violet) only for "Chỉ mình bạn thấy", overlay for badges on photos.
 */
const badgeVariants = cva(
  'inline-flex w-fit shrink-0 items-center justify-center gap-1 overflow-hidden rounded-full border border-transparent font-semibold whitespace-nowrap transition-[color,box-shadow] focus-visible:border-ring focus-visible:ring-1 focus-visible:ring-ring aria-invalid:border-destructive [&>svg]:pointer-events-none [&>svg]:size-3',
  {
    defaultVariants: {
      size: 'md',
      variant: 'default',
    },
    variants: {
      size: {
        md: 'px-2.5 py-0.5 text-xs',
        sm: 'px-2 py-0.5 text-[11px]',
        lg: 'px-3 py-1 text-xs font-bold',
      },
      variant: {
        overlay: 'bg-white/90 text-ink',
        success: 'bg-[#DCFCE7] text-[#15803D]',
        private: 'bg-private-tint text-private',
        tint: 'bg-primary-tint text-primary-hover',
        warning: 'bg-warning-tint text-warning-text',
        kinetic: 'bg-kinetic text-kinetic-foreground',
        'kinetic-tint': 'bg-kinetic-tint text-kinetic-text',
        danger: 'bg-destructive-tint text-destructive-text',
        destructive: 'bg-destructive text-destructive-foreground',
        link: 'text-primary underline-offset-4 [a&]:hover:underline',
        outline: 'border-border text-foreground [a&]:hover:bg-accent',
        ghost: '[a&]:hover:bg-accent [a&]:hover:text-accent-foreground',
        secondary:
          'bg-secondary text-secondary-foreground [a&]:hover:bg-accent',
        default:
          'bg-primary text-primary-foreground [a&]:hover:bg-primary-hover',
      },
    },
  }
);

function Badge({
  className,
  size = 'md',
  asChild = false,
  variant = 'default',
  ...props
}: React.ComponentProps<'span'> &
  VariantProps<typeof badgeVariants> & { asChild?: boolean }) {
  const Comp = asChild ? Slot.Root : 'span';

  return (
    <Comp
      data-size={size}
      data-slot='badge'
      data-variant={variant}
      className={cn(badgeVariants({ size, variant }), className)}
      {...props}
    />
  );
}

export { Badge, badgeVariants };

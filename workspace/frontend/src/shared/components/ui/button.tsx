import * as React from 'react';

import { Slot } from 'radix-ui';
import { cva, type VariantProps } from 'class-variance-authority';

import { cn } from '@/shared/lib/utils';

/**
 * Variants follow the mockup (workspace/UI design):
 * - default: HarmoBlue Action, most actions.
 * - kinetic: HarmoOrange, one per screen (e.g. "Chốt phương án").
 * - outline: white utility button with slate border.
 */
const buttonVariants = cva(
  "inline-flex shrink-0 cursor-pointer items-center justify-center gap-2 rounded-md text-sm font-semibold whitespace-nowrap transition-colors outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:pointer-events-none disabled:opacity-50 aria-invalid:border-destructive [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
  {
    defaultVariants: {
      size: 'default',
      variant: 'default',
    },
    variants: {
      size: {
        icon: 'size-10',
        'icon-sm': 'size-8',
        'icon-lg': 'size-11',
        sm: 'h-8 gap-1.5 px-3',
        lg: 'h-11 px-5 text-[15px]',
        default: 'h-10 px-4 has-[>svg]:px-3',
        xl: 'h-[52px] px-6 text-[15px] font-bold',
        'icon-xs': "size-6 [&_svg:not([class*='size-'])]:size-3",
        xs: "h-6 gap-1 px-2 text-xs [&_svg:not([class*='size-'])]:size-3",
      },
      variant: {
        ghost: 'hover:bg-accent hover:text-accent-foreground',
        secondary: 'bg-secondary text-secondary-foreground hover:bg-accent',
        tint: 'bg-primary-tint text-primary-hover hover:bg-primary-tint/70',
        default: 'bg-primary text-primary-foreground hover:bg-primary-hover',
        kinetic: 'bg-kinetic text-kinetic-foreground hover:bg-kinetic-hover',
        link: 'h-auto px-0.5 font-bold text-primary underline-offset-4 hover:underline',
        outline:
          'border border-input bg-card text-foreground hover:bg-secondary',
        destructive:
          'bg-destructive text-destructive-foreground hover:bg-destructive-text',
      },
    },
  }
);

function Button({
  className,
  asChild = false,
  size = 'default',
  variant = 'default',
  ...props
}: React.ComponentProps<'button'> &
  VariantProps<typeof buttonVariants> & {
    asChild?: boolean;
  }) {
  const Comp = asChild ? Slot.Root : 'button';

  return (
    <Comp
      data-size={size}
      data-slot='button'
      data-variant={variant}
      className={cn(buttonVariants({ size, variant, className }))}
      {...props}
    />
  );
}

export { Button, buttonVariants };

'use client';

import { cn } from '@/shared/lib/utils';
import {
  Dialog,
  DialogTitle,
  DialogFooter,
  DialogHeader,
  DialogContent,
  DialogDescription,
} from '@/shared/components/ui/dialog';

type Props = { className?: string; children?: React.ReactNode };
type RootProps = Props & {
  open?: boolean;
  onOpenChange?: (o: boolean) => void;
};

/**
 * The same form as a dialog or as its own page (sitemap pages must open by
 * URL). Pick one set with `surface(asPage)` and use S.Root, S.Content…
 */
const page = {
  Root: ({ children }: RootProps) => <>{children}</>,
  Header: ({ children, className }: Props) => (
    <header className={cn('space-y-1', className)}>{children}</header>
  ),
  Description: ({ children, className }: Props) => (
    <p className={cn('text-sm text-muted-foreground', className)}>{children}</p>
  ),
  Title: ({ children, className }: Props) => (
    <h1 className={cn('text-2xl font-bold tracking-[-0.02em]', className)}>
      {children}
    </h1>
  ),
  Footer: ({ children, className }: Props) => (
    <div
      className={cn(
        'flex flex-col-reverse gap-2 border-t pt-4 sm:flex-row sm:justify-end',
        className
      )}
    >
      {children}
    </div>
  ),
  Content: ({ children, className }: Props) => (
    <section
      className={cn(
        'space-y-4 rounded-xl border border-border/60 bg-card p-5 shadow-card md:p-6',
        className?.replace(/max-h-\S+|overflow-y-auto|sm:max-w-\S+/g, '')
      )}
    >
      {children}
    </section>
  ),
};

const dialog = {
  Title: DialogTitle,
  Header: DialogHeader,
  Footer: DialogFooter,
  Content: DialogContent,
  Description: DialogDescription,
  Root: ({ open, children, onOpenChange }: RootProps) => (
    <Dialog open={open} onOpenChange={onOpenChange}>
      {children}
    </Dialog>
  ),
};

export const surface = (asPage?: boolean) => (asPage ? page : dialog);

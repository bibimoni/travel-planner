'use client';

import { Button } from '@/shared/components/ui/button';
import {
  AlertDialog,
  AlertDialogTitle,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogContent,
  AlertDialogDescription,
} from '@/shared/components/ui/alert-dialog';

type ConfirmDialogProps = {
  open: boolean;
  title: string;
  pending?: boolean;
  confirmLabel: string;
  cancelLabel?: string;
  destructive?: boolean;
  onConfirm: () => void;
  /** There is a reason not to go on, shown in the body. */
  confirmDisabled?: boolean;
  children?: React.ReactNode;
  onOpenChange: (open: boolean) => void;
};

export function ConfirmDialog({
  open,
  title,
  pending,
  children,
  onConfirm,
  destructive,
  onOpenChange,
  confirmLabel,
  confirmDisabled,
  cancelLabel = 'Hủy',
}: ConfirmDialogProps) {
  return (
    <AlertDialog open={open} onOpenChange={onOpenChange}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{title}</AlertDialogTitle>
          {children && (
            <AlertDialogDescription asChild>
              <div className='space-y-2 text-[15px] text-muted-foreground'>
                {children}
              </div>
            </AlertDialogDescription>
          )}
        </AlertDialogHeader>
        <AlertDialogFooter>
          <Button
            variant='outline'
            disabled={pending}
            onClick={() => onOpenChange(false)}
          >
            {cancelLabel}
          </Button>
          <Button
            onClick={onConfirm}
            disabled={pending || confirmDisabled}
            variant={destructive ? 'destructive' : 'default'}
          >
            {confirmLabel}
          </Button>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}

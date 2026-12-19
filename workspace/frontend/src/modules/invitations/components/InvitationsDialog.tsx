'use client';

import {
  Dialog,
  DialogTitle,
  DialogHeader,
  DialogContent,
  DialogDescription,
} from '@/shared/components/ui/dialog';

import { InvitationList } from './MyInvitations';

export function InvitationsDialog({
  open,
  onClose,
}: {
  open: boolean;
  onClose: () => void;
}) {
  return (
    <Dialog open={open} onOpenChange={next => !next && onClose()}>
      <DialogContent className='max-h-[85dvh] grid-cols-[minmax(0,1fr)] overflow-y-auto sm:max-w-md'>
        <DialogHeader>
          <DialogTitle>Lời mời tham gia chuyến đi</DialogTitle>
          <DialogDescription>
            Bạn chỉ trở thành thành viên khi chấp nhận lời mời.
          </DialogDescription>
        </DialogHeader>
        {open && <InvitationList compact />}
      </DialogContent>
    </Dialog>
  );
}

'use client';

import type { GroupRole } from '@/shared/types/domain';
import type { TripMember } from '@/modules/trips/types';

import { useState } from 'react';

import { cn } from '@/shared/lib/utils';
import { Button } from '@/shared/components/ui/button';
import {
  Dialog,
  DialogTitle,
  DialogHeader,
  DialogContent,
  DialogDescription,
} from '@/shared/components/ui/dialog';

const ROLES: { can: string; label: string; value: GroupRole }[] = [
  {
    value: 'leader',
    label: 'Trưởng nhóm',
    can: 'Mọi quyền của Phó nhóm, thêm đổi vai trò, chốt phương án và lưu trữ chuyến đi',
  },
  {
    value: 'deputy',
    label: 'Phó nhóm',
    can: 'Mời người, loại thành viên, sửa thông tin chuyến đi, đóng bình chọn',
  },
  {
    value: 'member',
    label: 'Thành viên',
    can: 'Nhắn tin, khai báo yêu cầu, bỏ phiếu',
  },
];

/** UC-03-0005: the leader picks a member, then the new role. */
export function RoleDialog({
  only,
  error,
  members,
  initial,
  pending,
  onClose,
  onConfirm,
}: {
  pending: boolean;
  /** An ended trip allows only handing over leadership. */
  only?: GroupRole;
  initial: TripMember;
  onClose: () => void;
  error: null | string;
  members: TripMember[];
  onConfirm: (member: TripMember, role: GroupRole) => void;
}) {
  const [id, setId] = useState(initial.user.id);
  const member = members.find(m => m.user.id === id) ?? initial;
  const [picked, setPicked] = useState<null | GroupRole>(null);
  const role = picked ?? member.role;

  return (
    <Dialog open onOpenChange={open => !open && onClose()}>
      <DialogContent className='max-h-[92dvh] grid-cols-[minmax(0,1fr)] overflow-y-auto sm:max-w-md'>
        <DialogHeader>
          <DialogTitle>Đổi vai trò</DialogTitle>
          <DialogDescription>
            Chọn vai trò mới cho {member.user.fullName} trong chuyến đi này.
          </DialogDescription>
        </DialogHeader>
        <label className='block text-sm font-semibold'>
          Thành viên
          <select
            value={id}
            className='mt-1 h-11 w-full rounded-md border border-input bg-card px-3 font-normal'
            onChange={e => {
              setId(e.target.value);
              setPicked(null);
            }}
          >
            {members.map(m => (
              <option key={m.user.id} value={m.user.id}>
                {m.user.fullName} · {ROLES.find(r => r.value === m.role)!.label}
              </option>
            ))}
          </select>
        </label>
        <div role='radiogroup' aria-label='Vai trò' className='space-y-2'>
          {ROLES.filter(r => !only || r.value === only).map(r => (
            <button
              role='radio'
              type='button'
              key={r.value}
              aria-checked={role === r.value}
              onClick={() => setPicked(r.value)}
              className={cn(
                'block w-full rounded-lg border p-3 text-left',
                role === r.value
                  ? 'border-primary bg-primary-tint-soft'
                  : 'hover:border-input'
              )}
            >
              <span className='block font-bold'>{r.label}</span>
              <span className='block text-sm text-muted-foreground'>
                {r.can}
              </span>
            </button>
          ))}
        </div>
        {role === 'leader' && (
          <p className='text-sm text-warning-text'>
            Hai người đổi vai trò: bạn sẽ là{' '}
            {ROLES.find(r => r.value === member.role)!.label}.
          </p>
        )}
        {error && <p className='text-sm text-destructive-text'>{error}</p>}
        <Button
          size='lg'
          onClick={() => onConfirm(member, role)}
          disabled={pending || role === member.role}
        >
          Xác nhận đổi vai trò
        </Button>
      </DialogContent>
    </Dialog>
  );
}

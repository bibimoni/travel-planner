'use client';

import type { CreatePollInput } from '@/modules/chat/types';

import { useState } from 'react';

import { XIcon, PlusIcon } from 'lucide-react';

import { ApiError } from '@/shared/lib/api';
import { Input } from '@/shared/components/ui/input';
import { Button } from '@/shared/components/ui/button';
import { Switch } from '@/shared/components/ui/switch';
import { FormAlert } from '@/shared/components/FormAlert';
import { useCreatePoll } from '@/modules/chat/services/chat.query';
import {
  Dialog,
  DialogTitle,
  DialogFooter,
  DialogHeader,
  DialogContent,
  DialogDescription,
} from '@/shared/components/ui/dialog';

const CLOSE_OPTIONS: { label: string; value: CreatePollInput['closeAfter'] }[] =
  [
    { value: 'never', label: 'Không tự đóng' },
    { value: 'tonight', label: '22:00 tối nay' },
    { value: '24h', label: 'Sau 24 giờ' },
  ];

/** UC-05-0011 (frame ws-poll): question, at least two options, multiple answers, auto close. */
export function CreatePollDialog({
  open,
  tripId,
  tripName,
  onOpenChange,
}: {
  open: boolean;
  tripId: string;
  tripName: string;
  onOpenChange: (open: boolean) => void;
}) {
  const create = useCreatePoll(tripId);
  const [question, setQuestion] = useState('');
  const [options, setOptions] = useState(['', '']);
  const [multiple, setMultiple] = useState(false);
  const [closeAfter, setCloseAfter] =
    useState<CreatePollInput['closeAfter']>('never');
  const [error, setError] = useState<null | string>(null);

  const reset = () => {
    setQuestion('');
    setOptions(['', '']);
    setMultiple(false);
    setCloseAfter('never');
    setError(null);
  };

  const submit = () => {
    const filled = options.map(o => o.trim()).filter(Boolean);
    if (!question.trim()) return setError('Nhập câu hỏi cho bình chọn.');
    if (filled.length < 2)
      return setError('Bình chọn cần ít nhất hai lựa chọn.');
    if (new Set(filled.map(o => o.toLowerCase())).size !== filled.length)
      return setError('Các lựa chọn không được trùng nhau.');
    create.mutate(
      { question, multiple, closeAfter, options: filled },
      {
        onError: e => setError(ApiError.from(e).message),
        onSuccess: () => {
          reset();
          onOpenChange(false);
        },
      }
    );
  };

  return (
    <Dialog
      open={open}
      onOpenChange={o => {
        onOpenChange(o);
        if (!o) reset();
      }}
    >
      <DialogContent className='max-h-[92dvh] overflow-y-auto sm:max-w-lg'>
        <DialogHeader>
          <DialogTitle>Tạo bình chọn</DialogTitle>
          <DialogDescription>
            Đăng vào hội thoại của {tripName}
          </DialogDescription>
        </DialogHeader>

        <div className='space-y-4'>
          <label className='block'>
            <span className='mb-1.5 block text-sm font-semibold'>Câu hỏi</span>
            <Input
              autoFocus
              maxLength={200}
              value={question}
              placeholder='Sáng chủ nhật đi đâu trước?'
              onChange={e => setQuestion(e.target.value)}
            />
          </label>
          <fieldset>
            <legend className='mb-1.5 text-sm font-semibold'>Lựa chọn</legend>
            <ul className='space-y-2'>
              {options.map((o, i) => (
                <li key={i} className='flex gap-2'>
                  <Input
                    value={o}
                    maxLength={80}
                    aria-label={`Lựa chọn ${i + 1}`}
                    placeholder={`Lựa chọn ${i + 1}`}
                    onChange={e =>
                      setOptions(
                        options.map((x, j) => (j === i ? e.target.value : x))
                      )
                    }
                  />
                  {options.length > 2 && (
                    <Button
                      size='icon'
                      variant='ghost'
                      aria-label={`Xóa lựa chọn ${i + 1}`}
                      onClick={() =>
                        setOptions(options.filter((_, j) => j !== i))
                      }
                    >
                      <XIcon />
                    </Button>
                  )}
                </li>
              ))}
            </ul>
            {options.length < 8 && (
              <button
                type='button'
                onClick={() => setOptions([...options, ''])}
                className='mt-2 flex items-center gap-1 text-sm font-bold text-primary hover:underline'
              >
                <PlusIcon className='size-4' /> Thêm lựa chọn
              </button>
            )}
          </fieldset>
          <label className='flex items-center gap-3'>
            <Switch checked={multiple} onCheckedChange={setMultiple} />
            <span>
              <span className='block text-sm font-semibold'>
                Cho chọn nhiều đáp án
              </span>
              <span className='text-xs text-muted-foreground'>
                Không đổi được nữa khi đã có người bỏ phiếu.
              </span>
            </span>
          </label>
          <fieldset>
            <legend className='mb-1.5 text-sm font-semibold'>
              Tự đóng bình chọn
            </legend>
            <div className='flex flex-wrap gap-2'>
              {CLOSE_OPTIONS.map(o => (
                <button
                  key={o.value}
                  type='button'
                  aria-pressed={closeAfter === o.value}
                  onClick={() => setCloseAfter(o.value)}
                  className={`rounded-full border px-3.5 py-1.5 text-sm font-medium transition-colors ${closeAfter === o.value ? 'border-primary bg-primary text-primary-foreground' : 'border-input bg-card hover:border-primary'}`}
                >
                  {o.label}
                </button>
              ))}
            </div>
          </fieldset>
          <p className='text-[13px] text-muted-foreground'>
            Bình chọn để tham khảo, Trưởng nhóm giữ quyết định cuối.
          </p>
          {error && <FormAlert>{error}</FormAlert>}
        </div>

        <DialogFooter>
          <Button variant='outline' onClick={() => onOpenChange(false)}>
            Hủy
          </Button>
          <Button onClick={submit} disabled={create.isPending}>
            {create.isPending ? 'Đang đăng…' : 'Đăng bình chọn'}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

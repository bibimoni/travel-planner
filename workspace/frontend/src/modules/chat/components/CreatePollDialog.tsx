'use client';

import { useState } from 'react';

import { XIcon, PlusIcon } from 'lucide-react';

import { ApiError } from '@/shared/lib/api';
import { Input } from '@/shared/components/ui/input';
import { Button } from '@/shared/components/ui/button';
import { Switch } from '@/shared/components/ui/switch';
import { FormAlert } from '@/shared/components/FormAlert';
import { useTrip } from '@/modules/trips/services/trips.query';
import { useCreatePoll } from '@/modules/chat/services/chat.query';
import {
  Dialog,
  DialogTitle,
  DialogFooter,
  DialogHeader,
  DialogContent,
  DialogDescription,
} from '@/shared/components/ui/dialog';

const pad = (n: number) => String(n).padStart(2, '0');
/** Local "YYYY-MM-DD" and "HH:mm" for the native date / time inputs. */
const toLocal = (d: Date) => ({
  time: `${pad(d.getHours())}:${pad(d.getMinutes())}`,
  date: `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`,
});
const at = (daysFromNow: number, h: number, m = 0) => {
  const d = new Date();
  d.setDate(d.getDate() + daysFromNow);
  d.setHours(h, m, 0, 0);
  return d;
};

/** Shortcuts that only fill the date and time fields. */
const quickTimes = (startDate?: null | string) => {
  const inOneHour = new Date(Date.now() + 3_600_000);
  inOneHour.setMinutes(Math.ceil(inOneHour.getMinutes() / 15) * 15, 0, 0);
  const list = [
    { value: inOneHour, label: 'Sau 1 giờ' },
    { value: at(0, 22), label: '22:00 tối nay' },
    { value: at(1, 9), label: '9:00 sáng mai' },
  ];
  // Evening before the trip starts, when that is still ahead.
  if (startDate) {
    const eve = new Date(`${startDate}T21:00:00`);
    eve.setDate(eve.getDate() - 1);
    if (eve.getTime() > Date.now() + 3_600_000)
      list.push({ value: eve, label: 'Tối trước ngày đi' });
  }
  return list.filter(q => q.value.getTime() > Date.now() + 5 * 60_000);
};

/** UC-05-0011 (frame ws-poll): question, at least two options, multiple answers, and an optional closing date and time (UC-05-0012 1.1). */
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
  const trip = useTrip(tripId);
  const [question, setQuestion] = useState('');
  const [options, setOptions] = useState(['', '']);
  const [multiple, setMultiple] = useState(false);
  const [autoClose, setAutoClose] = useState(false);
  const [closeDate, setCloseDate] = useState('');
  const [closeTime, setCloseTime] = useState('');
  const [error, setError] = useState<null | string>(null);

  const reset = () => {
    setQuestion('');
    setOptions(['', '']);
    setMultiple(false);
    setAutoClose(false);
    setCloseDate('');
    setCloseTime('');
    setError(null);
  };

  const submit = () => {
    const filled = options.map(o => o.trim()).filter(Boolean);
    if (!question.trim()) return setError('Nhập câu hỏi cho bình chọn.');
    if (filled.length < 2)
      return setError('Bình chọn cần ít nhất hai lựa chọn.');
    if (new Set(filled.map(o => o.toLowerCase())).size !== filled.length)
      return setError('Các lựa chọn không được trùng nhau.');
    let closesAt: null | string = null;
    if (autoClose) {
      if (!closeDate || !closeTime)
        return setError('Chọn ngày và giờ tự đóng bình chọn.');
      const when = new Date(`${closeDate}T${closeTime}:00`);
      if (when.getTime() < Date.now() + 5 * 60_000)
        return setError('Thời điểm tự đóng phải sau hiện tại ít nhất 5 phút.');
      closesAt = when.toISOString();
    }
    create.mutate(
      { question, multiple, closesAt, options: filled },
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
          <div className='space-y-2.5'>
            <label className='flex cursor-pointer items-start gap-3'>
              <Switch
                className='mt-0.5'
                checked={autoClose}
                onCheckedChange={on => {
                  setAutoClose(on);
                  // Default: same time tomorrow, rounded to the hour.
                  if (on && !closeDate) {
                    const d = new Date(Date.now() + 86_400_000);
                    d.setMinutes(0, 0, 0);
                    const v = toLocal(d);
                    setCloseDate(v.date);
                    setCloseTime(v.time);
                  }
                }}
              />
              <span className='flex flex-col'>
                <span className='text-sm font-semibold'>Tự đóng bình chọn</span>
                <span className='text-xs text-muted-foreground'>
                  {autoClose
                    ? 'Bình chọn đóng và đăng kết quả vào đúng thời điểm này.'
                    : 'Tắt: bình chọn mở cho tới khi bạn hoặc Phó nhóm đóng.'}
                </span>
              </span>
            </label>
            {autoClose && (
              <div className='space-y-2 pl-12'>
                <div className='grid grid-cols-[1fr_120px] gap-2'>
                  <Input
                    type='date'
                    value={closeDate}
                    aria-label='Ngày tự đóng'
                    min={toLocal(new Date()).date}
                    onChange={e => setCloseDate(e.target.value)}
                  />
                  <Input
                    step={300}
                    type='time'
                    value={closeTime}
                    aria-label='Giờ tự đóng'
                    onChange={e => setCloseTime(e.target.value)}
                  />
                </div>
                <div className='flex flex-wrap gap-1.5'>
                  {quickTimes(trip.data?.startDate).map(q => {
                    const v = toLocal(q.value);
                    const on = v.date === closeDate && v.time === closeTime;
                    return (
                      <button
                        key={q.label}
                        type='button'
                        aria-pressed={on}
                        onClick={() => {
                          setCloseDate(v.date);
                          setCloseTime(v.time);
                        }}
                        className={`rounded-full border px-3 py-1 text-xs font-medium transition-colors ${on ? 'border-primary bg-primary-tint-soft text-primary' : 'border-input bg-card hover:border-primary'}`}
                      >
                        {q.label}
                      </button>
                    );
                  })}
                </div>
              </div>
            )}
          </div>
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

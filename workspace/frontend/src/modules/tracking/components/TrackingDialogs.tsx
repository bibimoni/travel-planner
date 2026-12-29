'use client';

import type { ItineraryDay, ItineraryStop } from '@/modules/plans/types';
import type {
  TrackingSettings,
  AdjustmentReason,
  AlternativesResult,
} from '@/modules/tracking/types';

import { useRef, useState, useEffect, useSyncExternalStore } from 'react';

import { toast } from 'sonner';
import {
  LockIcon,
  ClockIcon,
  CoffeeIcon,
  Share2Icon,
  Loader2Icon,
  DownloadIcon,
  CloudRainIcon,
  DoorClosedIcon,
  CircleCheckIcon,
  MessageCircleIcon,
  TriangleAlertIcon,
} from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ApiError } from '@/shared/lib/api';
import { Button } from '@/shared/components/ui/button';
import { Switch } from '@/shared/components/ui/switch';
import { LegalLink } from '@/shared/components/LegalLink';
import { FormAlert } from '@/shared/components/FormAlert';
import { Textarea } from '@/shared/components/ui/textarea';
import { DEFAULT_TRACKING } from '@/modules/tracking/types';
import { ConfirmDialog } from '@/shared/components/ConfirmDialog';
import { diffStops, REASON_LABEL } from '@/modules/tracking/stopDiff';
import {
  Dialog,
  DialogTitle,
  DialogHeader,
  DialogContent,
  DialogDescription,
} from '@/shared/components/ui/dialog';
import {
  useEndTrip,
  trackingApi,
  useAlternatives,
  useSaveTracking,
  useProposeAdjustment,
} from '@/modules/tracking/services/tracking.query';

import { ChangeList } from './ChangeList';

/** Device location permission, as far as the browser tells (UC-08-0002 step 2). */
type Permission = 'denied' | 'prompt' | 'granted' | 'unsupported';
const permissionStore = (() => {
  let state: Permission = 'prompt';
  const listeners = new Set<() => void>();
  let started = false;
  const start = () => {
    if (started || typeof navigator === 'undefined') return;
    started = true;
    if (!navigator.permissions)
      return void (state = navigator.geolocation ? 'prompt' : 'unsupported');
    navigator.permissions.query({ name: 'geolocation' }).then(s => {
      const set = () => {
        state = s.state as Permission;
        listeners.forEach(l => l());
      };
      set();
      s.onchange = set;
    });
  };
  return {
    get: () => state,
    subscribe: (l: () => void) => {
      start();
      listeners.add(l);
      return () => listeners.delete(l);
    },
  };
})();
export const useLocationPermission = () =>
  useSyncExternalStore(
    permissionStore.subscribe,
    permissionStore.get,
    () => 'prompt' as Permission
  );

const PERMISSION_LABEL: Record<Permission, string> = {
  granted: 'Đã cho phép vị trí',
  prompt: 'Chưa cấp quyền vị trí',
  unsupported: 'Thiết bị không hỗ trợ vị trí',
  denied: 'Đã chặn quyền vị trí trong trình duyệt',
};

const requestLocation = () =>
  new Promise<boolean>(resolve => {
    if (!navigator.geolocation) return resolve(false);
    navigator.geolocation.getCurrentPosition(
      () => resolve(true),
      () => resolve(false),
      { timeout: 10_000 }
    );
  });

function Segmented<T extends number>({
  unit,
  label,
  value,
  options,
  onChange,
}: {
  value: T;
  unit: string;
  label: string;
  options: readonly T[];
  onChange: (v: T) => void;
}) {
  return (
    <fieldset className='border-t pt-4'>
      <legend className='mb-2 font-bold'>{label}</legend>
      <div className='grid grid-cols-3 gap-2'>
        {options.map(o => (
          <button
            key={o}
            type='button'
            aria-pressed={o === value}
            onClick={() => onChange(o)}
            className={cn(
              'h-11 rounded-md border text-sm font-semibold transition',
              o === value
                ? 'border-primary bg-primary-tint-soft text-primary'
                : 'border-input bg-card hover:bg-secondary'
            )}
          >
            {o} {unit}
          </button>
        ))}
      </div>
    </fieldset>
  );
}

type SettingsProps = {
  open: boolean;
  tripId: string;
  canEnd: boolean;
  onEnd: () => void;
  onExport: () => void;
  settings: TrackingSettings;
  onOpenChange: (o: boolean) => void;
};

/** "Theo dõi chuyến đi" (UC-08-0002, frame on-settings). Saved for this user only. */
export function TrackingSettingsDialog({
  open,
  onEnd,
  tripId,
  canEnd,
  settings,
  onExport,
  onOpenChange,
}: SettingsProps) {
  const save = useSaveTracking(tripId);
  const permission = useLocationPermission();
  const [confirmReset, setConfirmReset] = useState(false);
  const [note, setNote] = useState<null | string>(null);

  const update = (patch: Partial<TrackingSettings>) =>
    save.mutate(
      { ...settings, ...patch },
      { onError: e => toast.error(ApiError.from(e).message) }
    );

  const toggleGps = async (on: boolean) => {
    setNote(null);
    if (!on) return update({ gps: false });
    // 3.1: ask the device first; 3.2: refused → keep GPS off and say so.
    const granted = permission === 'granted' || (await requestLocation());
    if (granted) return update({ gps: true });
    update({ gps: false });
    setNote(
      'Bạn chưa cho phép vị trí nên GPS vẫn tắt. Tiến độ sẽ chỉ tính theo thời gian.'
    );
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className='max-h-[92dvh] overflow-y-auto sm:max-w-md'>
        <DialogHeader>
          <DialogTitle>Theo dõi chuyến đi</DialogTitle>
          <DialogDescription>
            Cấu hình chỉ áp dụng cho bạn, từ lần theo dõi tiếp theo.
          </DialogDescription>
        </DialogHeader>
        <div className='space-y-4'>
          <label className='flex items-start justify-between gap-4'>
            <span>
              <span className='block font-bold'>Dùng GPS của máy</span>
              <span className='block text-sm text-muted-foreground'>
                Để biết bạn sớm hay muộn so với lịch
              </span>
              <span
                className={cn(
                  'mt-1 block text-xs font-semibold',
                  permission === 'granted'
                    ? 'text-[#15803D]'
                    : 'text-warning-text'
                )}
              >
                {PERMISSION_LABEL[permission]}
              </span>
            </span>
            <Switch
              checked={settings.gps}
              disabled={save.isPending}
              onCheckedChange={toggleGps}
              aria-label='Dùng GPS của máy'
            />
          </label>
          {note && <FormAlert tone='info'>{note}</FormAlert>}
          <label className='flex items-start justify-between gap-4 border-t pt-4'>
            <span>
              <span className='block font-bold'>Gợi ý khi lệch lịch</span>
              <span className='block text-sm text-muted-foreground'>
                Hỏi bạn có muốn đổi điểm khi trễ quá 20 phút
              </span>
            </span>
            <Switch
              checked={settings.hints}
              disabled={save.isPending}
              aria-label='Gợi ý khi lệch lịch'
              onCheckedChange={v => update({ hints: v })}
            />
          </label>
          <Segmented
            unit='m'
            value={settings.radiusM}
            options={[50, 100, 300] as const}
            label='Coi là đã đến khi cách điểm'
            onChange={v => update({ radiusM: v })}
          />
          <Segmented
            unit='phút'
            value={settings.remindMinutes}
            options={[10, 15, 30] as const}
            label='Nhắc trước giờ xuất phát'
            onChange={v => update({ remindMinutes: v })}
          />
          <p className='flex items-start gap-2 border-t pt-4 text-sm text-muted-foreground'>
            <LockIcon className='mt-0.5 size-4 shrink-0 text-private' />
            <span>
              HarmoTrek dùng vị trí để tính bạn đang sớm hay muộn so với lịch và
              không chia sẻ vị trí với ai trong nhóm. Tìm hiểu thêm trong{' '}
              <LegalLink doc='privacy' section='ai-thay-gi' />.
            </span>
          </p>
          <div className='space-y-2'>
            <Button variant='outline' className='w-full' onClick={onExport}>
              Xuất và chia sẻ lịch trình
            </Button>
            <button
              type='button'
              onClick={() => setConfirmReset(true)}
              className='w-full py-1 text-sm font-semibold text-muted-foreground hover:underline'
            >
              Dùng lại cấu hình mặc định
            </button>
            {canEnd && (
              <Button
                variant='ghost'
                onClick={onEnd}
                className='w-full text-destructive-text'
              >
                Kết thúc chuyến đi
              </Button>
            )}
          </div>
        </div>
        <ConfirmDialog
          open={confirmReset}
          confirmLabel='Đặt lại'
          pending={save.isPending}
          onOpenChange={setConfirmReset}
          title='Dùng lại cấu hình mặc định?'
          onConfirm={() =>
            save.mutate(DEFAULT_TRACKING, {
              onSettled: () => setConfirmReset(false),
              onError: e => toast.error(ApiError.from(e).message),
            })
          }
        >
          <p>GPS tắt, gợi ý bật, bán kính 100 m, nhắc trước 15 phút.</p>
        </ConfirmDialog>
      </DialogContent>
    </Dialog>
  );
}

const REASONS = [
  ['late', ClockIcon],
  ['closed', DoorClosedIcon],
  ['weather', CloudRainIcon],
  ['tired', CoffeeIcon],
  ['other', MessageCircleIcon],
] as const;
const STAGES = [
  'Xác định phần chặng còn lại',
  'Tìm địa điểm thay thế',
  'Kiểm tra giờ mở cửa và quãng đường',
];

type ReportProps = {
  open: boolean;
  tripId: string;
  planId: string;
  /** Trưởng nhóm can apply their own proposal right after sending it. */
  isLeader?: boolean;
  /** The Trưởng nhóm may ask for a change that fits the members left (UC-08-0003 1.2). */
  canRefit?: boolean;
  /** The lịch trình in force, to show what each alternative changes. */
  days?: ItineraryDay[];
  /** Prefilled: the event happening now (step 2). */
  currentStopId?: string;
  onOpenChange: (o: boolean) => void;
  /** Tells the page when the alternatives step opens or closes (its own URL). */
  onAltsChange?: (showing: boolean) => void;
  /** What can still change, with the day it is on. */
  stops: { label: string; stop: ItineraryStop }[];
};

/**
 * "Báo trễ, đổi kế hoạch" (UC-08-0003, frames on-report → on-alts → on-sent).
 * Alternatives are private until sent; the itinerary changes only when
 * Trưởng nhóm applies the proposal.
 */
export function ReportDialog({
  days,
  open,
  stops,
  planId,
  tripId,
  isLeader,
  onOpenChange,
  onAltsChange,
  currentStopId,
  canRefit = false,
}: ReportProps) {
  const alts = useAlternatives(tripId);
  const propose = useProposeAdjustment(tripId);
  const [step, setStepState] = useState<'alts' | 'form' | 'sent'>('form');
  const setStep = (s: 'alts' | 'form' | 'sent') => {
    setStepState(s);
    onAltsChange?.(s === 'alts');
  };
  const [reason, setReason] = useState<AdjustmentReason>('late');
  const [note, setNote] = useState('');
  const [stopPick, setStopPick] = useState<null | string>(null);
  // The lịch trình refreshes under the open form, so the choice is looked up each time.
  const { stop } =
    stops.find(s => s.stop.id === stopPick) ??
    stops.find(s => s.stop.id === currentStopId) ??
    stops[0] ??
    {};
  const [result, setResult] = useState<null | AlternativesResult>(null);
  const [picked, setPicked] = useState<null | string>(null);
  const [error, setError] = useState<null | string>(null);
  const [stage, setStage] = useState(0);
  const cancelled = useRef(false);

  useEffect(() => {
    if (!alts.isPending) return;
    const t = setInterval(
      () => setStage(s => Math.min(s + 1, STAGES.length - 1)),
      600
    );
    return () => clearInterval(t);
  }, [alts.isPending]);

  const reset = () => {
    setStep('form');
    setResult(null);
    setPicked(null);
    setError(null);
    setNote('');
    setStage(0);
    setStopPick(null);
  };
  const close = (o: boolean) => {
    if (!o) {
      cancelled.current = true;
      reset();
    }
    onOpenChange(o);
  };

  const find = (stop?: ItineraryStop) => {
    const why = stop ? reason : 'other';
    setReason(why);
    cancelled.current = false;
    setError(null);
    setStage(0);
    alts.mutate(
      { stop, planId, reason: why, note: note.trim() || undefined },
      {
        onError: e => !cancelled.current && setError(ApiError.from(e).message),
        onSuccess: r => {
          if (cancelled.current) return;
          if (!r.items.length)
            return setError(
              r.explanation ?? 'Không lập được phương án điều chỉnh.'
            );
          setResult(r);
          setPicked(r.items[0]!.id);
          setStep('alts');
        },
      }
    );
  };

  const send = () => {
    const alternative = result?.items.find(a => a.id === picked);
    if (!alternative) return;
    setError(null);
    propose.mutate(
      { reason, alternative, note: note.trim() || undefined },
      {
        onSuccess: () => setStep('sent'),
        onError: e => {
          const err = ApiError.from(e);
          setError(`${err.message} Đề xuất chưa tới được nhóm.`);
          // The choices were worked out on a lịch trình that is no longer the one in force.
          if (err.is('ITINERARY_CHANGED') || err.is('ADJUSTMENT_INVALID'))
            setStep('form');
        },
      }
    );
  };

  const chosen = result?.items.find(a => a.id === picked);
  const day = chosen?.choice && days?.[chosen.choice.day - 1];
  const diff =
    day && chosen.stops ? diffStops(day.stops, chosen.stops) : undefined;
  // Without a comparison, the title often already says it all.
  const words = chosen?.changes.filter(c => c.text !== chosen.title) ?? [];
  const preview =
    diff || words.length ? <ChangeList diff={diff} changes={words} /> : null;

  return (
    <Dialog open={open} onOpenChange={close}>
      <DialogContent className='max-h-[92dvh] overflow-y-auto sm:max-w-lg'>
        {step === 'form' && (
          <>
            <DialogHeader>
              <DialogTitle>Báo trễ, đổi kế hoạch</DialogTitle>
              <DialogDescription>
                HarmoTrek tìm phương án cho phần còn lại của chuyến đi. Chỉ bạn
                thấy các lựa chọn cho tới khi gửi.
              </DialogDescription>
            </DialogHeader>
            {alts.isPending ? (
              <div role='status' className='space-y-3 py-4'>
                <p className='flex items-center gap-2 font-semibold'>
                  <Loader2Icon className='size-4 animate-spin text-primary' />{' '}
                  {STAGES[stage]}…
                </p>
                <p className='text-xs text-muted-foreground'>
                  Lịch trình đang áp dụng không thay đổi.
                </p>
                <Button
                  variant='outline'
                  onClick={() => {
                    cancelled.current = true;
                    alts.reset();
                  }}
                >
                  Hủy
                </Button>
              </div>
            ) : (
              <div className='space-y-4'>
                <fieldset>
                  <legend className='mb-2 text-sm font-bold'>
                    Chuyện gì xảy ra?
                  </legend>
                  <div className='grid grid-cols-2 gap-2'>
                    {REASONS.map(([v, Icon]) => (
                      <button
                        key={v}
                        type='button'
                        aria-pressed={reason === v}
                        onClick={() => setReason(v)}
                        className={cn(
                          'flex min-h-12 items-center gap-2.5 rounded-lg border px-3 py-2 text-left text-sm font-semibold transition-colors last:col-span-2',
                          reason === v
                            ? 'border-primary bg-primary-tint-soft text-primary ring-1 ring-primary'
                            : 'border-input bg-card hover:bg-secondary'
                        )}
                      >
                        <Icon aria-hidden className='size-5 shrink-0' />
                        {REASON_LABEL[v]}
                      </button>
                    ))}
                  </div>
                </fieldset>
                <label className='block'>
                  <span className='mb-1.5 block text-sm font-bold'>
                    Bạn muốn đổi từ điểm nào?
                  </span>
                  <select
                    value={stop?.id ?? ''}
                    disabled={!stops.length}
                    onChange={e => setStopPick(e.target.value)}
                    className='h-11 w-full rounded-md border border-input bg-card px-3 text-sm'
                  >
                    {stops.map(s => (
                      <option key={s.stop.id} value={s.stop.id}>
                        {s.label}
                      </option>
                    ))}
                  </select>
                  {!stops.length && (
                    <span className='mt-1.5 block text-sm text-muted-foreground'>
                      Không còn điểm nào phía trước để điều chỉnh.
                    </span>
                  )}
                </label>
                <label className='block'>
                  <span className='mb-1.5 block text-sm font-bold'>
                    Ghi chú riêng{' '}
                    <span className='font-normal text-muted-foreground'>
                      (không bắt buộc)
                    </span>
                  </span>
                  <Textarea
                    rows={2}
                    value={note}
                    maxLength={300}
                    onChange={e => setNote(e.target.value)}
                    placeholder='Ví dụ: muốn vào chỗ có mái che'
                  />
                  <span className='mt-1 block text-xs text-muted-foreground'>
                    Chỉ bạn và Trưởng nhóm đọc được, không đăng vào hội thoại.
                  </span>
                </label>
                {error && <FormAlert>{error}</FormAlert>}
                <Button
                  size='lg'
                  disabled={!stop}
                  className='w-full'
                  onClick={() => find(stop)}
                >
                  Tìm phương án thay thế
                </Button>
                {canRefit && (
                  <Button
                    variant='outline'
                    className='w-full'
                    onClick={() => find()}
                  >
                    Có người rời nhóm: tìm thay đổi ít nhất
                  </Button>
                )}
              </div>
            )}
          </>
        )}

        {step === 'alts' && result && (
          <>
            <DialogHeader>
              <DialogTitle>Phương án thay thế</DialogTitle>
              <DialogDescription>
                {[
                  `${result.items.length} lựa chọn`,
                  result.scope,
                  'đã kiểm tra giờ mở cửa và thời gian di chuyển',
                ]
                  .filter(Boolean)
                  .join(' · ')}
              </DialogDescription>
            </DialogHeader>
            <p className='flex items-center gap-2 rounded-md bg-private-tint px-3 py-2 text-sm text-private'>
              <LockIcon aria-hidden className='size-4 shrink-0' />
              Chỉ mình bạn thấy các lựa chọn này.
            </p>
            <div
              role='radiogroup'
              className='space-y-2'
              aria-label='Phương án thay thế'
            >
              {result.items.map(a => (
                <button
                  key={a.id}
                  role='radio'
                  type='button'
                  aria-checked={picked === a.id}
                  onClick={() => setPicked(a.id)}
                  className={cn(
                    'flex w-full items-center gap-3 rounded-lg border-2 bg-card p-3 text-left',
                    picked === a.id
                      ? 'border-primary bg-primary-tint-soft'
                      : 'border-border'
                  )}
                >
                  {a.imageUrl && (
                    <span
                      style={{ backgroundImage: `url(${a.imageUrl})` }}
                      className='size-14 shrink-0 rounded-md bg-cover bg-center'
                    />
                  )}
                  <span className='min-w-0'>
                    <span className='block font-bold'>{a.title}</span>
                    <span className='block text-sm text-muted-foreground'>
                      {a.detail}
                    </span>
                    <span className='block text-sm font-bold text-primary'>
                      {a.delta}
                    </span>
                  </span>
                </button>
              ))}
            </div>
            {preview && (
              <section
                aria-live='polite'
                className='rounded-lg bg-secondary p-3'
              >
                <h3 className='mb-2 text-sm font-bold'>
                  Khác gì so với lịch hiện tại
                </h3>
                {preview}
              </section>
            )}
            {error && <FormAlert>{error}</FormAlert>}
            <Button
              size='lg'
              onClick={send}
              className='w-full'
              disabled={!picked || propose.isPending}
            >
              {propose.isPending ? 'Đang gửi…' : 'Gửi đề xuất cho nhóm'}
            </Button>
            <div className='flex items-center justify-between gap-3 text-sm text-muted-foreground'>
              <Button
                size='lg'
                variant='ghost'
                className='-ml-3 px-3'
                disabled={propose.isPending}
                onClick={() => setStep('form')}
              >
                Quay lại
              </Button>
              <span className='text-right'>
                Lịch trình chỉ đổi khi Trưởng nhóm bấm Áp dụng.
              </span>
            </div>
          </>
        )}

        {step === 'sent' && (
          <>
            <DialogHeader>
              {propose.data?.posted === false ? (
                <TriangleAlertIcon
                  aria-hidden
                  className='mx-auto size-10 text-warning-text sm:mx-0'
                />
              ) : (
                <CircleCheckIcon
                  aria-hidden
                  className='mx-auto size-10 text-primary sm:mx-0'
                />
              )}
              <DialogTitle>
                {propose.data?.posted === false
                  ? 'Đã lưu đề xuất, hội thoại chưa nhận được'
                  : 'Đã gửi đề xuất cho nhóm'}
              </DialogTitle>
              <DialogDescription>
                {propose.data?.posted === false
                  ? 'Chưa đăng được tin nhắn hệ thống. Bấm “Đăng lại” ở đề xuất trên màn hình theo dõi.'
                  : 'Tin nhắn hệ thống tóm tắt đề xuất đã được đăng vào hội thoại.'}{' '}
                {isLeader
                  ? 'Lịch trình giữ nguyên cho tới khi bạn áp dụng đề xuất ở màn hình theo dõi.'
                  : 'Lịch trình giữ nguyên cho tới khi Trưởng nhóm áp dụng.'}
              </DialogDescription>
            </DialogHeader>
            <Button size='lg' onClick={() => close(false)}>
              Xong
            </Button>
          </>
        )}
      </DialogContent>
    </Dialog>
  );
}

/** UC-08-0005: download the iCalendar file or hand it to the device's share sheet. */
export function ExportDialog({
  open,
  tripId,
  tripName,
  onOpenChange,
}: {
  open: boolean;
  tripId: string;
  tripName: string;
  onOpenChange: (o: boolean) => void;
}) {
  const [busy, setBusy] = useState<null | 'share' | 'download'>(null);
  const [error, setError] = useState<null | string>(null);
  const fileName = `${tripName
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '')
    .replace(/đ/gi, 'd')
    .replace(/[^\w]+/g, '-')
    .toLowerCase()}.ics`;
  const canShare =
    typeof navigator !== 'undefined' &&
    !!navigator.canShare?.({
      files: [new File([''], 'x.ics', { type: 'text/calendar' })],
    });

  const run = async (mode: 'share' | 'download') => {
    setBusy(mode);
    setError(null);
    try {
      const text = await trackingApi.ics(tripId);
      const file = new File([text], fileName, { type: 'text/calendar' });
      if (mode === 'share') {
        await navigator.share({ files: [file], title: tripName });
      } else {
        const url = URL.createObjectURL(file);
        const a = Object.assign(document.createElement('a'), {
          href: url,
          download: fileName,
        });
        a.click();
        URL.revokeObjectURL(url);
        toast.success('Đã tải tệp lịch trình.');
      }
      onOpenChange(false);
    } catch (e) {
      if ((e as Error).name !== 'AbortError')
        setError('Chưa tạo được tệp lịch trình. Hãy thử lại.');
    } finally {
      setBusy(null);
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className='sm:max-w-md'>
        <DialogHeader>
          <DialogTitle>Xuất và chia sẻ lịch trình</DialogTitle>
          <DialogDescription>
            Tệp iCalendar (.ics) của lịch trình đang áp dụng, mở được bằng
            Google Calendar, Apple Calendar hay Outlook.
          </DialogDescription>
        </DialogHeader>
        <div className='grid gap-2'>
          <Button size='lg' disabled={!!busy} onClick={() => run('download')}>
            <DownloadIcon />{' '}
            {busy === 'download' ? 'Đang tạo tệp…' : 'Tải tệp về'}
          </Button>
          <Button
            size='lg'
            variant='outline'
            onClick={() => run('share')}
            disabled={!!busy || !canShare}
          >
            <Share2Icon /> Chia sẻ qua ứng dụng khác
          </Button>
          {!canShare && (
            <p className='text-xs text-muted-foreground'>
              Trình duyệt này chưa hỗ trợ chia sẻ tệp. Hãy tải tệp về rồi gửi.
            </p>
          )}
        </div>
        {error && <FormAlert>{error}</FormAlert>}
      </DialogContent>
    </Dialog>
  );
}

/** UC-08-0006: Trưởng nhóm ends the trip; members are notified, no confirmation needed. */
export function EndTripDialog({
  open,
  tripId,
  status,
  onEnded,
  onOpenChange,
}: {
  open: boolean;
  tripId: string;
  status: string;
  onEnded?: () => void;
  onOpenChange: (o: boolean) => void;
}) {
  const end = useEndTrip(tripId);
  const [error, setError] = useState<null | string>(null);
  return (
    <ConfirmDialog
      destructive
      open={open}
      pending={end.isPending}
      title='Kết thúc chuyến đi?'
      confirmLabel='Kết thúc chuyến đi'
      onOpenChange={o => {
        onOpenChange(o);
        if (!o) setError(null);
      }}
      onConfirm={() =>
        end.mutate(undefined, {
          onError: e => setError(ApiError.from(e).message),
          onSuccess: () => {
            toast.success(
              'Đã kết thúc chuyến đi. Cả nhóm nhận được thông báo.'
            );
            onOpenChange(false);
            onEnded?.();
          },
        })
      }
    >
      <p>
        {status === 'planning'
          ? 'Nhóm không đi nữa? Chuyến đi sẽ chuyển sang đã kết thúc và vào lịch sử.'
          : 'Theo dõi dừng cho mọi thành viên và các đề xuất đang chờ hết hiệu lực.'}
      </p>
      <p>
        Nhóm, hội thoại và lịch trình chuyển sang chỉ xem. Sổ chi tiêu vẫn mở để
        mọi người thanh toán.
      </p>
      {error && <FormAlert className='mt-2'>{error}</FormAlert>}
    </ConfirmDialog>
  );
}

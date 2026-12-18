'use client';

import { useQuery } from '@tanstack/react-query';
import { LockIcon, Loader2Icon } from 'lucide-react';

import { Label } from '@/shared/components/ui/label';
import { Button } from '@/shared/components/ui/button';
import { FormAlert } from '@/shared/components/FormAlert';
import { Textarea } from '@/shared/components/ui/textarea';
import { useMe } from '@/modules/auth/services/auth.query';
import { useTripMembers } from '@/modules/trips/services/trips.query';
import {
  fromWire,
  ginStatuses,
} from '@/modules/declarations/services/declarations.gin';
import {
  Dialog,
  DialogTitle,
  DialogFooter,
  DialogHeader,
  DialogContent,
  DialogDescription,
} from '@/shared/components/ui/dialog';

import { AskUserForm } from './AskUserForm';
import { AssistantMarkdown } from './AssistantMarkdown';
import { assistantApi } from '../services/assistant.api';
import { CurrentPlanParameters } from './CurrentPlanParameters';
import { type AssistantSuggestion } from './useAssistantSuggestion';

/** The server rejects more than this (plans.max_plan_count in the API config). */
const MAX_PLAN_COUNT = 3;

const defaultPrompt =
  'Gợi ý phương án lịch trình cho chuyến đi này dựa trên các khai báo đã xác nhận.';

export function AssistantSuggestDialog({
  run,
  tripId,
  onClose,
}: {
  tripId: string;
  onClose: () => void;
  run: AssistantSuggestion;
}) {
  const members = useTripMembers(tripId);
  const statuses = useQuery({
    queryFn: () => ginStatuses(tripId),
    queryKey: ['trips', tripId, 'declaration-statuses'],
  });
  const me = useMe();
  const params = useQuery({
    queryKey: ['trips', tripId, 'plan-parameters'],
    queryFn: () => assistantApi.planParameters(tripId),
  });

  const {
    busy,
    extra,
    stage,
    answer,
    cancel,
    failure,
    request,
    retryId,
    setExtra,
    planCount,
    requestId,
    cancelling,
    setPlanCount,
    pendingQuestion,
  } = run;

  // Send what the preview shows, so the assistant does not guess the dates.
  const days = params.data?.fields?.days?.value;
  const start = params.data?.fields?.startDate?.value;
  const period =
    days && start
      ? `Thời gian: ${days} ngày, bắt đầu ${start} (trừ khi điều kiện thêm bên dưới nói khác).`
      : '';

  // The work goes on in the background; the workspace shows its progress.
  const submit = (input: Parameters<AssistantSuggestion['start']>[0]) => {
    void run.start(input);
    onClose();
  };

  return (
    <Dialog open onOpenChange={open => !open && onClose()}>
      <DialogContent className='max-h-[92dvh] overflow-y-auto sm:max-w-xl'>
        <DialogHeader>
          <DialogTitle>Gợi ý phương án</DialogTitle>
          <DialogDescription className='flex items-center gap-1.5'>
            <LockIcon className='size-3.5' /> Yêu cầu riêng tư. Phương án bạn
            giữ sẽ hiện với cả nhóm.
          </DialogDescription>
        </DialogHeader>

        {params.data && !busy && !answer && !pendingQuestion && (
          <CurrentPlanParameters
            viewerId={me.data?.id}
            parameters={params.data}
            avatars={Object.fromEntries(
              (members.data ?? []).map(m => [
                m.user.id,
                m.user.avatarUrl ?? undefined,
              ])
            )}
            declarations={
              statuses.data &&
              Object.fromEntries(
                statuses.data.members.map(m => [
                  m.userId,
                  m.declaration && fromWire(m.declaration),
                ])
              )
            }
          />
        )}
        {busy && (
          <p
            role='status'
            className='flex items-center gap-2 text-sm font-semibold'
          >
            <Loader2Icon className='size-4 animate-spin text-primary' />
            {stage}
          </p>
        )}
        {answer && (
          <div className='text-sm'>
            <AssistantMarkdown text={answer} />
          </div>
        )}
        {failure && <FormAlert>{failure}</FormAlert>}
        {request && pendingQuestion && (
          <AskUserForm
            compact
            disabled={busy}
            request={request}
            key={pendingQuestion}
            onSubmit={(toolCallId, answers) =>
              submit({ answer: { answers, toolCallId } })
            }
          />
        )}
        {!busy && !pendingQuestion && (
          <fieldset className='flex items-center gap-2'>
            <legend className='mb-1.5 text-sm font-semibold'>
              Số phương án muốn nhận
            </legend>
            {Array.from({ length: MAX_PLAN_COUNT }, (_, i) => i + 1).map(n => (
              <Button
                key={n}
                size='sm'
                type='button'
                aria-pressed={n === planCount}
                onClick={() => setPlanCount(n)}
                variant={n === planCount ? 'default' : 'outline'}
              >
                {n}
              </Button>
            ))}
          </fieldset>
        )}
        {!busy && !pendingQuestion && (
          <div className='space-y-1.5'>
            <Label htmlFor='suggest-extra'>
              Thêm điều kiện cho lần này (không bắt buộc)
            </Label>
            <Textarea
              rows={3}
              value={extra}
              id='suggest-extra'
              onChange={event => setExtra(event.target.value)}
              placeholder='Ví dụ: đi 2 ngày quanh Hồ Gươm, ngân sách 1,5 triệu'
            />
          </div>
        )}
        <DialogFooter>
          {busy ? (
            <Button
              onClick={cancel}
              variant='outline'
              disabled={!requestId || cancelling}
            >
              {cancelling ? 'Đang hủy…' : 'Hủy yêu cầu'}
            </Button>
          ) : (
            <>
              <Button variant='outline' onClick={onClose}>
                Đóng
              </Button>
              {run.attention && (
                <Button
                  variant='outline'
                  onClick={() => {
                    run.reset();
                    if (pendingQuestion) onClose();
                  }}
                >
                  {pendingQuestion ? 'Huỷ gợi ý' : 'Bắt đầu lại'}
                </Button>
              )}
              {retryId && (
                <Button
                  variant='outline'
                  onClick={() => submit({ retryOf: retryId })}
                >
                  Thử lại
                </Button>
              )}
              {!pendingQuestion && (
                <Button
                  onClick={() =>
                    submit({
                      text: [
                        defaultPrompt,
                        period,
                        `Số phương án muốn nhận: ${planCount}.`,
                        extra.trim(),
                      ]
                        .filter(Boolean)
                        .join('\n'),
                    })
                  }
                >
                  {answer ? 'Gửi tiếp' : 'Gợi ý phương án'}
                </Button>
              )}
            </>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

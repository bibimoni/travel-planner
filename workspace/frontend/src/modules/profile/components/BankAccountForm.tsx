'use client';

import type { BankAccountInput } from '@/modules/profile/types';

import { useState } from 'react';
import { useForm, useWatch } from 'react-hook-form';

import Image from 'next/image';
import { toast } from 'sonner';
import { CheckIcon } from 'lucide-react';
import { zodResolver } from '@hookform/resolvers/zod';

import { buildVietQr } from '@/shared/lib/vietqr';
import { QrCode } from '@/shared/components/QrCode';
import { Input } from '@/shared/components/ui/input';
import { Button } from '@/shared/components/ui/button';
import { applyApiErrorsToForm } from '@/shared/lib/api';
import { LegalLink } from '@/shared/components/LegalLink';
import { FormAlert } from '@/shared/components/FormAlert';
import { Skeleton } from '@/shared/components/ui/skeleton';
import { Checkbox } from '@/shared/components/ui/checkbox';
import { useCurrentUser } from '@/modules/auth/services/auth.query';
import {
  toBankHolderName,
  bankAccountSchema,
} from '@/modules/profile/validators';
import {
  useBanks,
  useBankAccount,
  useSaveBankAccount,
} from '@/modules/profile/services/profile.query';
import {
  Select,
  SelectItem,
  SelectValue,
  SelectTrigger,
  SelectContent,
} from '@/shared/components/ui/select';
import {
  Form,
  FormItem,
  FormLabel,
  FormField,
  FormControl,
  FormMessage,
  FormDescription,
} from '@/shared/components/ui/form';

const groupDigits = (n: string) => n.replace(/(\d{4})(?=\d)/g, '$1 ');

/**
 * UC-11-0001 (frame prof-bank): bank, account number, holder name. The name
 * is normalised to upper case without accents; a sample VietQR (no amount)
 * lets the user scan it with their bank app before confirming.
 */
export function BankAccountForm() {
  const user = useCurrentUser();
  const banks = useBanks();
  const current = useBankAccount();
  const save = useSaveBankAccount();
  const [verified, setVerified] = useState(false);

  const form = useForm<BankAccountInput>({
    resolver: zodResolver(bankAccountSchema),
    values: {
      bankBin: current.data?.bankBin ?? '',
      accountNumber: current.data?.accountNumber ?? '',
      accountHolder:
        current.data?.accountHolder ?? toBankHolderName(user.fullName),
    },
  });
  const [bankBin, accountNumber, accountHolder] = useWatch({
    control: form.control,
    name: ['bankBin', 'accountNumber', 'accountHolder'],
  });

  if (banks.isPending || current.isPending)
    return <Skeleton className='h-96 max-w-xl' />;

  const bank = banks.data?.find(b => b.bin === bankBin);
  const digits = accountNumber.replace(/\s/g, '');
  const ready =
    !!bank && /^\d{6,19}$/.test(digits) && accountHolder.trim().length >= 2;

  const onSubmit = (input: BankAccountInput) =>
    save.mutate(input, {
      onError: error => applyApiErrorsToForm(error, form.setError),
      onSuccess: () => {
        setVerified(false);
        toast.success('Đã lưu tài khoản nhận tiền.');
      },
    });

  return (
    <section className='grid gap-6 lg:grid-cols-[1fr_300px]'>
      <div className='max-w-xl'>
        <h1 className='mb-2 text-[28px] font-bold tracking-[-0.03em]'>
          Tài khoản nhận tiền
        </h1>
        <p className='mb-6 text-muted-foreground'>
          Dùng để tạo mã QR ngân hàng khi có người cần chuyển tiền cho bạn: trả
          tiền hoặc góp quỹ nhóm. HarmoTrek không giữ tiền và không chuyển tiền
          thay bạn.
        </p>
        <Form {...form}>
          <form
            noValidate
            className='space-y-5'
            onSubmit={form.handleSubmit(onSubmit)}
          >
            <FormField
              name='bankBin'
              control={form.control}
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Ngân hàng</FormLabel>
                  <Select
                    value={field.value}
                    onValueChange={v => {
                      field.onChange(v);
                      setVerified(false);
                    }}
                  >
                    <FormControl>
                      <SelectTrigger className='h-12 w-full'>
                        <SelectValue placeholder='Chọn ngân hàng hỗ trợ VietQR' />
                      </SelectTrigger>
                    </FormControl>
                    <SelectContent>
                      {banks.data?.map(b => (
                        <SelectItem key={b.bin} value={b.bin}>
                          {b.shortName}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              name='accountNumber'
              control={form.control}
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Số tài khoản</FormLabel>
                  <FormControl>
                    <Input
                      {...field}
                      className='tnum'
                      autoComplete='off'
                      inputMode='numeric'
                      onChange={e => {
                        field.onChange(e);
                        setVerified(false);
                      }}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              name='accountHolder'
              control={form.control}
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Tên chủ tài khoản</FormLabel>
                  <FormControl>
                    <Input
                      {...field}
                      autoComplete='off'
                      className='uppercase'
                      onChange={e => {
                        field.onChange(toBankHolderName(e.target.value));
                        setVerified(false);
                      }}
                    />
                  </FormControl>
                  <FormDescription>
                    Nhập đúng tên chủ tài khoản.
                  </FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />

            {/* Until the form is complete: what a VietQR code looks like. */}
            {!ready && (
              <figure className='flex items-center gap-4 rounded-lg border bg-card p-4 shadow-card'>
                <span className='relative block h-56 w-44 shrink-0 overflow-hidden rounded-md border bg-white'>
                  <Image
                    fill
                    sizes='176px'
                    src='/images/vietqr-sample.png'
                    className='scale-[1.4] object-contain object-[50%_52%]'
                    alt='Ví dụ mã VietQR: mã QR kèm logo ngân hàng, tên và số tài khoản chủ tài khoản'
                  />
                </span>
                <figcaption className='text-sm'>
                  <p className='font-semibold'>Ví dụ mã VietQR</p>
                  <p className='mt-1 text-muted-foreground'>
                    Khi có người cần chuyển tiền cho bạn, HarmoTrek tạo mã như
                    thế này từ tài khoản bạn lưu. Họ quét bằng ứng dụng ngân
                    hàng, tên chủ tài khoản hiện ra để đối chiếu.
                  </p>
                </figcaption>
              </figure>
            )}

            {/* Step 5–6: scan a sample code, then confirm it is right. */}
            {ready && (
              <div className='rounded-lg border bg-card p-4 shadow-card'>
                <p className='font-semibold'>Quét thử trước khi lưu</p>
                <p className='mb-3 text-sm text-muted-foreground'>
                  Mở ứng dụng ngân hàng và quét mã mẫu này (không kèm số tiền).
                  Kiểm tra tên chủ tài khoản ngân hàng hiển thị có khớp bên
                  dưới.
                </p>
                <div className='flex items-center gap-4'>
                  <QrCode
                    className='size-32 shrink-0 border'
                    label='Mã VietQR mẫu không kèm số tiền'
                    value={buildVietQr({ bankBin, accountNumber: digits })}
                  />
                  <div className='text-sm'>
                    <p className='font-bold'>{accountHolder}</p>
                    <p className='text-muted-foreground'>
                      {bank?.shortName} ·{' '}
                      <span className='tnum'>{groupDigits(digits)}</span>
                    </p>
                  </div>
                </div>
                <label className='mt-4 flex cursor-pointer items-start gap-2.5 text-sm'>
                  <Checkbox
                    className='mt-0.5'
                    checked={verified}
                    onCheckedChange={v => setVerified(v === true)}
                  />
                  <span>
                    Tên chủ tài khoản ngân hàng hiển thị khớp với thông tin
                    trên. Tôi xác nhận thông tin đúng.
                  </span>
                </label>
              </div>
            )}

            {save.isError &&
              !Object.keys((save.error as { details?: object })?.details ?? {})
                .length && (
                <FormAlert>
                  Chưa lưu được. Tài khoản nhận tiền cũ của bạn được giữ nguyên.
                </FormAlert>
              )}
            <Button
              size='lg'
              type='submit'
              disabled={!verified || save.isPending}
            >
              {save.isPending ? 'Đang lưu…' : 'Lưu tài khoản nhận tiền'}
            </Button>
          </form>
        </Form>
      </div>

      <aside className='lg:sticky lg:top-[84px] lg:self-start'>
        <div className='rounded-lg border bg-card p-5 shadow-card'>
          <p className='text-xs text-muted-foreground'>
            Người chuyển tiền cho bạn sẽ thấy
          </p>
          <p className='mt-1 text-lg font-bold'>{accountHolder || '—'}</p>
          <p className='text-sm'>
            {bank ? bank.shortName : 'Chưa chọn ngân hàng'}
            {digits ? ` · ${groupDigits(digits)}` : ''}
          </p>
          {current.data && (
            <p className='mt-3 flex items-center gap-1.5 text-sm font-semibold text-primary'>
              <CheckIcon className='size-4' /> Sẵn sàng tạo VietQR
            </p>
          )}
        </div>
        <p className='mt-3 text-[13px] text-muted-foreground'>
          Số tài khoản được mã hóa khi lưu. Chỉ người cần chuyển tiền cho bạn
          mới xem được. Tìm hiểu thêm trong{' '}
          <LegalLink doc='privacy' section='ai-thay-gi' />.
        </p>
      </aside>
    </section>
  );
}

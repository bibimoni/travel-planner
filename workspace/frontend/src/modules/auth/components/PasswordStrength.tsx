import { cn } from '@/shared/lib/utils';
import { passwordStrength } from '@/modules/auth/validators/authSchemas';

const LEVELS = [
  { label: 'Rất yếu', tip: 'Dùng ít nhất 8 ký tự.' },
  { label: 'Yếu', tip: 'Thêm chữ số và ký tự đặc biệt.' },
  {
    label: 'Trung bình',
    tip: 'Thêm chữ số hoặc ký tự đặc biệt để an toàn hơn.',
  },
  {
    label: 'Khá',
    tip: 'Thêm ký tự đặc biệt hoặc dùng từ 12 ký tự để đạt mức Mạnh.',
  },
  { label: 'Mạnh', tip: 'Mật khẩu tốt.' },
];

/** 4-segment meter + tip under a new-password field. */
export function PasswordStrength({ value }: { value: string }) {
  if (!value) return null;
  const score = passwordStrength(value);
  const level = LEVELS[score]!;
  return (
    <div aria-live='polite' className='space-y-1.5'>
      <div className='flex gap-1'>
        {[1, 2, 3, 4].map(i => (
          <span
            key={i}
            className={cn(
              'h-1 flex-1 rounded-full transition-colors',
              i > score ? 'bg-border' : score >= 3 ? 'bg-success' : 'bg-warning'
            )}
          />
        ))}
      </div>
      <p className='text-[13px] text-muted-foreground'>
        Độ mạnh: {level.label}. {level.tip}
      </p>
    </div>
  );
}

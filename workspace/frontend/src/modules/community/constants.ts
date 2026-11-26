import type { Theme, DurationKey, ProposalStatus } from './types';

export const THEMES: { value: Theme; label: string }[] = [
  { value: 'food', label: 'Ẩm thực' },
  { label: 'Di sản', value: 'heritage' },
  { value: 'night', label: 'Về đêm' },
  { value: 'slow', label: 'Chậm rãi' },
  { value: 'nature', label: 'Thiên nhiên' },
];
export const THEME_LABEL = Object.fromEntries(
  THEMES.map(t => [t.value, t.label])
) as Record<Theme, string>;

export const DURATIONS: { label: string; value: DurationKey }[] = [
  { value: 'half', label: 'Nửa ngày' },
  { value: 'one', label: '1 ngày' },
  { value: 'multi', label: '2 ngày+' },
];

export const PROPOSAL_STATUS: Record<
  ProposalStatus,
  { label: string; className: string }
> = {
  approved: { label: 'Đã duyệt', className: 'bg-[#DCFCE7] text-[#15803D]' },
  pending: {
    label: 'Đang chờ duyệt',
    className: 'bg-warning-tint text-warning-text',
  },
  needs_info: {
    label: 'Cần bổ sung',
    className: 'bg-kinetic-tint text-kinetic-text',
  },
  rejected: {
    label: 'Bị từ chối',
    className: 'bg-destructive-tint text-destructive-text',
  },
};

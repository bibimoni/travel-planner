import type { ShareableField } from './types';

/** "Giới hạn khác" options on the declaration form (frame ws-decl). */
export const CONSTRAINT_OPTIONS = [
  { value: 'no_spicy', label: 'Không ăn cay' },
  { value: 'before_22h', label: 'Về trước 22h' },
  { value: 'few_stairs', label: 'Tránh leo nhiều bậc' },
  { value: 'avoid_crowds', label: 'Tránh chỗ quá đông' },
];

export const constraintLabel = (value: string) =>
  CONSTRAINT_OPTIONS.find(o => o.value === value)?.label ?? value;

export const SHARE_FIELDS: { label: string; key: ShareableField }[] = [
  { key: 'freeDates', label: 'Thời gian rảnh' },
  { key: 'budgetPerDay', label: 'Ngân sách tối đa' },
  { key: 'walking', label: 'Đi bộ mỗi ngày' },
  { key: 'constraints', label: 'Giới hạn khác' },
  { key: 'places', label: 'Địa điểm đã chọn' },
];

export const WALKING_LABEL = {
  about_3km: '3 km',
  over_5km: '5 km+',
  under_1km: 'Dưới 1 km',
} as const;

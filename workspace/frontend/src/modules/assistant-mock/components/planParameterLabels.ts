import { formatVnd } from '@/shared/lib/format';

const SOURCE_LABELS: Record<string, string> = {
  trip: 'Chuyến đi',
  user: 'Tôi vừa nói',
  default: 'Mặc định',
  preference: 'Sở thích',
  inferred: 'Suy ra từ ghi chú',
  member_requirement: 'Yêu cầu của chuyến đi',
};

export const planParameterSourceLabel = (source?: string) =>
  source ? (SOURCE_LABELS[source] ?? 'Nguồn khác') : '';

export const planParameterFieldLabel = (field: string) =>
  ({
    days: 'Số ngày',
    budget_vnd: 'Ngân sách',
    activities: 'Hoạt động',
    avoid: 'Điều cần tránh',
    end_date: 'Ngày kết thúc',
    plan_count: 'Số phương án',
    start_date: 'Ngày bắt đầu',
    place_types: 'Loại địa điểm',
    travel_pace: 'Nhịp di chuyển',
    max_leg_minutes: 'Giới hạn mỗi chặng (phút)',
  })[field] ?? 'Thông tin khác';

export const planParameterValueText = (field: string, value: unknown) => {
  if (value === null || value === undefined || value === '') return 'Chưa có';
  if (field === 'budget_vnd' && typeof value === 'number') {
    return formatVnd(value);
  }
  if (field === 'travel_pace') {
    return (
      { fast: 'Nhanh', normal: 'Vừa phải', relaxed: 'Nhẹ nhàng' }[
        String(value)
      ] ?? 'Chưa có'
    );
  }
  if (Array.isArray(value)) {
    return value.length > 0 ? value.join(', ') : 'Không có';
  }
  return String(value);
};

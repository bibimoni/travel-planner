import type { TravelPreferences } from './types';

export type SummaryAxis = { key: string; label: string; value: number };

const pick = <T extends string>(
  v: T | null,
  map: Record<T, number>,
  fallback = 50
) => (v ? map[v] : fallback);

/**
 * 0–100 per axis for the "Tóm tắt sở thích" radar. A simple client-side
 * reading of the answers; the AI profile will replace it when Gin returns one.
 */
export const summaryAxes = (p: TravelPreferences): SummaryAxis[] => [
  {
    key: 'food',
    label: 'Ẩm thực',
    value: Math.min(100, 20 + p.foods.length * 16),
  },
  {
    key: 'culture',
    label: 'Văn hóa',
    value: Math.min(
      100,
      15 +
        p.places.filter(v =>
          ['temples', 'traditional_arts', 'french_architecture'].includes(v)
        ).length *
          28
    ),
  },
  {
    key: 'night',
    label: 'Về đêm',
    value: Math.max(
      10,
      35 +
        (p.places.includes('old_quarter_night') ? 45 : 0) -
        (p.avoid.includes('late_night') ? 25 : 0)
    ),
  },
  {
    key: 'pace',
    label: 'Nhịp độ',
    value: pick(p.pace, { packed: 90, relaxed: 30, moderate: 60 }),
  },
  {
    key: 'spend',
    label: 'Chi tiêu',
    value: pick(p.spending, { saving: 30, moderate: 60, comfortable: 90 }),
  },
  {
    key: 'walk',
    label: 'Đi bộ',
    value: pick(p.walking, { over_5km: 95, under_1km: 25, about_3km: 65 }),
  },
];

/** Short headline for the summary card. */
export const summaryTitle = (axes: SummaryAxis[]) => {
  const top = [...axes].sort((a, b) => b.value - a.value)[0];
  const titles: Record<string, string> = {
    night: 'Cú đêm',
    spend: 'Chịu chi',
    food: 'Mê ăn uống',
    walk: 'Đi bộ khỏe',
    culture: 'Mê văn hóa',
    pace: 'Thích đi nhiều',
  };
  return top && top.value >= 60 ? titles[top.key]! : 'Chưa đủ dữ liệu';
};

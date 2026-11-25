import type {
  Pace,
  WalkingRange,
  PreferenceKey,
  SpendingLevel,
  TravelPreferences,
} from './types';

export type ChoiceOption<T extends string = string> = {
  value: T;
  label: string;
  hint?: string;
  /** Photo for tile-style options (questions 1 and 2). */
  image?: string;
};

type QuestionBase = {
  title: string;
  subtitle: string;
  key: PreferenceKey;
  /** Short label used on the review screen and profile summary. */
  shortTitle: string;
};

export type PreferenceQuestion =
  | (QuestionBase & { kind: 'single'; options: ChoiceOption[] })
  | (QuestionBase & {
      kind: 'multi';
      options: ChoiceOption[];
      /** Extra chip options under the tiles, with their own heading. */
      chips?: { title: string; options: ChoiceOption[] };
    });

export const PLACE_OPTIONS: ChoiceOption[] = [
  {
    value: 'temples',
    label: 'Đền, di tích',
    image: '/images/places/thap-rua.jpg',
  },
  {
    label: 'Kiến trúc Pháp',
    value: 'french_architecture',
    image: '/images/places/nha-hat-lon.jpg',
  },
  {
    label: 'Phố cổ về đêm',
    value: 'old_quarter_night',
    image: '/images/places/thap-rua-dem.jpg',
  },
  {
    value: 'traditional_arts',
    label: 'Nghệ thuật truyền thống',
    image: '/images/places/mua-roi-nuoc.jpg',
  },
  {
    value: 'unique_checkin',
    label: 'Góc check-in độc lạ',
    image: '/images/places/pho-duong-tau.jpg',
  },
  {
    label: 'Dạo phố cổ',
    value: 'old_quarter_walk',
    image: '/images/places/o-quan-chuong.jpg',
  },
];

export const FOOD_OPTIONS: ChoiceOption[] = [
  { value: 'pho', label: 'Phở', image: '/images/places/pho.jpg' },
  { value: 'bun_cha', label: 'Bún chả', image: '/images/places/bun-cha.jpg' },
  {
    value: 'egg_coffee',
    label: 'Cà phê trứng',
    image: '/images/places/ca-phe-trung.jpg',
  },
  {
    value: 'street_food',
    label: 'Ăn vặt vỉa hè',
    image: '/images/places/an-vat-via-he.jpg',
  },
];

/** "Khẩu vị khác" group under the dishes on question 2. */
export const TASTE_OPTIONS: ChoiceOption[] = [
  { label: 'Đồ chay', value: 'vegetarian' },
  { value: 'seafood', label: 'Hải sản' },
  { value: 'fine_dining', label: 'Nhà hàng sang' },
  { value: 'spicy_ok', label: 'Ăn cay tốt' },
];

export const AVOID_OPTIONS: ChoiceOption[] = [
  { value: 'crowded', label: 'Chỗ quá đông' },
  { value: 'many_stairs', label: 'Leo nhiều bậc' },
  { value: 'late_night', label: 'Về quá khuya' },
  { value: 'rain_outdoor', label: 'Đi ngoài trời mưa' },
  { label: 'Đồ ăn cay', value: 'spicy_food' },
  { value: 'motorbike', label: 'Đi xe máy' },
];

export const PACE_OPTIONS: ChoiceOption<Pace>[] = [
  {
    value: 'relaxed',
    label: 'Thong thả',
    hint: '3–4 điểm mỗi ngày, nghỉ nhiều',
  },
  { value: 'moderate', label: 'Vừa phải', hint: '5–6 điểm, có nghỉ trưa' },
  { value: 'packed', label: 'Dày đặc', hint: 'Từ 7 điểm, đi từ sáng sớm' },
];

export const WALKING_OPTIONS: ChoiceOption<WalkingRange>[] = [
  {
    value: 'under_1km',
    label: 'Dưới 1 km',
    hint: 'Ưu tiên xe điện hoặc taxi giữa các điểm',
  },
  {
    value: 'about_3km',
    label: 'Khoảng 3 km',
    hint: 'Đủ một vòng Hồ Gươm và vài con phố',
  },
  {
    value: 'over_5km',
    label: 'Từ 5 km trở lên',
    hint: 'Đi bộ cả ngày không thành vấn đề',
  },
];

export const SPENDING_OPTIONS: ChoiceOption<SpendingLevel>[] = [
  { value: 'saving', label: 'Tiết kiệm', hint: 'Dưới 500.000đ' },
  { value: 'moderate', label: 'Vừa phải', hint: '500.000 – 1.500.000đ' },
  { label: 'Thoải mái', value: 'comfortable', hint: 'Trên 1.500.000đ' },
];

export const PREFERENCE_QUESTIONS: PreferenceQuestion[] = [
  {
    key: 'places',
    kind: 'multi',
    options: PLACE_OPTIONS,
    shortTitle: 'Nơi muốn ghé',
    title: 'Bạn thích ghé những nơi nào?',
    subtitle: 'Chọn bao nhiêu cũng được.',
  },
  {
    key: 'foods',
    kind: 'multi',
    shortTitle: 'Món ăn',
    options: FOOD_OPTIONS,
    title: 'Bạn thích ăn gì?',
    chips: { title: 'Khẩu vị khác', options: TASTE_OPTIONS },
    subtitle: 'Chọn món bạn muốn thử, thêm khẩu vị ở bên dưới.',
  },
  {
    key: 'avoid',
    kind: 'multi',
    options: AVOID_OPTIONS,
    shortTitle: 'Muốn tránh',
    title: 'Có điều gì bạn muốn tránh không?',
    subtitle: 'HarmoTrek sẽ hạn chế xếp những thứ này vào lịch trình của bạn.',
  },
  {
    key: 'pace',
    kind: 'single',
    shortTitle: 'Nhịp độ',
    options: PACE_OPTIONS,
    title: 'Bạn thích đi với nhịp thế nào?',
    subtitle: 'Số điểm tham quan mỗi ngày.',
  },
  {
    key: 'walking',
    kind: 'single',
    options: WALKING_OPTIONS,
    shortTitle: 'Đi bộ mỗi ngày',
    title: 'Mỗi ngày bạn đi bộ được bao xa?',
    subtitle: 'Dùng để tính quãng đường giữa các điểm.',
  },
  {
    kind: 'single',
    key: 'spending',
    options: SPENDING_OPTIONS,
    shortTitle: 'Chi tiêu mỗi ngày',
    title: 'Bạn thường chi bao nhiêu mỗi ngày?',
    subtitle:
      'Chỉ mình bạn thấy. Ở mỗi chuyến đi, bạn tự chọn có chia sẻ với nhóm hay không.',
  },
];

export const EMPTY_PREFERENCES: TravelPreferences = {
  foods: [],
  avoid: [],
  pace: null,
  places: [],
  walking: null,
  spending: null,
};

const ALL_OPTIONS = [
  ...PLACE_OPTIONS,
  ...FOOD_OPTIONS,
  ...TASTE_OPTIONS,
  ...AVOID_OPTIONS,
];

export const labelOf = (key: PreferenceKey, value: string) => {
  const pool: ChoiceOption[] =
    key === 'pace'
      ? PACE_OPTIONS
      : key === 'walking'
        ? WALKING_OPTIONS
        : key === 'spending'
          ? SPENDING_OPTIONS
          : ALL_OPTIONS;
  return pool.find(o => o.value === value)?.label ?? value;
};

/** "Phở, Cà phê trứng" or null when the question was skipped. */
export const summarize = (prefs: TravelPreferences, key: PreferenceKey) => {
  const value = prefs[key];
  if (Array.isArray(value)) {
    return value.length ? value.map(v => labelOf(key, v)).join(', ') : null;
  }
  return value ? labelOf(key, value) : null;
};

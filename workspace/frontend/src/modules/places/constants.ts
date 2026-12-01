/**
 * Places a message can reference with "#" (UC-05-0005). A fixed list until the
 * places module (group 06) serves the real catalogue.
 */
export type PlaceRef = { id: string; name: string; hint: string };

export const PLACE_REFS: PlaceRef[] = [
  {
    id: 'p-caphetrung',
    name: 'Cà phê trứng',
    hint: 'Cà phê · Nguyễn Hữu Huân',
  },
  { id: 'p-phodibo', name: 'Phố đi bộ Hồ Gươm', hint: 'Mở tối thứ 6 – CN' },
  { id: 'p-denngocson', name: 'Đền Ngọc Sơn', hint: 'Di tích · 7:00–18:00' },
  { id: 'p-nhatholon', name: 'Nhà thờ Lớn', hint: 'Phố Nhà Chung' },
  { id: 'p-nhahatlon', hint: 'Tràng Tiền', name: 'Nhà hát Lớn' },
  { id: 'p-bunchahm', name: 'Bún chả Hàng Mành', hint: 'Bữa trưa · ~60.000đ' },
  { id: 'p-muaroinuoc', hint: 'Suất 18:30', name: 'Múa rối nước Thăng Long' },
  { hint: 'Cà phê đêm', id: 'p-phoduongtau', name: 'Phố đường tàu' },
];

export const CATEGORY_LABEL = {
  cafe: 'Cà phê',
  food: 'Ẩm thực',
  arts: 'Nghệ thuật',
  heritage: 'Di tích',
  checkin: 'Check-in',
} as const;

export const CATEGORY_COLOR = {
  food: '#B45309',
  cafe: '#7C2D12',
  arts: '#1E3A8A',
  checkin: '#D92D20',
  heritage: '#0B72B9',
} as const;

export const RELIABILITY_LABEL = {
  high: 'Độ tin cậy cao',
  low: 'Độ tin cậy thấp',
  medium: 'Độ tin cậy trung bình',
} as const;

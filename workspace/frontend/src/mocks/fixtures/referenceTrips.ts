import type { UserBrief } from '@/shared/types/domain';
import type {
  Theme,
  DurationKey,
  ReferenceStop,
} from '@/modules/community/types';

import { PLACES } from './places';

const IMG = '/images/places';

/** A reference trip as stored by the mock (author and source trip kept server-side). */
export type StoredReference = {
  id: string;
  title: string;
  themes: Theme[];
  location: string;
  author: UserBrief;
  description: string;
  publishedAt: string;
  duration: DurationKey;
  durationLabel: string;
  costPerPerson: number;
  coverUrl: null | string;
  walkingKm?: null | number;
  /** Taken down by the author (UC-09-0003) or an admin (UC-10-0004). */
  removedAt?: null | string;
  /** Set when published from a trip (UC-09-0002); one public reference per trip. */
  sourceTripId?: null | string;
  days: { label: string; stops: ReferenceStop[] }[];
};

const by = (id: string, fullName: string, username: string): UserBrief => ({
  id,
  fullName,
  username,
  avatarUrl: null,
});

let n = 0;
/** Catalogue place (clickable) or a named stop with no catalogue data yet. */
const at = (time: string, ref: string, detail?: string): ReferenceStop => {
  const p = PLACES.find(x => x.id === ref);
  n += 1;
  return p
    ? {
        time,
        id: `rs${n}`,
        name: p.name,
        placeId: p.id,
        imageUrl: p.imageUrl,
        unverified: !p.verified,
        detail: detail ?? `${p.visitMinutes} phút`,
      }
    : {
        time,
        name: ref,
        id: `rs${n}`,
        placeId: null,
        imageUrl: null,
        unverified: true,
        detail: detail ?? '',
      };
};
const day = (label: string, ...stops: ReferenceStop[]) => ({ label, stops });
const ago = (d: number) => new Date(Date.now() - d * 86_400_000).toISOString();

export const seedReferences = (): StoredReference[] => [
  {
    id: 'ref-1',
    walkingKm: 9,
    duration: 'multi',
    location: 'Đà Lạt',
    publishedAt: ago(12),
    costPerPerson: 3_200_000,
    themes: ['nature', 'slow'],
    coverUrl: `${IMG}/da-lat.jpg`,
    durationLabel: '3 ngày 2 đêm',
    author: by('u-thuha', 'Thu Hà', 'thu.ha'),
    title: 'Đà Lạt săn mây và cà phê đồi thông',
    description:
      'Ba ngày chậm rãi: săn mây Cầu Đất lúc bình minh, cà phê giữa rừng thông, tối dạo chợ đêm.',
    days: [
      day(
        'Ngày 1',
        at('05:00', 'Đồi chè Cầu Đất', 'Săn mây lúc bình minh'),
        at('09:30', 'Cà phê view đồi thông'),
        at('12:00', 'Lẩu gà lá é'),
        at('15:00', 'Hồ Tuyền Lâm', 'Đạp vịt, đi bộ ven hồ'),
        at('19:00', 'Chợ đêm Đà Lạt')
      ),
      day(
        'Ngày 2',
        at('07:00', 'Núi Langbiang', 'Đi xe jeep lên đỉnh'),
        at('12:30', 'Bánh căn Nhà Chung'),
        at('15:00', 'Thung lũng Tình Yêu'),
        at('19:30', 'Dạo hồ Xuân Hương')
      ),
      day(
        'Ngày 3',
        at('08:00', 'Ga Đà Lạt'),
        at('10:30', 'Vườn dâu tây'),
        at('12:30', 'Ăn trưa rồi về')
      ),
    ],
  },
  {
    id: 'ref-2',
    duration: 'multi',
    themes: ['nature'],
    location: 'Hạ Long',
    publishedAt: ago(20),
    costPerPerson: 2_800_000,
    durationLabel: '2 ngày 1 đêm',
    coverUrl: `${IMG}/ha-long.jpg`,
    title: 'Hạ Long ngủ đêm trên du thuyền',
    author: by('u-tung', 'Tùng Gia', 'tung.gia'),
    description:
      'Một đêm trên vịnh: hang Sửng Sốt, chèo kayak, ngắm bình minh từ boong tàu.',
    days: [
      day(
        'Ngày 1',
        at('08:00', 'Xe từ Hà Nội', '2 giờ 30 phút'),
        at('12:00', 'Lên du thuyền'),
        at('14:30', 'Hang Sửng Sốt'),
        at('16:30', 'Chèo kayak Hang Luồn'),
        at('19:00', 'Ăn tối trên vịnh')
      ),
      day(
        'Ngày 2',
        at('06:00', 'Ngắm bình minh trên boong'),
        at('08:00', 'Đảo Ti Tốp', 'Leo đỉnh ngắm vịnh'),
        at('11:30', 'Về bến')
      ),
    ],
  },
  {
    id: 'ref-3',
    duration: 'multi',
    publishedAt: ago(30),
    location: 'Huế · Hội An',
    costPerPerson: 4_500_000,
    themes: ['heritage', 'food'],
    coverUrl: `${IMG}/hoi-an.jpg`,
    durationLabel: '4 ngày 3 đêm',
    title: 'Huế – Hội An dọc miền Trung',
    author: by('u-maitrang', 'Mai Trang', 'mai.trang'),
    description:
      'Di sản cố đô và phố cổ: Đại Nội, lăng tẩm, đèo Hải Vân rồi thả đèn trên sông Hoài.',
    days: [
      day(
        'Ngày 1 · Huế',
        at('08:00', 'Đại Nội Huế'),
        at('14:00', 'Chùa Thiên Mụ'),
        at('19:30', 'Nghe ca Huế trên sông Hương')
      ),
      day(
        'Ngày 2 · Huế',
        at('08:00', 'Lăng Khải Định'),
        at('10:30', 'Lăng Tự Đức'),
        at('12:30', 'Bún bò Huế')
      ),
      day(
        'Ngày 3 · Hội An',
        at('08:00', 'Đèo Hải Vân'),
        at('14:00', 'Phố cổ Hội An'),
        at('19:00', 'Thả đèn sông Hoài')
      ),
      day(
        'Ngày 4 · Hội An',
        at('08:00', 'Rừng dừa Bảy Mẫu', 'Đi thuyền thúng'),
        at('12:00', 'Cao lầu'),
        at('14:00', 'Về')
      ),
    ],
  },
  {
    id: 'ref-4',
    walkingKm: 6,
    duration: 'multi',
    location: 'Hà Nội',
    publishedAt: ago(8),
    durationLabel: '2 ngày',
    costPerPerson: 1_200_000,
    themes: ['food', 'night'],
    title: '2 ngày phố cổ và ăn đêm',
    coverUrl: `${IMG}/pho-duong-tau.jpg`,
    author: by('u-tung', 'Tùng Gia', 'tung.gia'),
    description:
      'Ăn bún chả, dạo phố đi bộ rồi cà phê đường tàu; sáng hôm sau phở và ô cửa cổ.',
    days: [
      day(
        'Ngày 1',
        at('11:30', 'p-bunchahm'),
        at('14:00', 'p-denngocson'),
        at('19:00', 'p-phodibo'),
        at('21:00', 'p-phoduongtau')
      ),
      day(
        'Ngày 2',
        at('07:30', 'p-phobatdan'),
        at('09:00', 'p-caphetrung'),
        at('10:30', 'p-ouanchuong'),
        at('18:00', 'p-anvatdinhliet')
      ),
    ],
  },
  {
    id: 'ref-5',
    themes: ['slow'],
    duration: 'half',
    location: 'Hà Nội',
    publishedAt: ago(5),
    costPerPerson: 300_000,
    durationLabel: 'Nửa ngày',
    coverUrl: `${IMG}/ca-phe-trung.jpg`,
    author: by('u-vyle', 'Vy Lê', 'vy.le'),
    title: 'Cà phê và phố sách, đi thong thả',
    description:
      'Một buổi sáng không vội: cà phê trứng, nhà thờ Lớn, ngắm Tháp Rùa.',
    days: [
      day(
        'Buổi sáng',
        at('08:30', 'p-caphetrung'),
        at('10:00', 'p-nhatholon'),
        at('11:00', 'p-tharua')
      ),
    ],
  },
  {
    id: 'ref-6',
    duration: 'half',
    location: 'Hà Nội',
    publishedAt: ago(3),
    costPerPerson: 250_000,
    themes: ['night', 'food'],
    durationLabel: 'Buổi tối',
    title: 'Cầu Thê Húc lúc lên đèn',
    coverUrl: `${IMG}/cau-the-huc.jpg`,
    author: by('u-quan', 'Quân Trần', 'quan.tran'),
    description: 'Đền Ngọc Sơn lúc chiều muộn, phố đi bộ và ăn vặt Đinh Liệt.',
    days: [
      day(
        'Buổi tối',
        at('17:30', 'p-denngocson'),
        at('19:00', 'p-phodibo'),
        at('20:30', 'p-anvatdinhliet')
      ),
    ],
  },
  {
    id: 'ref-7',
    duration: 'one',
    location: 'Hà Nội',
    themes: ['heritage'],
    publishedAt: ago(15),
    costPerPerson: 650_000,
    durationLabel: '1 ngày',
    coverUrl: `${IMG}/nha-hat-lon.jpg`,
    title: 'Kiến trúc Pháp và phố Tràng Tiền',
    author: by('u-maitrang', 'Mai Trang', 'mai.trang'),
    description: 'Nhà hát Lớn, Nhà thờ Lớn và múa rối nước buổi chiều.',
    days: [
      day(
        'Cả ngày',
        at('09:00', 'p-nhahatlon'),
        at('11:00', 'p-nhatholon'),
        at('12:30', 'p-bunchahm'),
        at('15:00', 'p-muaroinuoc')
      ),
    ],
  },
  {
    id: 'ref-8',
    duration: 'half',
    location: 'Hà Nội',
    publishedAt: ago(10),
    costPerPerson: 200_000,
    themes: ['food', 'slow'],
    durationLabel: 'Nửa ngày',
    coverUrl: `${IMG}/thap-rua.jpg`,
    title: 'Sáng sớm Hồ Gươm: phở và ngắm hồ',
    author: by('u-hoanganh', 'Hoàng Anh', 'hoang.anh'),
    description: 'Phở Bát Đàn từ sớm rồi đi bộ quanh hồ trước khi phố đông.',
    days: [
      day(
        'Buổi sáng',
        at('06:30', 'p-phobatdan'),
        at('08:00', 'p-tharua'),
        at('08:30', 'p-denngocson')
      ),
    ],
  },
];

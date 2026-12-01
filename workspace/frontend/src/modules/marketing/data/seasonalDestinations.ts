/**
 * When each destination is at its best. Months are 1–12; a destination can
 * have several seasons with their own highlight. Every entry needs its own
 * photo in /public/images/places (do not reuse another place's photo).
 *
 * Later this can come from Gin (e.g. GET /destinations/seasonal); the shape
 * stays the same.
 */
export type Season = {
  months: number[];
  /** "Mùa lúa chín trên ruộng bậc thang" */
  highlight: string;
};

export type SeasonalDestination = {
  id: string;
  name: string;
  image: string;
  region: string;
  imageAlt: string;
  seasons: Season[];
};

export const SEASONAL_DESTINATIONS: SeasonalDestination[] = [
  {
    id: 'ha-noi',
    name: 'Hà Nội',
    region: 'Thủ đô',
    image: '/images/places/thap-rua.jpg',
    imageAlt: 'Tháp Rùa giữa Hồ Hoàn Kiếm',
    seasons: [
      {
        months: [9, 10, 11],
        highlight: 'Mùa thu se lạnh, hoa sữa thơm, dễ đi bộ quanh hồ',
      },
      { months: [12], highlight: 'Mùa cúc họa mi, phố cổ rộn ràng cuối năm' },
    ],
  },
  {
    id: 'sa-pa',
    name: 'Sa Pa',
    region: 'Lào Cai',
    image: '/images/places/sa-pa.jpg',
    imageAlt: 'Ruộng bậc thang Sa Pa mùa lúa chín',
    seasons: [
      { months: [9, 10], highlight: 'Mùa lúa chín vàng trên ruộng bậc thang' },
      {
        months: [12, 1],
        highlight: 'Săn mây trên đỉnh Fansipan, trời lạnh trong veo',
      },
      { months: [3, 4], highlight: 'Mùa hoa đỗ quyên nở khắp sườn núi' },
    ],
  },
  {
    id: 'ninh-binh',
    name: 'Ninh Bình',
    region: 'Tràng An · Tam Cốc',
    image: '/images/places/trang-an.jpg',
    imageAlt: 'Đi đò giữa núi đá vôi Tràng An',
    seasons: [
      {
        months: [1, 2, 3],
        highlight: 'Mùa lễ hội, đi đò Tràng An giữa núi đá vôi',
      },
      {
        months: [5, 6],
        highlight: 'Lúa chín vàng hai bên sông Ngô Đồng, Tam Cốc',
      },
    ],
  },
  {
    id: 'hue',
    name: 'Huế',
    region: 'Cố đô',
    imageAlt: 'Cổng Đại Nội Huế',
    image: '/images/places/dai-noi-hue.jpg',
    seasons: [
      {
        months: [1, 2, 3, 4],
        highlight: 'Trời ráo mát, dễ tham quan Đại Nội và lăng tẩm',
      },
    ],
  },
  {
    id: 'hoi-an',
    name: 'Hội An',
    region: 'Quảng Nam',
    image: '/images/places/hoi-an.jpg',
    imageAlt: 'Phố cổ Hội An tường vàng, đèn lồng trước hiên',
    seasons: [
      {
        months: [2, 3, 4],
        highlight: 'Trời mát, phố cổ thả đèn hoa đăng đêm rằm',
      },
      { months: [5, 6, 7], highlight: 'Nắng đẹp, kết hợp tắm biển An Bàng' },
    ],
  },
  {
    id: 'da-lat',
    name: 'Đà Lạt',
    region: 'Lâm Đồng',
    image: '/images/places/da-lat.jpg',
    imageAlt: 'Hồ Tuyền Lâm giữa rừng thông Đà Lạt',
    seasons: [
      {
        months: [11, 12],
        highlight: 'Mùa dã quỳ vàng rực và đồi cỏ hồng, trời se lạnh',
      },
      {
        months: [1, 2, 3],
        highlight: 'Mai anh đào nở hồng khắp phố, trời khô và trong',
      },
    ],
  },
  {
    id: 'ha-long',
    name: 'Hạ Long',
    region: 'Quảng Ninh',
    image: '/images/places/ha-long.jpg',
    imageAlt: 'Du thuyền giữa các đảo đá vôi trên vịnh Hạ Long',
    seasons: [
      {
        months: [10, 11],
        highlight: 'Trời trong, ít mưa, ngắm vịnh rõ nhất trong năm',
      },
      {
        months: [4, 5, 6],
        highlight: 'Biển lặng, hợp ngủ đêm trên du thuyền và chèo kayak',
      },
    ],
  },
  {
    id: 'phu-quoc',
    name: 'Phú Quốc',
    region: 'Kiên Giang',
    image: '/images/places/phu-quoc.jpg',
    imageAlt: 'Hoàng hôn trên biển Phú Quốc',
    seasons: [
      {
        months: [11, 12, 1, 2, 3, 4],
        highlight: 'Mùa khô, biển êm, nước trong và hoàng hôn đẹp',
      },
    ],
  },
];

export type SeasonalPick = {
  season: Season;
  /** "Tháng 11 – 4" */
  rangeLabel: string;
  /** 0 = in season this month, 1 = next month, … */
  monthsAway: number;
  destination: SeasonalDestination;
};

/** Contiguous range label, handling wrap-around (11, 12, 1 → "Tháng 11 – 1"). */
const rangeLabel = (months: number[]) => {
  if (months.length === 1) return `Tháng ${months[0]}`;
  const sorted = [...months].sort((a, b) => a - b);
  // Start is the month whose previous month is not in the list.
  const start =
    sorted.find(m => !months.includes(m === 1 ? 12 : m - 1)) ?? sorted[0]!;
  const end =
    sorted.find(m => !months.includes(m === 12 ? 1 : m + 1)) ?? sorted.at(-1)!;
  return `Tháng ${start} – ${end}`;
};

/**
 * Places in season for `month` (monthsAway 0), then those starting within
 * the next `lookahead` months, nearest first. One entry per destination.
 */
export const pickSeasonal = (month: number, lookahead = 3) => {
  const now: SeasonalPick[] = [];
  const soon: SeasonalPick[] = [];
  for (const destination of SEASONAL_DESTINATIONS) {
    let best: null | SeasonalPick = null;
    for (const season of destination.seasons) {
      for (let away = 0; away <= lookahead; away++) {
        const m = ((month - 1 + away) % 12) + 1;
        if (!season.months.includes(m)) continue;
        if (!best || away < best.monthsAway) {
          best = {
            season,
            destination,
            monthsAway: away,
            rangeLabel: rangeLabel(season.months),
          };
        }
        break;
      }
    }
    if (best) (best.monthsAway === 0 ? now : soon).push(best);
  }
  soon.sort((a, b) => a.monthsAway - b.monthsAway);
  return { now, soon };
};

const IMG = '/images/places';

/** Bundled photos (public/images/places) for places people name their trips after. */
const DESTINATIONS: [names: string[], photos: string[]][] = [
  [['da lat'], ['da-lat']],
  [['hoi an'], ['hoi-an']],
  [['sa pa', 'sapa'], ['sa-pa']],
  [['phu quoc'], ['phu-quoc']],
  [['ha long'], ['ha-long']],
  [['trang an', 'ninh binh'], ['trang-an']],
  [['hue'], ['dai-noi-hue']],
  [
    ['ha noi', 'ho guom', 'hoan kiem', 'pho co'],
    ['thap-rua-dem', 'nha-hat-lon', 'cau-the-huc', 'ho-hoan-kiem'],
  ],
];

/** Used when the name matches no photo; white text reads on every one. */
const COLOURS = [
  'linear-gradient(135deg,#0B72B9,#0F8A8F)',
  'linear-gradient(135deg,#9F2D12,#DB5A1E)',
  'linear-gradient(135deg,#14532D,#3B8A49)',
  'linear-gradient(135deg,#9D174D,#D6466F)',
  'linear-gradient(135deg,#713F12,#B4760F)',
];

/** "Đà Lạt" → " da lat ", padded so that only whole words match. */
const plain = (text: string) =>
  ` ${text
    .normalize('NFD')
    .replace(/\p{M}/gu, '')
    .replace(/đ/gi, 'd')
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, ' ')
    .trim()} `;

const pick = <T>(list: T[], seed: string) =>
  list[[...seed].reduce((sum, c) => sum + c.charCodeAt(0), 0) % list.length]!;

/** A photo of the place in the name, or null. The seed varies places with several photos. */
export const destinationPhoto = (name: string, seed = name) => {
  const words = plain(name);
  const match = DESTINATIONS.find(([names]) =>
    names.some(n => words.includes(` ${n} `))
  );
  return match ? `${IMG}/${pick(match[1], seed)}.jpg` : null;
};

export const coverColour = (seed: string) => pick(COLOURS, seed);

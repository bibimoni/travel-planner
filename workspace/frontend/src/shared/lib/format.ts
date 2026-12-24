/** Vietnamese formatting helpers. Numbers use tabular figures via `tnum`. */

const vnd = new Intl.NumberFormat('vi-VN');

/** 1050000 → "1.050.000đ" */
export const formatVnd = (amount: number) => `${vnd.format(amount)}đ`;

/** 1050000 → "1,05 triệu", 350000 → "350.000đ" */
export const formatVndShort = (amount: number) =>
  amount >= 1_000_000
    ? `${new Intl.NumberFormat('vi-VN', { maximumFractionDigits: 2 }).format(amount / 1_000_000)} triệu`
    : formatVnd(amount);

export const formatNumber = (n: number) => vnd.format(n);

const WEEKDAYS = [
  'Chủ nhật',
  'Thứ 2',
  'Thứ 3',
  'Thứ 4',
  'Thứ 5',
  'Thứ 6',
  'Thứ 7',
];
const WEEKDAYS_SHORT = [
  'CN',
  'Thứ 2',
  'Thứ 3',
  'Thứ 4',
  'Thứ 5',
  'Thứ 6',
  'Thứ 7',
];

const pad = (n: number) => String(n).padStart(2, '0');

/** Parse "2026-11-01" as a local date (not UTC). */
export const parseDate = (iso: string) => {
  if (iso.length > 10) return new Date(iso);
  const [y, m, d] = iso.split('-').map(Number);
  return new Date(y!, m! - 1, d);
};

/** "01/11" */
export const formatDm = (iso: Date | string) => {
  const d = typeof iso === 'string' ? parseDate(iso) : iso;
  return `${pad(d.getDate())}/${pad(d.getMonth() + 1)}`;
};

/** "Thứ 7, 01/11" */
export const formatWeekdayDate = (iso: Date | string) => {
  const d = typeof iso === 'string' ? parseDate(iso) : iso;
  return `${WEEKDAYS[d.getDay()]}, ${formatDm(d)}`;
};

/** "Thứ 7 01/11 – CN 02/11" */
export const formatDateRange = (start?: null | string, end?: null | string) => {
  if (!start) return 'Chưa chọn ngày';
  const s = parseDate(start);
  const label = `${WEEKDAYS_SHORT[s.getDay()]} ${formatDm(s)}`;
  if (!end || end === start) return label;
  const e = parseDate(end);
  return `${label} – ${WEEKDAYS_SHORT[e.getDay()]} ${formatDm(e)}`;
};

/** "20:41" */
export const formatTime = (iso: string) => {
  const d = new Date(iso);
  return `${pad(d.getHours())}:${pad(d.getMinutes())}`;
};

const startOfDay = (d: Date) =>
  new Date(d.getFullYear(), d.getMonth(), d.getDate());

/** Whole days from today to `iso` (negative in the past). */
export const daysFromToday = (iso: string) =>
  Math.round(
    (startOfDay(parseDate(iso)).getTime() - startOfDay(new Date()).getTime()) /
      86_400_000
  );

/** `yyyy-mm-dd`, this many days from today in the user's own time zone. */
export const dateAfter = (days: number) => {
  const date = new Date();
  date.setDate(date.getDate() + days);
  return date.toLocaleDateString('sv-SE');
};

/** An invitation or link lasts to the end of the chosen day, at most 30 days. */
export const expiryAt = (date: string) =>
  new Date(
    Math.min(
      new Date(`${date}T23:59:59`).getTime(),
      Date.now() + 30 * 86_400_000 - 60_000
    )
  ).toISOString();

/** Chat day separator: "Hôm nay", "Hôm qua", "Thứ 7, 01/11". */
export const formatDayLabel = (iso: string) => {
  const diff = daysFromToday(iso);
  if (diff === 0) return 'Hôm nay';
  if (diff === -1) return 'Hôm qua';
  return formatWeekdayDate(new Date(iso));
};

/** Sidebar timestamps: time today, otherwise "dd/mm". */
export const formatShortTimestamp = (iso: string) =>
  daysFromToday(iso) === 0 ? formatTime(iso) : formatDm(new Date(iso));

/** "5 phút trước", "2 giờ trước", "3 ngày trước" */
export const formatRelative = (iso: string) => {
  const minutes = Math.round((Date.now() - new Date(iso).getTime()) / 60_000);
  if (minutes < 1) return 'Vừa xong';
  if (minutes < 60) return `${minutes} phút trước`;
  const hours = Math.round(minutes / 60);
  if (hours < 24) return `${hours} giờ trước`;
  return `${Math.round(hours / 24)} ngày trước`;
};

/** "Hết hạn sau 2 ngày" / "Đã hết hạn 20/10" */
export const formatExpiry = (iso: string) => {
  const days = daysFromToday(iso);
  if (days < 0) return `Đã hết hạn ${formatDm(new Date(iso))}`;
  if (days === 0) return 'Hết hạn hôm nay';
  return `Hết hạn sau ${days} ngày`;
};

export const formatBytes = (bytes: number) =>
  bytes >= 1_048_576
    ? `${(bytes / 1_048_576).toFixed(1).replace('.', ',')} MB`
    : `${Math.round(bytes / 1024)} KB`;

/** "Chào Khánh": Vietnamese names put the given name last. */
export const givenName = (fullName: string) =>
  fullName.trim().split(/\s+/).pop() ?? fullName;

export const todayLabel = () => formatWeekdayDate(new Date());

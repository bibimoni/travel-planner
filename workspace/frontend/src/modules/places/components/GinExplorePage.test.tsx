import { it, vi, expect, describe, beforeEach } from 'vitest';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor, fireEvent } from '@testing-library/react';

import { GinExplorePage } from './GinExplorePage';

const { get } = vi.hoisted(() => ({ get: vi.fn() }));
vi.mock('@/shared/lib/api', async original => ({
  ...(await original<object>()),
  api: { get },
}));
vi.mock('@/shared/components/LazyLeafletMap', () => ({
  LazyLeafletMap: ({ others }: { others: unknown[] }) => (
    <output>{others.length} chấm</output>
  ),
}));

const at = { lat: 21.03, lon: 105.85 };
const PLACES = [
  { ...at, id: 'b', base: true, name: 'Khách sạn (base)' },
  {
    ...at,
    id: '1',
    province: 'Hà Nội',
    category: 'leisure',
    name: 'Cầu Thê Húc',
    windows: [{ openMinute: 600, closeMinute: 1260 }],
  },
  {
    ...at,
    id: '2',
    category: 'culture',
    province: 'Đà Nẵng',
    name: 'Bảo tàng Phụ nữ',
    windows: [{ openMinute: 510, closeMinute: 1020 }],
  },
];

const open = () =>
  render(
    <QueryClientProvider client={new QueryClient()}>
      <GinExplorePage />
    </QueryClientProvider>
  );

describe('GinExplorePage', () => {
  beforeEach(() => {
    get.mockReset();
    get.mockResolvedValue(PLACES);
  });

  it('asks only for the places when no trip is given', async () => {
    open();
    await screen.findByText('Cầu Thê Húc');
    expect(get.mock.calls.map(([url]) => url)).toEqual(['/map/places']);
  });

  it('narrows the list and the map without accents, then clears', async () => {
    open();
    await screen.findByText('Cầu Thê Húc');
    const search = screen.getByLabelText('Tìm địa điểm');
    fireEvent.change(search, { target: { value: 'the huc' } });
    await waitFor(() => screen.getByText('1 chấm'));
    expect(screen.queryByText('Bảo tàng Phụ nữ')).toBeNull();

    fireEvent.change(search, { target: { value: 'zzz' } });
    fireEvent.click(await screen.findByText('Xoá bộ lọc'));
    await waitFor(() => screen.getByText('2 chấm'));
  });

  it('filters by kind of place', async () => {
    open();
    fireEvent.click(await screen.findByRole('button', { name: /Văn hoá/ }));
    await waitFor(() => screen.getByText('1 địa điểm'));
    expect(screen.queryByText('Cầu Thê Húc')).toBeNull();
  });

  it('filters by province and never measures from Hồ Gươm', async () => {
    open();
    await screen.findByText('Cầu Thê Húc');
    expect(screen.queryByText(/Hồ Gươm/)).toBeNull();
    const where = screen.getByRole('combobox', { name: 'Tỉnh, thành phố' });
    expect(where.textContent).toBe('Toàn quốc (2)');
    fireEvent.keyDown(where, { key: 'ArrowDown' });
    fireEvent.click(await screen.findByText('Đà Nẵng (1)'));
    await waitFor(() => screen.getByText('1 chấm'));
    expect(screen.queryByText('Cầu Thê Húc')).toBeNull();
    expect(screen.getByText('Bảo tàng Phụ nữ')).toBeTruthy();
  });

  it('returns to the row when the detail is closed', async () => {
    open();
    const row = (await screen.findByText('Cầu Thê Húc')).closest('button')!;
    fireEvent.click(row);
    expect(row.getAttribute('aria-pressed')).toBe('true');
    fireEvent.click(screen.getAllByLabelText('Đóng chi tiết địa điểm')[0]!);
    expect(row.getAttribute('aria-pressed')).toBe('false');
    expect(document.activeElement).toBe(row);
  });
});

import { it, expect } from 'vitest';

import { proposalOf } from './MessageItem';

it('reads which proposal a notice of the server is about', () => {
  const notice = proposalOf(
    'Trần Bình đề xuất điều chỉnh lịch trình: Bỏ Tháp Rùa. Trưởng nhóm xem và áp dụng tại /trips/60a74da1-56c2-4763-afcd-35b1498a3c6e/live?adjustment=0c2f-1a'
  );
  expect(notice?.slice(1)).toEqual([
    'Trần Bình đề xuất điều chỉnh lịch trình: Bỏ Tháp Rùa.',
    '0c2f-1a',
  ]);
  expect(proposalOf('Chuyến đi đã kết thúc.')).toBeNull();
});

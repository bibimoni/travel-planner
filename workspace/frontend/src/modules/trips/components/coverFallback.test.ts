import { it, expect, describe } from 'vitest';

import { destinationPhoto } from './coverFallback';

describe('destinationPhoto', () => {
  it.each([
    ['Đà Lạt 3 ngày 2 đêm', 'da-lat'],
    ['Hội An dịp lễ', 'hoi-an'],
    ['đi SAPA', 'sa-pa'],
    ['Huế', 'dai-noi-hue'],
  ])('%s', (name, photo) =>
    expect(destinationPhoto(name)).toBe(`/images/places/${photo}.jpg`)
  );

  it('matches whole words only', () => {
    expect(destinationPhoto('Thuê xe đi chơi')).toBeNull();
    expect(destinationPhoto('Trip3')).toBeNull();
  });

  it('keeps one photo per trip', () =>
    expect(destinationPhoto('Hà Nội', 'a1')).toBe(
      destinationPhoto('Hà Nội', 'a1')
    ));
});

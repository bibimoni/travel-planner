import { join } from 'node:path';
import { it, expect } from 'vitest';
import { readdirSync, readFileSync } from 'node:fs';
import { render, screen } from '@testing-library/react';

import { ROUTES } from '@/shared/constants/routes';

import { LegalLink } from './LegalLink';

it('opens the right section in a new tab', () => {
  render(<LegalLink doc='privacy' section='ai-thay-gi' />);
  const link = screen.getByRole('link', { name: 'Chính sách quyền riêng tư' });
  expect(link).toHaveAttribute('href', `${ROUTES.LEGAL.PRIVACY}#ai-thay-gi`);
  expect(link).toHaveAttribute('target', '_blank');
});

it('only points at sections the documents have', () => {
  const pages = {
    terms: readFileSync(join('public', ROUTES.LEGAL.TERMS), 'utf8'),
    privacy: readFileSync(join('public', ROUTES.LEGAL.PRIVACY), 'utf8'),
  };
  const used = readdirSync('src', { recursive: true, encoding: 'utf8' })
    .filter(file => file.endsWith('.tsx') && !file.endsWith('.test.tsx'))
    .flatMap(file => [
      ...readFileSync(join('src', file), 'utf8').matchAll(
        /<LegalLink[^>]*doc='(terms|privacy)'[^>]*section='([^']+)'/g
      ),
    ]);
  expect(used.length).toBeGreaterThan(0);
  for (const [, doc, section] of used)
    expect(pages[doc as keyof typeof pages]).toContain(`id="${section}"`);
});

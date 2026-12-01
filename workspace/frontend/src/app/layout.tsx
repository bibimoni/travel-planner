import type { Metadata } from 'next';

import { inter } from '@/styles/fonts';

import { Providers } from './providers';

import './globals.css';

export const metadata: Metadata = {
  icons: { icon: '/images/logo.png' },
  title: {
    default: 'HarmoTrek',
    template: '%s · HarmoTrek',
  },
  description:
    'Lên kế hoạch du lịch nhóm cùng AI: hội thoại, phương án lịch trình hợp ý mọi người và sổ chi tiêu chung.',
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang='vi' data-scroll-behavior='smooth'>
      <body className={`${inter.variable} font-sans antialiased`}>
        <Providers>{children}</Providers>
      </body>
    </html>
  );
}

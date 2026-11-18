import type { Metadata } from 'next';

import { geistMono, geistSans } from '@/styles/fonts';

import { Providers } from './providers';

import './globals.css';

export const metadata: Metadata = {
  description: 'Description of the app',
  title: {
    default: 'App Name',
    template: '%s | App Name',
  },
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang='en'>
      <body
        className={`${geistSans.variable} ${geistMono.variable} antialiased`}
      >
        <Providers>{children}</Providers>
      </body>
    </html>
  );
}

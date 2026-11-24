import type { NextConfig } from 'next';

const nextConfig: NextConfig = {
  turbopack: {
    resolveAlias: {
      // MSW (src/mocks) runs only in the browser; see src/mocks/server-stub.ts.
      'msw/browser': {
        browser: 'msw/browser',
        default: './src/mocks/server-stub.ts',
      },
    },
  },
};

export default nextConfig;

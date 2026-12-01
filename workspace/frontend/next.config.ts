import type { NextConfig } from 'next';

const nextConfig: NextConfig = {
  // Self-contained server bundle (.next/standalone) for the Docker image.
  output: 'standalone',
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

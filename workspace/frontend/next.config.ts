import type { NextConfig } from 'next';

const nextConfig: NextConfig = {
  // Self-contained server bundle (.next/standalone) for the Docker image.
  output: 'standalone',
  // Without Nginx in front (pnpm dev), forward /api to the stack so cookies stay same-origin.
  async rewrites() {
    const target = process.env.API_PROXY_TARGET;
    return target
      ? [{ source: '/api/:path*', destination: `${target}/api/:path*` }]
      : [];
  },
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

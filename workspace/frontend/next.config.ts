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
  // Keep Gin and Synapse same-origin when Next runs outside the Compose stack.
  async rewrites() {
    const target = process.env.API_PROXY_TARGET;
    return target
      ? ['/api', '/_matrix', '/_synapse/client'].map(path => ({
          source: `${path}/:path*`,
          destination: `${target}${path}/:path*`,
        }))
      : [];
  },
};

export default nextConfig;

import type { NextConfig } from 'next';

import { resolve } from 'node:path';

const nextConfig: NextConfig = {
  // Self-contained server bundle (.next/standalone) for the Docker image.
  output: 'standalone',
  // Synapse distinguishes paths such as /pushrules/ from /pushrules.
  skipTrailingSlashRedirect: Boolean(process.env.API_PROXY_TARGET),
  webpack(config, { isServer }) {
    if (isServer) {
      config.resolve.alias['msw/browser$'] = resolve(
        'src/mocks/server-stub.ts'
      );
    }
    return config;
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
  // Keep Gin and Synapse same-origin when Next runs outside the Compose stack.
  async rewrites() {
    const target = process.env.API_PROXY_TARGET;
    if (!target) return [];
    return [
      {
        source: '/_matrix/client/:version/pushrules/',
        destination: `${target}/_matrix/client/:version/pushrules/`,
      },
      ...['/api', '/_matrix', '/_synapse/client'].map(path => ({
        source: `${path}/:path*`,
        destination: `${target}${path}/:path*`,
      })),
    ];
  },
};

export default nextConfig;

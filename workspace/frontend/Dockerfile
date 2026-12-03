# Next.js web app, standalone output (https://nextjs.org/docs/app/getting-started/deploying#docker).
FROM node:22-alpine AS deps
WORKDIR /app
RUN npm install -g pnpm@10
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
# HUSKY=0: the "prepare" script installs git hooks, which needs the repo's .git.
RUN HUSKY=0 pnpm install --frozen-lockfile

FROM node:22-alpine AS build
WORKDIR /app
RUN npm install -g pnpm@10
COPY --from=deps /app/node_modules ./node_modules
COPY . .
# NEXT_PUBLIC_* are inlined at build time; compose.yaml passes them as build args.
ARG NEXT_PUBLIC_API_URL=/api/v1
ARG NEXT_PUBLIC_API_MOCKING=off
ARG NEXT_PUBLIC_TERMS_VERSION=2026-01-01
ARG NEXT_PUBLIC_MATRIX_HOMESERVER_URL=
ARG NEXT_PUBLIC_GRAFANA_URL=/grafana
ENV NEXT_PUBLIC_API_URL=$NEXT_PUBLIC_API_URL \
    NEXT_PUBLIC_API_MOCKING=$NEXT_PUBLIC_API_MOCKING \
    NEXT_PUBLIC_TERMS_VERSION=$NEXT_PUBLIC_TERMS_VERSION \
    NEXT_PUBLIC_MATRIX_HOMESERVER_URL=$NEXT_PUBLIC_MATRIX_HOMESERVER_URL \
    NEXT_PUBLIC_GRAFANA_URL=$NEXT_PUBLIC_GRAFANA_URL \
    NEXT_TELEMETRY_DISABLED=1
RUN pnpm build

FROM node:22-alpine
WORKDIR /app
ENV NODE_ENV=production
RUN addgroup -S nextjs && adduser -S nextjs -G nextjs
COPY --from=build --chown=nextjs:nextjs /app/.next/standalone ./
COPY --from=build --chown=nextjs:nextjs /app/.next/static ./.next/static
# Standalone output leaves public/ out: images, legal pages and the MSW worker live there.
COPY --from=build --chown=nextjs:nextjs /app/public ./public
USER nextjs
EXPOSE 3000
CMD ["node", "server.js"]

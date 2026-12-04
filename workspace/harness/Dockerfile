FROM node:22-alpine AS build
WORKDIR /sandbox
COPY package.json package-lock.json tsconfig.json ./
RUN npm ci --ignore-scripts
COPY src ./src
COPY test ./test
RUN npm run build && npm prune --omit=dev --ignore-scripts

FROM node:22-alpine
RUN apk add --no-cache curl \
 && mkdir -p /sandbox && chown 1000:1000 /sandbox
WORKDIR /sandbox
COPY --from=build --chown=1000:1000 /sandbox/node_modules ./node_modules
COPY --from=build --chown=1000:1000 /sandbox/dist ./dist
USER 1000:1000
# Outbound-only: no listener or published port; config/harness is mounted read-only.
CMD ["node", "/sandbox/dist/src/index.js"]

# Stub Harness image: the shape the real Harness will ship in (ticket 03), inside OpenShell.
# uid 1000 matches process.run_as_user in config/openshell/policy.yaml; OpenShell refuses a
# sandbox whose image cannot be used by that identity (WORKDIR must be writable by it).
FROM node:22-alpine

RUN apk add --no-cache curl \
 && mkdir -p /sandbox \
 && chown 1000:1000 /sandbox

WORKDIR /sandbox
USER 1000:1000

COPY --chown=1000:1000 stub.mjs /sandbox/stub.mjs

EXPOSE 8080
CMD ["node", "/sandbox/stub.mjs"]

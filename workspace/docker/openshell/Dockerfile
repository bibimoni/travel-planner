# One-shot provisioner: creates the Harness sandbox, so `docker compose up -d` alone leaves a
# Ready sandbox instead of only the gateway. The gateway image ships only the gateway binary, so
# the CLI is fetched here, pinned to the same 0.1.12 release and verified against its checksum.
FROM alpine:3.25

ARG OPENSHELL_VERSION=0.1.12
ARG OPENSHELL_SHA256_AARCH64=8eb74835466f39ca82d053462441680704b858410eacc42a9d5d9b735ea9f6bd
ARG OPENSHELL_SHA256_X86_64=c7a405a031cd2900d04a6489980a01653b6adac003b821dba0d5cc0e46240b5d

RUN apk add --no-cache curl \
 && arch=$(uname -m) \
 && case "$arch" in \
      aarch64) sha=$OPENSHELL_SHA256_AARCH64 ;; \
      x86_64)  sha=$OPENSHELL_SHA256_X86_64 ;; \
      *) echo "unsupported architecture: $arch" >&2; exit 1 ;; \
    esac \
 && url="https://github.com/NVIDIA/OpenShell/releases/download/v${OPENSHELL_VERSION}/openshell-${arch}-unknown-linux-musl.tar.gz" \
 && curl -fsSL "$url" -o /tmp/openshell.tgz \
 && echo "${sha}  /tmp/openshell.tgz" | sha256sum -c - \
 && tar -xzf /tmp/openshell.tgz -C /usr/local/bin openshell \
 && rm /tmp/openshell.tgz \
 && openshell --version

COPY provision.sh /usr/local/bin/provision.sh
ENTRYPOINT ["/usr/local/bin/provision.sh"]

# One-shot provisioner: creates the Harness sandbox, so `docker compose up -d` alone leaves a
# Ready sandbox instead of only the gateway. The gateway image ships only the gateway binary, so
# the CLI is fetched here, pinned to the same 0.1.11 release and verified against its checksum.
FROM alpine:3.22

ARG OPENSHELL_VERSION=0.1.11
ARG OPENSHELL_SHA256_AARCH64=d1aa7dc4c729ca40eece0491405120c545bc3e23150623a76c53ac3711e007b8
ARG OPENSHELL_SHA256_X86_64=2e967c253b3dcd1a2e8a46d1fba87204e47959c3afa4bea5bd53d48e57481c00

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

# Rust worker: build the solver offline from the pinned lockfile, run a slim image.
FROM rust:1.100-slim-trixie AS build
WORKDIR /src
COPY Cargo.toml Cargo.lock ./
# Cache the dependency build before the sources change.
RUN mkdir src && printf 'fn main() {}\n' > src/main.rs && cargo build --release --locked && rm -rf src
COPY src ./src
RUN cargo build --release --locked

FROM debian:trixie-slim
# CA roots are not needed (Redis only), but tzdata is: the job carries absolute minutes.
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/*
COPY --from=build /src/target/release/harmotrek-worker /usr/local/bin/harmotrek-worker
RUN useradd --system --uid 10001 worker
USER 10001
ENTRYPOINT ["harmotrek-worker"]
CMD ["--config", "/config/worker/config.yaml"]

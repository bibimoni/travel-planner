# Workspace

- Run `docker compose` from this folder: `compose.yaml`, secrets in `.env` (copy `.env.example`), runtime config per service in `config/<service>/` mounted read-only, images without their own app folder in `docker/`.
- Before touching `server/`, read `server/AGENTS.md`.

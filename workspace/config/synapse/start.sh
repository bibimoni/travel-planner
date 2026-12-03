#!/bin/sh
# Start Synapse with the committed config plus secrets from the environment.
#  1. Substitute ${NAME} placeholders in homeserver.yaml into a private copy (/tmp, not a volume).
#     Fails if a placeholder has no value.
#  2. Generate the signing key on first start.
#  3. Run as the unprivileged synapse user (UID 991), as the official image does.
set -eu

mkdir -p /tmp/synapse
python3 - /config/synapse/homeserver.yaml /tmp/synapse/homeserver.yaml <<'PY'
import os, re, sys
src, dst = sys.argv[1], sys.argv[2]
text = open(src, encoding="utf-8").read()
missing = sorted({m for m in re.findall(r"\$\{([A-Z0-9_]+)\}", text) if not os.environ.get(m)})
if missing:
    sys.exit("synapse: missing secrets in environment: " + ", ".join(missing))
open(dst, "w", encoding="utf-8").write(re.sub(r"\$\{([A-Z0-9_]+)\}", lambda m: os.environ[m.group(1)], text))
PY
chmod 0640 /tmp/synapse/homeserver.yaml
chown -R 991:991 /tmp/synapse /data

gosu 991:991 python3 -m synapse.app.homeserver --config-path /tmp/synapse/homeserver.yaml --generate-keys
exec gosu 991:991 python3 -m synapse.app.homeserver --config-path /tmp/synapse/homeserver.yaml

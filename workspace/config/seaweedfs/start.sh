#!/bin/sh
# SeaweedFS single node with the S3 gateway and a metrics port for Alloy.
# The S3 identity file holds credentials, so it is rendered from .env at start into /tmp
# instead of being committed to config/.
set -eu

cat > /tmp/s3.json <<EOF
{
  "identities": [
    {
      "name": "harmotrek-api",
      "credentials": [{ "accessKey": "${S3_ACCESS_KEY}", "secretKey": "${S3_SECRET_KEY}" }],
      "actions": ["Admin", "Read", "Write", "List", "Tagging"]
    }
  ]
}
EOF

exec weed server \
  -dir=/data \
  -ip.bind=0.0.0.0 \
  -master.volumeSizeLimitMB=1024 \
  -volume.max=0 \
  -s3 -s3.port=8333 -s3.config=/tmp/s3.json \
  -metricsPort=9324

#!/bin/bash
set -euo pipefail

TEMP_NAME=$(openssl rand -hex 16)

echo 'copy bin'
scp ./bin/bb-stats "${BB_REMOTE_HOST}:${BB_REMOTE_DIR}/${TEMP_NAME}"

echo 'updte bin and restart'
ssh "${BB_REMOTE_HOST}" << EOF
  set -e
  chmod +x "${BB_REMOTE_DIR}/${TEMP_NAME}"
  mv "${BB_REMOTE_DIR}/${TEMP_NAME}" "${BB_REMOTE_DIR}/bb-stats"
  sudo systemctl restart "${BB_REMOTE_SERVICE}"
EOF

echo 'done dodone'

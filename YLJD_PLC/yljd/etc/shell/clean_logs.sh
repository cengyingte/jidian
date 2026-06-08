#!/usr/bin/env sh
set -eu

RETENTION_DAYS="${RETENTION_DAYS:-3}"
LOG_DIR="${LOG_DIR:-}"

if [ -z "${LOG_DIR}" ]; then
  SCRIPT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
  if [ -d "${SCRIPT_DIR}/../logs" ]; then
    LOG_DIR="${SCRIPT_DIR}/../logs"
  elif [ -d "/app/etc/logs" ]; then
    LOG_DIR="/app/etc/logs"
  elif [ -d "/etc/logs" ]; then
    LOG_DIR="/etc/logs"
  else
    exit 0
  fi
fi

if [ ! -d "${LOG_DIR}" ]; then
  exit 0
fi

ARCHIVE_DIR="${LOG_DIR}/archive"
mkdir -p "${ARCHIVE_DIR}"

find "${LOG_DIR}" -maxdepth 1 -type f -name "*.log*" ! -name "log.log" -print | while IFS= read -r f; do
  base="$(basename -- "${f}")"
  if [ -e "${ARCHIVE_DIR}/${base}" ]; then
    mv -f -- "${f}" "${ARCHIVE_DIR}/${base}.$(date +%s)"
  else
    mv -f -- "${f}" "${ARCHIVE_DIR}/"
  fi
done

find "${ARCHIVE_DIR}" -type f -name "*.log*" -mtime "+${RETENTION_DAYS}" -print -delete

#!/usr/bin/env bash
# redact <file...>: strip 12-digit AWS account IDs, access keys, bearer tokens, the public IP and long secrets in place.
redact() {
  local ip
  ip="$(curl -s --max-time 5 https://checkip.amazonaws.com 2>/dev/null | tr -d '[:space:]')"
  for f in "$@"; do
    [ -f "$f" ] || continue
    sed -E -i \
      -e 's/[0-9]{12}/<ACCOUNT_ID>/g' \
      -e 's/(AKIA|ASIA)[A-Z0-9]{16}/<ACCESS_KEY>/g' \
      -e 's/(Bearer |token=|password=|secret=)[A-Za-z0-9._-]{12,}/\1<REDACTED>/Ig' \
      -e 's#(/t/[cos]/)[A-Za-z0-9._-]{20,}#\1<TOKEN>#g' \
      "$f"
    [ -n "$ip" ] && sed -i "s/${ip//./\\.}/<PUBLIC_IP>/g" "$f"
  done
  return 0
}

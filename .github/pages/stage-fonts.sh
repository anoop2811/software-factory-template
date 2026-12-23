#!/usr/bin/env bash
# Run in the disposable Pages root. Decision 219, docs/DECISION_LOG.md:10026.
set -euo pipefail

if [[ -e .git || ! -f CNAME || ! -f site-assets/fonts/faces.css ]]; then
  echo 'Run stage-fonts.sh only in the exported Pages root.' >&2
  exit 1
fi

scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT

# Stage the pair together. A transfer failure leaves the system stacks intact.
fetch() {
  local name=$1 url=$2 digest=$3
  if ! curl -q --proto '=https' --fail --silent --show-error --retry 2 --retry-max-time 30 \
      --max-time 15 --max-filesize 131072 --output "$scratch/$name" "$url"; then
    echo "::warning::Webfont unavailable ($name). Using system fonts." >&2
    exit 0
  fi
  (cd "$scratch" && printf '%s  %s\n' "$digest" "$name" | sha256sum -c -)
}

fetch dmsans.woff2 \
  'https://fonts.gstatic.com/s/dmsans/v17/rP2Yp2ywxg089UriI5-g4vlH9VoD8Cmcqbu0-K6z9mXg.woff2' \
  468d56b6b25b05b70190b6c233d773f6f1770e8579827ce022a57f03fa8002fb
fetch newsreader.woff2 \
  'https://fonts.gstatic.com/s/newsreader/v26/cY9kfjOCX1hbuyalUrK439vogqC9yFZCYg7oRZaLP4obnf7fTXglsMwaT9ZHFjSShVCjzSY.woff2' \
  cb87489bd0c7cfa23e77b4cad665df386e71e630e168d77b98f086e3bd60a9f2

cp "$scratch/"*.woff2 site-assets/fonts/
cat site-assets/fonts/faces.css >> site-assets/site.css

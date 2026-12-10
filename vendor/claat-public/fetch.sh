#!/usr/bin/env bash
# Re-download the claat-public assets that exported codelabs load from Google's CDN.
set -euo pipefail
cd "$(dirname "$0")"
BASE=https://storage.googleapis.com/claat-public
for f in codelab-elements.css codelab-elements.js custom-elements.min.js native-shim.js prettify.js; do
  curl -fsSL -o "$f" "$BASE/$f"
done
shasum -a 256 *.css *.js > SHA256SUMS
echo "Fetched $(date -u +%Y-%m-%d)"

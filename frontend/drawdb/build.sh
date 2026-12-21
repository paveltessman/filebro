#!/bin/sh
# Upstream drawdb-io/drawdb a72a92dfa6bf6d0a732d05a3d70eeb83fb19b7ef
set -eu
here=$(cd "$(dirname "$0")" && pwd)
dest="$here/../../web/assets/drawdb"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cd "$work"
tar xzf "$here/upstream.tar.gz"
cp -R "$here/overlay/." .
patch -s -p1 < "$here/controls.patch"
cp "$here/controls.patch" .
tar czf source.tar.gz src public *.json *.js LICENSE README.md index.html controls.patch
npm ci --ignore-scripts --no-audit --no-fund
node --test src/utils/filebroMerge.test.js
npm run build -- --base /assets/drawdb/
mkdir -p "$dest/assets"
cp dist/assets/* "$dest/assets/"
cp dist/index.html "$dest/editor.html"
cp source.tar.gz LICENSE "$dest/"
for asset in "$dest"/assets/*; do
  if [ ! -f "dist/assets/${asset##*/}" ]; then rm "$asset"; fi
done

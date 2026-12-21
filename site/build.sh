#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
out=dist/pages
mkdir -p "$out"
cp site/{index.html,style.css,demo.js} docs/assets/{dashboard,modern,banner}.webp web/public/{waystone.svg,licenses.txt} web/src/scenery.webp "$out/"
cp web/node_modules/@fontsource/jersey-10/files/jersey-10-latin-400-normal.woff2 "$out/jersey.woff2"
cp web/node_modules/@fontsource-variable/inter/files/inter-latin-wght-normal.woff2 "$out/inter.woff2"

#!/usr/bin/env bash
set -e
mkdir -p data
curl -f -o https://dumps.wikimedia.org/eswikibooks/latest/eswikibooks-latest-pages-articles.xml.bz2
bunzip2 -f data/wikilibros.xml.bz2
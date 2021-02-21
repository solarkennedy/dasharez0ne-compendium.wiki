#!/usr/bin/env bash
for f in macros/*.md
do
  id=$(basename $f | cut -f 1 -d '.')
  (echo "id: $id"; gsed '1d;/---/,$d' $f) | sed 's/^/  /g' | sed 's/  id:/- id:/g'
done | pv > out.yaml
pv out.yaml | ruby -ryaml -rjson -e 'puts(YAML.load(ARGF.read).to_json)' > data.json

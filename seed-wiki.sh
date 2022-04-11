#!/usr/bin/env bash
set -vx
set -o pipefail

function is_dupe() {
  url=$1
  base=$(greadlink -f archive/$(echo $url | sed 's|https://\(.*\)?format.*|\1|').jpg)
  if ! [[ -f $base ]]; then
    echo "'$base' doesn't exist for $url. Did you run make mirror?"
    return 1
  fi
  out=$(findimagedupes -f dupes.fingerprint --new $base | tr ' ' '\n' | grep -v $base)
  if [[ $? -eq 1 ]]; then
    return 1
  fi
  echo "return $?. Out: $out"
  example=$(echo "$out" | head -n1)
  if [[ "$example" == "" ]]; then
    return 1
  fi
  filename=$(basename -- "$example")
  extension="${filename##*.}"
  filename="${filename%.*}"
  if grep $(basename "$filename") *.yaml; then
    echo "Found dupe!"
    return 0
  fi
  return 1
}

function embiggen {
  echo "$1" | sed 's/\.jpg$/\?format=jpg\&name=large/'
}

IFS="
"
LINE=1
for tweet in `cat dasharez0ne.tweets.json`; do
  let LINE=$LINE+1

  id=$(echo "$tweet" | jq .created_at | xargs gdate '+%s' --date )
  if [[ $? -ne 0 ]]; then
    echo ""
    echo "Couldn't parse this tweet?:"
    echo "$tweet"
  elif [[ -f "macros/${id}.md" ]] || [[ -f "macros/${id}.ignore" ]]; then
    echo -n "."
    continue
  else
    original_text="$(echo "$tweet" | jq .text)"
    image="$(echo "$tweet" | jq -r .entities.media[0].media_url_https)"
    if [[ "$image" == "null" ]]; then
      echo -n "i"
      touch macros/${id}.ignore
      git add macros/${id}.ignore
      continue
    fi
    image=$(embiggen $image)
    url="$(echo "$tweet" | jq -r .entities.media[0].url)"
    if is_dupe "$image"; then
      echo -n "D"
      echo "---
original_text: "$original_text"
url: "$url"
tags:
  - dupe
image: "$image"
caption: ""
---
![]($image)
" > macros/${id}.md
      git add macros/${id}.md
    else
      echo -n "N"
      echo "---
original_text: "$original_text"
url: "$url"
tags:
  - untagged
  - uncaptioned
image: "$image"
caption: |
  Please caption me as close to verbatium as possible. This is yaml so indent with two spaces on each line.
---
![]($image)
" > macros/${id}.md
    fi
  fi
done
echo ""

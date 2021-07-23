#!/usr/bin/env bash
for url in `cat $1`; do
  file=${url#http://}
  if ! [[ -f $file ]]; then
    wget --mirror $url
  fi
done

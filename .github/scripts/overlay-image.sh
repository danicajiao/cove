#!/usr/bin/env bash
# Reads or sets one image's tag in a kustomize overlay's `images:` list, for
# cd-services.yml.
#
#   overlay-image.sh get <kustomization.yaml> <package>
#   overlay-image.sh set <kustomization.yaml> <package> <tag>
#
# <package> is the image name under us-central1-docker.pkg.dev/cove-6a685/services/
# (cove-api, cove-migrate, ...). An entry looks like:
#
#     - name: us-central1-docker.pkg.dev/cove-6a685/services/cove-api
#       newTag: sha-<commit>
#
# `get` prints the tag, or `digest:<sha256>` when the entry pins a digest.
# `set` replaces the entry's newTag or digest line with `newTag: <tag>`, so a
# digest pin becomes a tag. Both exit 1 when the overlay has no entry for the
# package, or the entry has neither line.
set -euo pipefail

registry=us-central1-docker.pkg.dev/cove-6a685/services

usage() { echo "usage: $0 get <file> <package> | set <file> <package> <tag>" >&2; exit 2; }
[ $# -ge 3 ] || usage
cmd=$1 file=$2 pkg=$3
[ -f "$file" ] || { echo "no such file: $file" >&2; exit 1; }

case $cmd in
  get)
    [ $# -eq 3 ] || usage
    out=$(awk -v n="$registry/$pkg" '
      $0 ~ "^[[:space:]]*- name: " n "[[:space:]]*$" {f=1; next}
      f && /^[[:space:]]*#/ {next}
      f && $1 == "newTag:" {print $2; found=1; exit}
      f && $1 == "digest:" {print "digest:" $2; found=1; exit}
      f {exit}
      END {exit found ? 0 : 1}' "$file") || { echo "no newTag or digest for $pkg in $file" >&2; exit 1; }
    echo "$out"
    ;;
  set)
    [ $# -eq 4 ] || usage
    tag=$4
    tmp=$(mktemp)
    awk -v n="$registry/$pkg" -v t="$tag" '
      $0 ~ "^[[:space:]]*- name: " n "[[:space:]]*$" {f=1; print; next}
      f && /^[[:space:]]*#/ {print; next}
      f && ($1 == "newTag:" || $1 == "digest:") {
        match($0, /^[[:space:]]*/); print substr($0, 1, RLENGTH) "newTag: " t; f=0; done=1; next
      }
      f {f=0}
      {print}
      END {exit done ? 0 : 1}' "$file" > "$tmp" || { rm -f "$tmp"; echo "no newTag or digest for $pkg in $file" >&2; exit 1; }
    cat "$tmp" > "$file"
    rm -f "$tmp"
    ;;
  *) usage ;;
esac

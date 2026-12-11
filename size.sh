#!/bin/bash

# size.sh measures how much each driver adds to the size of the usql binary.
#
# It builds usql three ways: with every driver, with no driver (no_drivers),
# and for each driver twice. The build of the driver alone, with no_drivers
# and its tag, less the build with no driver, is what the driver adds. That
# includes its dbmeta model and its transit grammar, which a build links only
# with a driver. The build with every driver less the build with only that
# driver left out, through its no_<tag> tag, is what removing the driver saves.
# Two drivers that share a module, a model or a grammar each save only what the
# other does not also use, so the savings do not add up to the size of the
# binary. The charts feature is measured in the same way.
#
# Last, it splits the build with no driver by module, from the sizes of the
# symbols of an unstripped build. That split is an estimate. What no symbol
# names, such as the tables of the runtime and the line tables of each
# function, has a row of its own.
#
# The builds are stripped, as build.sh strips a release.

set -e

SRC=$(realpath $(cd -P "$(dirname "${BASH_SOURCE[0]}")" && pwd))
OUT=

OPTIND=1
while getopts "o:h" opt; do
case "$opt" in
  o) OUT=$OPTARG ;;
  h)
    cat <<END
usage: size.sh [-o FILE]

Measures what each driver adds to a stripped build of usql, and splits the
build with no driver by module.

  -o FILE   also write the tables to FILE
END
    exit 0
  ;;
  *) exit 1 ;;
esac
done

DIR=$(mktemp -d)
trap 'rm -rf "$DIR"' EXIT

# the tags that build.sh uses for a release
TAGS=$("$SRC/build.sh" -T)

build() {
  (cd "$SRC" && go build -o "$DIR/usql" -trimpath -ldflags='-s -w' -tags "$1" .)
  stat -c %s "$DIR/usql"
}

# each driver and feature that gen.go writes a file for in internal
tags() {
  for f in "$SRC"/internal/*.go; do
    grep -q '^//go:build (!no_drivers ||' "$f" && basename "$f" .go
  done
}

mib() {
  printf '%.1f' "$(echo "$1/1048576" | bc -l)"
}

FULL=$(build "$TAGS")
BASE=$(build "$TAGS no_drivers")

ROWS=()
for tag in $(tags); do
  alone=$(build "$TAGS no_drivers $tag")
  left=$(build "$TAGS no_$tag")
  ROWS+=("$((alone - BASE)) $((FULL - left)) $tag")
done

# the build with no driver, unstripped, for the sizes of its symbols
(cd "$SRC" && go build -o "$DIR/base" -trimpath -tags "$TAGS no_drivers" .)

{
  printf 'build with every driver: %s MiB, stripped, %s\n' "$(mib $FULL)" "$(cd "$SRC" && go version)"
  printf 'build with no driver: %s MiB, stripped\n\n' "$(mib $BASE)"
  printf '%10s  %10s  %s\n' 'MiB added' 'MiB saved' 'driver or feature'
  printf '%s\n' "${ROWS[@]}" | sort -rn | while read added saved tag; do
    printf '%10s  %10s  %s\n' "$(mib $added)" "$(mib $saved)" "$tag"
  done
  printf '\n%10s  %s\n' 'MiB' 'module, in the build with no driver'
  # a module is the longest module path of the build that the package of a
  # symbol starts with, and the standard library is any package whose first
  # element has no dot. A symbol in .bss or .noptrbss takes no space in the
  # file, so it is not counted.
  go tool nm -size "$DIR/base" | awk -v base="$BASE" -v mods="$(go version -m "$DIR/base" | awk '$1 == "mod" || $1 == "dep" { print $2 }')" '
    BEGIN { n = split(mods, m, "\n") }
    NF >= 4 && $3 !~ /^[BbU]$/ {
      name = $4
      sub(/^(type:|go:itab\.|go:)/, "", name)
      sub(/^\*+/, "", name)
      sub(/\[.*/, "", name)
      i = match(name, /\/[^\/]*$/)
      rest = i ? substr(name, i) : name
      j = index(rest, ".")
      pkg = j ? substr(name, 1, (i ? i - 1 : 0) + j - 1) : name
      mod = ""
      for (k = 1; k <= n; k++) {
        if ((pkg == m[k] || index(pkg, m[k] "/") == 1) && length(m[k]) > length(mod)) {
          mod = m[k]
        }
      }
      if (mod == "") {
        split(pkg, first, "/")
        mod = index(first[1], ".") ? pkg : "std"
      }
      size[mod] += $2
      total += $2
    }
    END {
      # a module under 0.05 MiB would print as 0.0, so those share a row
      for (mod in size) {
        if (size[mod] < 52429) {
          small += size[mod]
          count++
          continue
        }
        printf "%d %s\n", size[mod], mod
      }
      if (count) {
        printf "%d (%d modules of less than 0.05 MiB each)\n", small, count
      }
      printf "%d %s\n", base - total, "(no symbol: the tables of the runtime, and data with no name)"
    }' | sort -rn | while read bytes mod; do
    printf '%10s  %s\n' "$(mib $bytes)" "$mod"
  done
} | tee ${OUT:+"$OUT"}

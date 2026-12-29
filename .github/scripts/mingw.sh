#!/usr/bin/env bash
# Installs the C toolchain that links the duckdb driver on Windows, and puts it
# first on the PATH of the next steps. test.yml and release.yml run it in the
# bash of a Windows runner.
#
# The driver links static archives of C++ for x86_64 with UCRT and posix-seh, so
# the toolchain must match these. An MSVCRT gcc fails at link on
# __stdio_common_*. The gcc of the runner image and of MSYS2 changes with time,
# so this downloads one release of WinLibs and checks its SHA-256.
#
# winget installed the toolchain before (W118). It took the newest version, and
# it failed when its source did not answer. To move to a new release, change URL
# and SHA256, which the release has in a file beside the zip.

set -euo pipefail

URL=https://github.com/brechtsanders/winlibs_mingw/releases/download/16.2.0posix-23.1.3-14.0.0-ucrt-r3/winlibs-x86_64-posix-seh-gcc-16.2.0-llvm-23.1.3-mingw-w64ucrt-14.0.0-r3.zip
SHA256=1f04e482797dc5f71fe2875cf2b743bfb9f5fd1de0955fdd3118438c0432ba5f

temp=$(cygpath -u "$RUNNER_TEMP")
zip=$temp/mingw.zip
dir=$temp/mingw

curl -fsSL --retry 5 --retry-all-errors --connect-timeout 30 -o "$zip" "$URL"
echo "$SHA256  $zip" | sha256sum -c -
7z x -y -bso0 -bsp0 "-o$(cygpath -w "$dir")" "$(cygpath -w "$zip")"
rm "$zip"
"$dir/mingw64/bin/gcc" --version
cygpath -w "$dir/mingw64/bin" >> "$GITHUB_PATH"

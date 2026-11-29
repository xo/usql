# D7. A release builds only for a version tag

Status: Decided.

The Release workflow ran on each push. It built the binaries on seven
runners, and drafted a release only when the push was a tag. The Announce
Release workflow bumped the Homebrew formula when a release was published.
Nothing tried the bump again when it failed, or when the event did not
arrive. On 2026-11-29, the maintainer asked that usql change its workflows as
the related project iv did, before the next release. iv records
the same choices as its D52, D53 and D66.

## The Release workflow

- It runs only for a pushed tag that starts with `v`. Each of its runs
  drafts a release.
- amd64 and arm64 build on Linux runners of their own arch, and on macOS
  runners of their own arch. 32 bit arm has no runner, so it cross builds on
  amd64 with the compilers that `build.sh` names.
- Windows keeps its pinned MinGW toolchain, which the DuckDB driver needs.
- The notes keep the changelog that the workflow builds from the subjects of
  the commits, and the VirusTotal analysis.
- A change to `build.sh` or to the Release workflow is tested only by the
  next tag. The job that drafts the release needs every build, so a draft is
  made only when every build passed.

## The Test workflow

- It runs on each push and each pull request, as before, and builds no
  release archive.
- Its job `build_arm` cross builds 32 bit arm on each push. Before this
  decision, only the Release workflow built it, and that build found that
  dbmeta's dump package did not compile on any 32 bit platform.

## Homebrew and the AUR

- `.github/workflows/homebrew.yml` keeps `Formula/usql.rb` in the tap
  `xo/homebrew-xo` at the latest published release. It runs every 12 hours,
  at 00:33 and 12:33 UTC, and can also be started by hand.
- `.github/workflows/aur.yml` keeps the AUR packages `usql` and `usql-bin`
  at the latest published release. It runs every 12 hours, at 00:23 and
  12:23 UTC, and can also be started by hand. `usql` builds from the release
  tarball, and `usql-bin` takes the release archives.
- Each reads the tag of the latest published release, and bumps only what is
  behind it. A formula or a package at the release, or past it, is left
  alone. If a bump fails, the next run tries again.
- Each reads the release notes with the token of the workflow, and stops
  without a push when the request fails or the release has no notes. The
  VirusTotal list at the end of the notes stays out of the commit.
- Announce Release keeps only the Discord announcement.
- GitHub turns off a scheduled workflow in a public repository after 60 days
  with no activity. A maintainer then turns it on again on the Actions tab.

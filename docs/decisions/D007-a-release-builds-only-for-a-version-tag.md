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
  publishes a release, as the update below says.
- amd64 and arm64 build on Linux runners of their own arch, and on macOS
  runners of their own arch. 32 bit arm has no runner, so it cross builds on
  amd64 with the compilers that `build.sh` names.
- Windows keeps its pinned MinGW toolchain, which the DuckDB driver needs.
- The notes keep the changelog that the workflow builds from the subjects of
  the commits, and the VirusTotal analysis.
- A change to `build.sh` or to the Release workflow is tested only by the
  next tag. The job that publishes the release needs every build, so a release
  is made only when every build passed.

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
  tarball, and `usql-bin` takes the release archives. The recipes are in
  `contrib/aur/`, and the workflow publishes them with the version and the
  checksums of the release (W111).
- Each reads the tag of the latest published release, and bumps only what is
  behind it. A formula or a package at the release, or past it, is left
  alone. If a bump fails, the next run tries again.
- Each reads the release notes with the token of the workflow, and stops
  without a push when the request fails or the release has no notes. The
  VirusTotal list at the end of the notes stays out of the commit.
- Announce Release keeps only the Discord announcement. The Release workflow
  calls it.
- GitHub turns off a scheduled workflow in a public repository after 60 days
  with no activity. A maintainer then turns it on again on the Actions tab.

## Update, 2026-12-26: the workflow publishes the release

Until v0.22.1, the workflow stopped at a draft, and a maintainer added the notes
and published it. The maintainer decided that a release is automatic, as in the
related projects (W110). The push of the tag is the approval.

- The tag is annotated, and its message holds the notes. The first job stops the
  workflow when the tag is lightweight, when its message has only a title, or
  when the version is not of the form `v1.2.3`. Nothing is built then.
- The list of commits follows the notes, and the VirusTotal analysis follows the
  list.
- The release is a draft until it has its nine archives, its VEX document and
  its notes. When a step fails, the draft stays, and nothing is announced.
- The release becomes the latest one only when no published release has a higher
  version.
- GitHub starts no workflow for a release that the token of a workflow
  published. So the Release workflow calls Announce Release. The package
  workflows run on a schedule, and need no event.
- When SignPath signs `usql.exe` (W92), a maintainer approves the request in
  SignPath. The workflow waits for it.

To make a release, write the notes to a file, and push the tag:

```sh
git tag -a --cleanup=whitespace -F notes.md v0.23.0
git push origin v0.23.0
```

Without `--cleanup=whitespace`, git drops each line that starts with `#`.

# Releasing

This SDK releases only when Otari releases: Otari `vX.Y.Z` ships as SDK `X.Y.Z`,
and no SDK version exists that Otari has not released. Releases are automated
with [release-please](https://github.com/googleapis/release-please).

## How a release happens

1. Merge changes to `main` using [Conventional
   Commits](https://www.conventionalcommits.org/) (`feat:`, `fix:`, etc.).
   Merging an ordinary PR does **not** open a release PR; its changes wait for
   the next Otari release.
2. When Otari publishes a release, its codegen workflow opens a regeneration PR
   here that stamps the Otari version into `otari/client/spec_version.go` and
   carries a `Release-As: X.Y.Z` footer. Once that PR merges, release-please
   opens a single **release PR** for `X.Y.Z` that writes `CHANGELOG.md` for that
   version, including every change merged since the last release.
3. The release PR is auto-merged once CI passes. That tags the release
   (`vX.Y.Z`) and creates a GitHub Release.

There is no publish step. A Go module is released by its tag, so consumers pick up
the new version with `go get github.com/mozilla-ai/otari-sdk-go@vX.Y.Z`.

## The Otari release gate

Two places enforce "release only when Otari releases", all through
`.github/scripts/otari-release-gate.sh`, which passes only when the version in
`.release-please-manifest.json` equals the Otari version stamped into the
generated core and `mozilla-ai/otari` has published that release:

- `release-please.yml` opens a release PR only when the generated core on `main`
  is from a published Otari release newer than the last SDK release, and only
  queues auto-merge for a release PR whose version matches it.
- `release-gate.yml` runs the **Release gate** check on release PRs. It is a
  required check, so a release PR for any other version cannot be merged by hand
  either.

The tag is the Go release, so the required check is the last line of defence
here: a release PR merged past it (an admin bypass) is released.

## Configuration

- **Registry:** none. The git tag is the release.
- **Auth:** none beyond the default `GITHUB_TOKEN`.
- **Version:** the git tag itself. A Go module has no version file to bump, so
  release-please only manages the changelog and the tag.
- **Tag format:** plain `vX.Y.Z`, held there by `include-component-in-tag: false`
  in `release-please-config.json`. Do not remove that setting. The Go toolchain
  resolves a root module only by that exact form, so a component-prefixed tag
  such as `otari-sdk-go-v0.3.0` cuts a GitHub Release that `go get` cannot see,
  and the failure is silent: the tag and the Release both exist, while
  `go get ...@latest` keeps serving the last plain tag.

## Prerequisites (one time, repo settings)

- Enable **Settings to Actions: "Allow GitHub Actions to create and approve pull
  requests"** so release-please can open its release PR.

## If something goes wrong

The release is the tag plus the GitHub Release that release-please creates on the
merge of the release PR. Re-run the workflow from the Actions tab if it did not
complete; there is no separate publish to retry.

See the gateway's [SDK release coordination and compatibility](https://github.com/mozilla-ai/otari/blob/main/docs/sdk-compatibility.md)
for the cross-repo policy, the spec-version model, and the end-to-end flow.

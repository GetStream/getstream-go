# :recycle: Contributing

Contributions to this project are very much welcome, please make sure that your code changes are tested and that they follow Go best-practices.

## Getting started

### Required environmental variables

`go test -short ./...` runs the unit tests and needs no credentials. Anything that talks to a live Stream app calls `skipIfShort`, so it only runs without `-short`.

CI follows the same split:

| When | What runs | Gates |
| --- | --- | --- |
| Pull request | `go test -short` on Go 1.19 to 1.24 | yes, `🧪 Tests` |
| Daily at 14:00 UTC | the full suite on Go 1.24 | no, a red run opens an issue |
| Release PR merged | nothing on the default branch, the unit lane on `N.x` | `N.x` only |

The full suite requires at least two environment variables: `STREAM_API_KEY` and `STREAM_API_SECRET`. There are multiple ways to provide that:
- simply set it in your current shell (`export STREAM_API_KEY=xyz`)
- you could use [direnv](https://direnv.net/)
- if you debug the tests in VS Code, you can set up an env file there as well: `"go.testEnvFile": "${workspaceFolder}/.env"`.

### Code formatting & linter

We enforce code formatting with [`gofumpt`](https://github.com/mvdan/gofumpt) (a stricter `gofmt`). If you use VS Code, it's recommended to set this setting there for auto-formatting:

```json
{
    "editor.formatOnSave": true,
    "gopls": {
        "formatting.gofumpt": true
    },
    "go.lintTool": "golangci-lint",
    "go.lintFlags": [
        "--fast"
    ]
}
```

Gofumpt will mostly take care of your linting issues as well.

### Pre-commit hook

We provide a pre-commit hook that runs the linter automatically before each commit. To enable it, run:

```bash
make setup-hooks
```

This only needs to be done once per local clone.

## Commit message convention

Since we're autogenerating our [CHANGELOG](./CHANGELOG.md), we need to follow a specific commit message convention.
You can read about conventional commits [here](https://www.conventionalcommits.org/). Here's how a usual commit message looks like for a new feature: `feat: allow provided config object to extend other configs`. A bugfix: `fix: prevent racing of requests`.

## Regeneration (for Stream developers)

The client regenerates itself on every chat production release:

1. chat attaches its `openapi` generator to the release and publishes the matching `openapi-vX` spec release in [protocol](https://github.com/GetStream/protocol).
2. protocol notifies this repo, and the **Regenerate** workflow opens one PR from `regen/auto`, titled `feat: regenerate client from openapi-vX`. Its `BEGIN_COMMIT_OVERRIDE` block lists the changelog lines.
3. Once the required checks pass and the **Regen integration** run passes on the PR's head commit, the PR merges itself, and release-please adds those lines to the Release PR. Merging the Release PR ships, as described under Release.

A regen PR waits for a human when its changelog carries a `BREAKING CHANGE:` footer, when the `Breaking changes check` finds an approved breaking change in the new spec, or when a required check fails. For each approved breaking change the new spec brings, the regen writes one `BREAKING CHANGE:` footer per line chat allowlisted and titles the PR `feat!:`, so the check passes and the PR only waits for a human to merge it. The `Breaking changes check` also compares the public API of every PR, hand-written code included, against its base (apidiff, plus json tags), and fails on an incompatible change unless the title has `!` or the PR is labelled `sdk-not-breaking`. A regen PR can fail this comparison too, when a generator change alone breaks a caller; it then waits for a human, who handles it as one of the breaking-change cases below. Only `getstream-sdk-bot` can push to `regen/**`.

### Manual cases

- **Regenerate now:** run **Regenerate** from the Actions tab with an `openapi-vX` tag, or leave it empty for the latest. Locally, `SPEC_TAG=openapi-vX ./generate.sh` does the same with the generator built from a `../chat` checkout at that tag.
- **A breaking change that breaks this SDK:** when the regen titled the PR `feat!:`, review its footers. It moves on to each newer spec until you rename the PR or edit its body, which keeps it on the spec you judged. Otherwise add `!` to the PR title, and before `END_COMMIT_OVERRIDE` add a blank line and `BREAKING CHANGE: <what breaks for customers>`. Then merge it yourself in a breaking-change window, with the migration described under Major versions.
- **An approved breaking change that does not break this SDK:** label the PR `sdk-not-breaking` and name each ticket the check lists in the PR body. When the regen titled it `feat!:`, also drop the `!` and delete the entries that carry a `BREAKING CHANGE:` footer. The next Regenerate run merges it, daily at 06:23 UTC or when you start one.
- **Failed integration tests:** the tests share their Stream app with other SDKs' CI, so the Regenerate run reruns a red or cancelled **Regen integration** run by itself for up to three attempts, and merges the PR when one passes. If the third attempt is red too, it pings the group once, and again each day at 06:23 UTC while the PR waits: fix the cause or rerun it again; a pass merges the PR. If no run started for the PR's head commit, start **Regen integration** on `regen/auto` from the Actions tab. The regen run skips the tests that write app-wide settings; the daily **Scheduled tests** run keeps them.
- **Rewrite a changelog line:** edit the `BEGIN_COMMIT_OVERRIDE` block in the merged PR's body, then run the **Release** workflow to rebuild the Release PR. Keep ticket IDs out of PR titles; the title check rejects them, because a title becomes a changelog line.

## Release (for Stream developers)

Releases are driven by [release-please](https://github.com/googleapis/release-please).

- Merge PRs to `main` with conventional-commit titles. The PR title becomes the commit subject and is what determines the next version, so a non-conventional title ships nothing.
- release-please keeps a Release PR open with the version bump and the generated changelog. Review it.
- The Release PR is opened by `github-actions[bot]`, so its CI runs are held at "action required". If the PR is behind `main`, clicking **Update branch** also releases them, because that commit is attributed to you; otherwise click **Approve and run**. It needs a code-owner approval like any other PR.
- The unit lane does not run on a Release PR, whichever of those two paths you take, and `🧪 Tests` still reports satisfied. A Release PR only bumps the version and rewrites the changelog. The skip only applies while the diff is nothing but what release-please writes, down to the version line in each version file, so a code or dependency change pushed onto a Release PR by hand runs the unit lane like any other PR. `Lint`, `reviewdog`, CodeQL and the PR-title check still run. Label the PR `run-tests` if you want the unit lane anyway.
- Merge the Release PR. The release run then waits for a reviewer of the `release` environment to approve it, and only then creates the tag and the GitHub Release, which `proxy.golang.org` picks up. There is no separate publish step and no further test run: the Release PR adds only the version bump and changelog to an already-tested `main`. A hotfix release from `N.x` runs the unit lane first, since its commits were pushed without a PR. Integration tests are advisory and gate none of it.

Only `feat`, `fix`, `perf` and breaking changes produce a release (`revert` may also). A window of only `chore`, `ci`, `docs`, `test`, `refactor`, `style` or `build` commits produces no Release PR, which is intended.

### Forcing a specific version

Land a commit on `main` whose subject is conventional and whose body carries a `Release-As` footer. The footer also overrides the rule above, so it works even for a hidden commit type:

```bash
git commit --allow-empty -m "chore: republish as 5.3.1" -m "Release-As: 5.3.1"
```

If direct pushes to `main` are blocked, merge a PR and type `Release-As: 5.3.1` into the **commit message box** in the squash dialog. That box is blank by default and the PR description is never copied into it, so a footer left in the description is silently dropped.

### Hotfix while a release is pending

`main`'s next release includes everything merged since the last tag, so when `main` carries something you are not ready to ship, you cannot cut a patch from it. Release from a maintenance branch instead. The workflow triggers on any `*.x` branch and releases against that branch, so nothing needs editing per hotfix.

1. Branch from the last released tag and push it: `git switch -c 5.x v5.3.0 && git push -u origin 5.x`.
2. If that tag predates release-please, copy `release-please-config.json` and `.release-please-manifest.json` onto the branch and set the manifest to that tag's version.
3. Cherry-pick the `fix:` commit onto `5.x` and push.
4. release-please opens a Release PR against `5.x`. Merge it to cut the patch.
5. Forward-port the fix to `main`.

The pending Release PR on `main` is untouched throughout.

### Major versions

Go resolves a v2+ module only if `go.mod` carries the matching `/vN` suffix, and release-please does not rewrite it. The release is tagged at the Release PR's merge commit, so the migration must already be in that commit's history:

1. Land the `feat!` change. release-please opens a Release PR for the next major.
2. Migrate `go.mod` and every self-import to `/vN` in a separate PR and merge it to `main`. Nothing goes red in the meantime, because the guard only inspects a release that is actually pending.
3. Click **Update branch** on the major Release PR, then merge it. The tag is created against a tree that already has the migrated `go.mod`.

Never merge a major Release PR before step 2. The guard reads `go.mod` at the commit it is about to tag, which is the Release PR's merge commit, so if that commit predates the migration the tag is refused and stays refused, no matter what lands on `main` afterwards. Recovery is manual: land the migration, remove the `autorelease: pending` label from the merged Release PR so release-please stops trying, then create the release by hand at the migrated commit.

Do that recovery only when no Release workflow run is in flight, and re-run the workflow afterwards. Creating a release by hand mid-run means the run computes its next Release PR without seeing it, and proposes a version from a stale base.

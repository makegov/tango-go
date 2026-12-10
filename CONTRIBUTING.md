# Contributing to tango-go

Thanks for taking the time to contribute! `tango-go` is the official Go SDK for the [Tango API](https://makegov.com). It's deliberately small, idiomatic, and aligned with its sibling SDKs ([`tango-node`](https://github.com/makegov/tango-node) and [`tango-python`](https://github.com/makegov/tango-python)).

## Ground rules

- The public API is stable. Breaking changes ship in major releases, not patches.
- New endpoints should land alongside their typed input/output structs and at least one example.
- godoc on every exported identifier.
- No new external runtime dependencies without a discussion in an issue first.

## Local development

You'll need Go 1.23+ and [`golangci-lint`](https://golangci-lint.run/) on your PATH.

```bash
git clone https://github.com/makegov/tango-go.git
cd tango-go
make test      # unit tests
make lint      # golangci-lint
make ci        # vet + race tests + coverage + lint (matches CI)
```

See `make help` for the full list of targets.

### Git hooks (optional but recommended)

`.pre-commit-config.yaml` ships hooks that mirror what CI runs. We use [`uv`](https://docs.astral.sh/uv/) to manage [`pre-commit`](https://pre-commit.com/) (same toolchain as the rest of MakeGov's Python tooling):

```bash
brew install uv                  # if you don't already have it
make hooks                       # uv tool install pre-commit + pre-commit install (commit + push hooks)
```

Once installed:

- **pre-commit:** `gofmt`, `go vet`, end-of-file + trailing-whitespace cleanup (fast).
- **pre-push:** `golangci-lint` against the whole module (catches what CI catches, before you push).

Hooks are entirely opt-in — skip `make hooks` and your commits/pushes are unaffected. CI still catches everything.

### Coverage

```bash
make cover       # coverage.out + per-function summary
make cover-html  # coverage.html (open it in a browser)
```

### Integration tests

Integration tests live under `tests/integration/` behind the `integration` build tag and hit the live Tango API. They require `TANGO_API_KEY` in your environment.

```bash
TANGO_API_KEY=... make integration
```

## Branch and commit conventions

- Branch from `main`. Branch names: `<type>/<short-description>` (e.g. `feat/idv-subresources`, `fix/retry-jitter`).
- Use [Conventional Commits](https://www.conventionalcommits.org/) for commit messages. Common types: `feat`, `fix`, `chore`, `docs`, `refactor`, `test`.
- Reference the relevant issue in the body (e.g. `Closes #42`).

## Pull request checklist

- [ ] `make ci` is green locally.
- [ ] New exported identifiers have godoc.
- [ ] The change has a changelog fragment, `changelog.d/<branch>.md` (see [Changelog](#changelog)).
- [ ] The PR carries `version:patch`, `version:minor`, `version:major`, or `skip version` (see [Releasing](#releasing)).
- [ ] If the change is user-facing, `docs/` and `README.md` are updated.
- [ ] No new external runtime dependencies (or you've gotten a thumbs-up in an issue first).

## Changelog

A PR that changes code adds its changelog entry as `changelog.d/<branch>.md`, named after the branch with each `/` turned into `-`: branch `feat/idv-subresources` writes `changelog.d/feat-idv-subresources.md`. Don't edit `CHANGELOG.md`; the changelog check fails a PR that does, and the version workflow folds each fragment into `## [Unreleased]` when the PR merges. MakeGov contributors can run `mgt changelog new`; anyone else writes the file by hand:

```markdown
### Added

- **`ListWidgets`**: lists widgets over `/api/widgets/`.
```

Use one `###` heading per section the PR touches (`Added`, `Changed`, `Breaking`, `Deprecated`, `Removed`, `Fixed`, `Security`, or `Internal / Infra`), each with `- ` bullets. The one direct edit to `CHANGELOG.md` allowed is fixing a bullet already there, on a PR labeled `changelog: correction`.

## Releasing

A PR releases when it merges with a version label:

| Label | Release |
| --- | --- |
| `version:patch` | `0.4.0` → `0.4.1`: fixes and changes that leave the API as it is. |
| `version:minor` | `0.4.0` → `0.5.0`: new API. Before 1.0, a breaking change takes `version:minor` too. |
| `version:major` | `0.4.0` → `1.0.0`, and after 1.0, a breaking change. |
| `skip version` | Leaves the PR out of the next release. |

On every merge to `main`, `.github/workflows/version.yml` folds the changelog fragments. If any PR merged since the last `v*` tag carries a version label, it takes the highest one, bumps `Version` in `version.go` and the README banner with `internal/cmd/release`, and runs the tests. It then moves `## [Unreleased]` under `## [X.Y.Z] - YYYY-MM-DD`, commits, tags `vX.Y.Z`, and publishes the GitHub Release with that section as its notes. Last, it starts `.github/workflows/release.yml`, which asks `proxy.golang.org` for the tag so pkg.go.dev indexes it. An unlabeled merge only folds. The shared steps come from [makegov/actions](https://github.com/makegov/actions).

To release without a new merge, run the version workflow from Actions ▸ Version ▸ Run workflow, or:

```bash
gh workflow run version.yml -f version_type=auto   # the labels since the last tag decide
gh workflow run version.yml -f version_type=patch  # force a patch release
```

- A release with an empty `## [Unreleased]` fails rather than publishing empty notes: add a fragment, or label the PR `skip version`.
- If `release.yml` fails after the tag exists, re-run it with `gh workflow run release.yml --ref vX.Y.Z`. A hand-pushed `vX.Y.Z` tag runs it too and gets its GitHub Release there, provided `CHANGELOG.md` at that tag has a `## [X.Y.Z]` section.
- The README's `In development — vX.Y.Z.` banner is a version source. Rewording it means changing `internal/cmd/release` too, and that package's tests fail until both agree.

## Reporting issues

Bug? Feature request? Use the templates in `.github/ISSUE_TEMPLATE/`. For security issues, see [SECURITY.md](SECURITY.md) — do **not** open a public issue.

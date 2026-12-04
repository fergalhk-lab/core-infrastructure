---
sources:
  - util/helm-unittest/
  - .github/workflows/chart-tests.yml
---

# helm-unittest

## Purpose

`util/helm-unittest/` is a generic harness that runs BATS tests for Helm charts. It runs the tests of every chart that has a `unittest/` directory. The harness knows no chart. All chart rules stay in the `unittest/` directory of the chart.

This harness is not the Helm plugin `helm-unittest`. The name is the same by choice of the owner. The harness does not use the plugin and does not read its test files.

## How it works

**`run.sh [--install-only] [--no-install] [--update-snapshots] [<root>]`.** This is the one entry point for CI and for Docker.

1. It installs `helm`, `yq` (mikefarah), `jq` and `bats-core` into a tools directory and puts that directory first on `PATH`. The directory is `$HELM_UNITTEST_TOOLS`. The default is below `$HOME/.cache`. It needs no root rights. It supports Linux on amd64 and arm64.
2. It checks each download against a SHA-256 value that is written in the script. It stops on a mismatch. It skips a tool that is already present at the pinned version.
3. It fails with a usage message on more than one positional argument. It finds each directory below `<root>` that has `Chart.yaml` and at least one `unittest/*.bats` file. It ignores `.git/` and `.worktrees/`. The default root is the current directory.
4. For each chart it exports `CHART_DIR` and `HELM_UNITTEST_LIB`, and runs `bats` on `unittest/`. With `--update-snapshots` it also exports `HELM_UNITTEST_UPDATE=1`, so that `assert_snapshot` writes the snapshot files.
5. It runs every chart, also after a failure. It exits with a non-zero status when a chart failed or when it found no chart.

The versions and the checksums are at the top of `util/helm-unittest/run.sh`. The host needs `bash`, `curl`, `tar` and `sha256sum`. `--no-install` skips the installation, for a host that has its own tools.

**`lib/helpers.bash`.** A test file starts with `load "$HELM_UNITTEST_LIB/helpers"`. It gives these functions:

| Function | Behaviour |
|---|---|
| `render <release> <namespace> [helm args...]` | Runs `helm template` on `$CHART_DIR` with that release name and namespace. |
| `normalise` | Runs `lib/normalise.sh` on standard input. |
| `assert_same_objects <expected.json> <actual.json>` | Runs `diff -u`, so that a failure shows the difference. |
| `assert_snapshot <snapshot-file> <release> <namespace> [helm args...]` | Renders to a file. A failed render fails the test. Compares the file with the snapshot file by `diff -u`, as exact text. A missing snapshot file fails the test and names the update command. When `HELM_UNITTEST_UPDATE` is `1`, it copies the render over the snapshot file and passes. |
| `assert_render_fails <text> <render args...>` | The render must fail and its output must contain the text. |
| `assert_schema_rejects <render args...>` | The render must fail and its output must name the schema. |

**`lib/normalise.sh`.** It reads a multi-document YAML stream and writes one JSON array. The steps are: join all documents into one array, drop null documents, remove null values and empty objects, sort, and print with sorted keys. The removal applies to object values at any depth. A null or `{}` that is an array element stays. The sort key is `kind`, then `metadata.namespace`, then `metadata.name`, then `apiVersion`. An absent namespace sorts as the empty string. Empty strings and empty arrays stay. The script takes no argument. Any argument gives a usage message and exit status 2. The script has no rule for one kind.

**Docker.** `util/helm-unittest/Dockerfile` starts from an Ubuntu image that a digest pins. It copies `run.sh` and runs `run.sh --install-only`, so Docker caches the tools until `run.sh` changes. `run-in-docker.sh [--update-snapshots] [<root>]` builds the image as `helm-unittest:local`. It mounts the harness directory read-only. It mounts the root read-only, and runs the mounted `run.sh` on the root. Only `--update-snapshots` mounts the root read-write. The container runs as the calling user, so the files that it writes belong to that user. The default root is the git top level of the current directory.

**Workflow.** `.github/workflows/chart-tests.yml` runs on each pull request that changes `compute/charts/`, `util/helm-unittest/` or the workflow file. It checks out the repository and uses the action in `util/helm-unittest/`. It does not use `azure/setup-helm`, so CI and Docker have the same Helm version.

**Add tests to a chart.**

1. Create `unittest/` in the chart directory.
2. Add a file with the extension `.bats`. Start it with `load "$HELM_UNITTEST_LIB/helpers"`.
3. Add `unittest/` to the `.helmignore` of the chart, so that the tests stay out of the packaged chart.

`compute/charts/application/unittest/` is the example. See [application-chart.md](application-chart.md).

**Run the tests.**

```bash
# In Docker, from the root of this repository. The result equals the CI result.
util/helm-unittest/run-in-docker.sh

# Write the snapshot files that the tests use. Read the diff before you commit.
util/helm-unittest/run-in-docker.sh --update-snapshots

# On the host. The first run installs the tools.
util/helm-unittest/run.sh

# In another repository, in a workflow step.
- uses: fergalhk-lab/core-infrastructure/util/helm-unittest@<full commit SHA>
```

The action has one input, `root`. It is the directory to search, and it defaults to `.`. A local Docker run in another repository needs a clone of this repository.

If this repository is private, an organisation setting must allow other repositories to use its actions.

## Relationships

- [application-chart.md](application-chart.md) is the first chart with tests. Its `unittest/` directory is the example of use.
- [../conventions.md](../conventions.md) sets the rules for the workflow: pinned actions and `contents: read`.

## Intent

- The harness is generic so that other charts and other repositories can use it. It lives in `util/helm-unittest/` and runs on every chart that has a `unittest/` directory. Evidence: statement from the user, 2026-12-01.
- One reusable script installs the tools and runs the tests, in CI and in Docker, so that a local run equals a CI run. A second script runs it in a Docker image. Evidence: statement from the user, 2026-12-01.
- Other repositories get the harness as a composite action. A published image is a possible later step that needs no change to the tests. Evidence: statement from the user, 2026-12-01, and the application chart design specification of 2026-12-01 (not in git).
- The harness supports snapshot tests, because the owner chose them for the application chart. Evidence: statement from the user, 2026-12-01.
- The harness has no tests of its own. The tests of `compute/charts/application` exercise it. Evidence: the application chart design specification of 2026-12-01 (not in git).

## Gotchas

- The harness is not the Helm plugin `helm-unittest`. The plugin is not installed and not needed.
- A chart directory needs `Chart.yaml` and a `unittest/*.bats` file to run. A chart with a `unittest/` directory and no `.bats` file does not run, and no message says so.
- `run.sh` exits with a non-zero status when it finds no chart. An empty root fails.
- The installer supports Linux only. On another platform, install the tools by hand and pass `--no-install`.
- The Docker run mounts the root read-only, except with `--update-snapshots`. A test must write only to `$BATS_TEST_TMPDIR`, and to a snapshot file in update mode.
- The Docker run builds an image on the first run and after each change to `run.sh` or the `Dockerfile`. This takes longer than a host run.
- The normaliser removes empty objects. A chart that drops a meaningful `{}`, for example `emptyDir: {}` or `podSelector: {}`, still compares equal. A test for such a field must assert it directly.
- A snapshot passes by definition after a person regenerates it. The reviewer of a pull request must read the diff of each `expected.yaml`.

---
sources:
  - go.mod
  - util/reap-orphaned-servers/
  - util/terraform-plan-summary/
  - util/render-chart/
  - util/render-deployments/
---

# Go utilities

## Purpose

The repository has one Go module. It holds four small programs under `util/`. Pipelines and people run them. This page gives the layout, the purpose and caller of each program, and the test command.

## How it works

**Module layout.** `go.mod` at the repository root declares one module, `github.com/fergalhk-lab/core-infrastructure`. Each program is a `main` package in its own directory under `util/`. Callers use `go run ./util/<name>`. The Go version for CI comes from `go.mod`. See the `setup-go` steps in `.github/actions/terraform-run/action.yml` and `.github/workflows/reap-orphaned-build-servers.yml`.

**The programs.**

| Directory | Purpose | Caller |
|---|---|---|
| `util/reap-orphaned-servers/` | Deletes Hetzner servers that match a label selector and are older than a limit. | `.github/workflows/reap-orphaned-build-servers.yml` |
| `util/terraform-plan-summary/` | Reads `terraform show -json` output on standard input. Writes a Markdown table of changes. | `.github/actions/terraform-run/action.yml` |
| `util/render-chart/` | Renders one app to Kubernetes YAML with `helm`. Its `config` package is the parser for `config.yaml`. | None in the workflow. People run it. `util/render-deployments/` uses the `config` package. |
| `util/render-deployments/` | Writes one ArgoCD ApplicationSet for each app in `compute/deployments/`. It runs no `helm`. | `.github/workflows/render-deployments.yml` |

**reap-orphaned-servers.** Flags are `-label-selector` and `-max-age`. The token comes from the `HCLOUD_TOKEN` environment variable. `main.go` wires the Hetzner client into `reaper.New`. The logic is in `reaper/reaper.go`. It lists servers page by page. It deletes each server whose age exceeds the limit. It keeps going after a failed delete and then returns `ErrDeleteFailed`. See [../flows/server-images.md](../flows/server-images.md).

**terraform-plan-summary.** It labels each resource change `create`, `update`, `delete` or `replace`. It skips no-op and read changes. It prints `_No changes._` when no row remains. The action writes the table to the job summary. See [../flows/terraform-pipeline.md](../flows/terraform-pipeline.md).

**render-chart.** See [render-chart.md](render-chart.md) for the syntax, the parse rules and the renderer.

**render-deployments.** Flags are `-deployments`, `-output` and `-revision`. See [render-deployments.md](render-deployments.md).

**Run all tests.**

```
go test ./...
```

Run it from the repository root. Packages without tests report "no test files". The tests cover the reaper, the render-chart config parser, `helmArgs` and `dependencyRepositories`, the plan summary and the `meta`, `appset` and `render` packages of `render-deployments`.

**Mocks.** `reaper/mocks/mock_server_client.go` is generated code. `reaper/gen.go` holds the directive that makes it:

```
//go:generate mockgen -destination=mocks/mock_server_client.go -package=mocks <module>/util/reap-orphaned-servers/reaper ServerClient
```

The mock covers the `ServerClient` interface in `reaper.go`. It lets `reaper_test.go` run without the Hetzner API. Run `go generate ./util/reap-orphaned-servers/...` after you change the interface. This needs the `mockgen` tool on the `PATH`. The library `go.uber.org/mock` is in `go.mod`.

## Relationships

- [../flows/server-images.md](../flows/server-images.md) runs the reaper on a schedule.
- [../flows/terraform-pipeline.md](../flows/terraform-pipeline.md) runs the plan summary after each plan.
- [render-chart.md](render-chart.md) covers the chart config syntax and the renderer library.
- [render-deployments.md](render-deployments.md) covers the fourth program.
- [../flows/rendered-manifests.md](../flows/rendered-manifests.md) runs `render-deployments` in the workflow.
- [../flows/cluster-bootstrap.md](../flows/cluster-bootstrap.md) uses it for the first ArgoCD install.

## Intent

- Unknown. Why the plan summary exists. Commit c317a9e ("feat: add terraform plan summary (#71)") added it with no reason in the message.
- Unknown. Why the repository uses one module and not one for each program.
- Unknown. Why the reaper keeps going after a failed delete. The code does it, and no comment says why.
- Unknown. Why the mock is committed and not generated in CI.

## Gotchas

- Do not edit `reaper/mocks/mock_server_client.go` by hand. Regenerate it.
- The reaper panics with `log.Panic` when `HCLOUD_TOKEN` is empty or a delete fails. The process then exits with a stack trace.
- The reaper default selector is `type=packer-build` and the default age is two hours. The workflow passes the same values.
- A change to the Go version in `go.mod` changes the toolchain in each workflow that uses `go-version-file`.

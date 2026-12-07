# Podplane Seed Generator

A utility for creating Podplane seed files from [Netsy](https://netsy.dev) chunks & snapshots.

`seedgen` is a Go tool that turns the on-disk state of a running
Netsy cluster into a fresh `.netsy` snapshot file suitable
for use as a Podplane seed file (e.g. the one downloaded by
`podplane deps download` / `podplane hooks netsy-seed` as `agentic.netsy`,
Podplane's default profile).

## How it works

1. Read the latest snapshot and every chunk above its revision from a Netsy
   object-storage directory using the public
   [`github.com/netsy-dev/netsy/pkg/datafile`](https://pkg.go.dev/github.com/netsy-dev/netsy/pkg/datafile)
   package.
2. Flatten the record history into the current value per key (deleted records
   drop the key, otherwise the latest revision wins).
3. Apply profile-specific include and exclude rules to drop runtime/per-cluster
   records that should not appear in a template (events, leases, etc.).
4. Renumber surviving records' revisions sequentially `1..N` and normalise them
   to look freshly created. This is required because Netsy's bootstrap
   integrity check requires `total records == max revision`.
5. Write the result as an uncompressed Netsy snapshot file.

The `seedgen` tool runs entirely against the host-side fake S3 directory used by a
Podplane local VM and has no dependency on SQLite, CGO, or a running cluster.

## Usage

```
seedgen --name <name> [flags]
seedgen --cluster <id> --name <name> [flags]          # reads the named local cluster
seedgen --input <dir>  --name <name> [flags]
seedgen --dry-run --name <name> [flags]               # any of the above without writing
seedgen --name platform --output /tmp/generated-seeds
seedgen --name agentic --verify-components components.json
```

When neither `--cluster` nor `--input` is set, `seedgen` reads the `default`
local cluster.

The key counts are printed to stderr. The included, excluded, and ignored keys
are written to report files under `<output-dir>/reports/<name>/` by default
(for example, `/tmp/generated-seeds/reports/platform/` for
`--output /tmp/generated-seeds --name platform`). The records written to the seed are
also written as JSON files under `<output-dir>/records/<name>/`, with each file
named from the record key by replacing `/` with `_`. Because both report and
record paths include `<name>`, separate `minimal`, `platform` and `agentic` runs keep
separate audit trees. The snapshot itself is written to
`<output-dir>/<name>.netsy`.

| Flag                    | Default       | Description                                                                                           |
| ----------------------- | ------------- | ----------------------------------------------------------------------------------------------------- |
| `--cluster`             | `default`     | Local Podplane cluster id; shortcut for `~/.podplane/data/s3/buckets/<id>-netsy`.                     |
| `--input`               | (unset)       | Directory containing `snapshots/` and `chunks/` (a Netsy bucket root on disk). Overrides `--cluster`. |
| `--output`              | `.`           | Directory to write the `.netsy` file, key reports, and per-record JSON files.                          |
| `--name`                | (required)    | Seed name used for `<name>.netsy` and `reports/<name>/`. Required unless `--dry-run --expect <value>` is used. |
| `--leader-id`           | `seed`        | `LeaderID` stamped on the output snapshot.                                                            |
| `--include`             | (embedded)    | Path to a JSONC include file overriding the pipeline default.                                         |
| `--exclude`             | (embedded)    | Path to a JSONC exclude file overriding the pipeline default.                                         |
| `--expect`              | name-derived  | Check expected records and select seed rules/transforms. Inferred for names `platform`, `agentic`, `minimal`; otherwise required. Options: `platform`, `agentic`, `minimal`, `none`. |
| `--verify-components`   | (unset)       | Path to a components manifest; fail if any emitted seed image is absent from it or if component images mix mirrored and upstream refs. |
| `--dry-run`             | `false`       | Run the full pipeline and write key reports but do not write the output file.                         |

The `platform`, `agentic` and `minimal` expectation guards are intended for published seed snapshots.
The check runs after the current-state flattening and include/exclude filters,
so it catches both clusters that were exported too early and filter rules that
accidentally drop required platform records. The `--expect` value is inferred
from the matching published name. Use `--expect none` for
ad-hoc/custom/debug exports, or pass an explicit `--expect` with any custom
`--name`.

When `--verify-components` is set, component image refs captured from the
cluster must be consistent: either all matched component images use upstream
refs from the components manifest, or all matched component images use the
local registry mirror form such as `default-registry.local/mirror/<upstream-image>`.
Mixed mirrored and upstream component refs usually mean the cluster was exported
mid-reconciliation or a component chart is missing image mirror plumbing.
Either way, the seed itself holds upstream refs: seedgen strips the captured
cluster's mirror, and Podplane mirrors images for each target cluster.

## Include / exclude rules

The embedded rules are grouped by seed profile. Common bare-Kubernetes rules
live at the defaults root, while profile rules live under `minimal/`, `platform/` and
`agentic/`:

- `minimal` uses common + minimal include rules, and common + minimal exclude
  rules.
- `platform` is the shared platform stack (Envoy Gateway, Podplane operator, Secrets
  Store CSI and registry), without agentic addons. It uses common + minimal +
  platform includes, common + agentic shared excludes + platform-only excludes.
- `agentic` is platform + Agent Sandbox, Source Gateway and Agent Router. It adds
  agentic includes and uses only common + agentic shared excludes.
- Neither platform seed inherits minimal excludes. Both scale the Envoy
  Gateway controller Deployment to zero for bootstrap. Platform removes agentic
  app/CRD/value overrides from the parent platform-components HelmRelease
  (chart defaults disable these addons) and agentic permissions from aggregated
  admin/edit/view roles, retaining other platform overrides. It also removes
  trust-bundle sync targets in the three agentic namespaces from operator values
  and runtime config, and drops operator Helm history so it cannot restore them.

Minimal also has a few minimal-only transforms for records shared with
platform/agentic: reset the `platform-components` HelmRelease values, clear stale
NodePort allocation data, and remove addon-derived RBAC rules from Kubernetes'
default aggregated ClusterRoles.

Custom include/exclude files passed with `--include` or `--exclude` replace the
embedded rules for that side. Library users that build a custom pipeline can
also provide profile-aware rule or transform hooks.

Both files share the same JSONC shape:

```jsonc
{
  // Exact key matches
  "keys": [
    "/registry/health"
  ],
  // Match if the key starts with this string
  "prefixes": [
    "/registry/events/"
  ],
  // Match if the key contains this string anywhere
  "substrings": [
    "/sh.helm.release.v1."
  ]
}
```

A record is kept iff it matches **any** include rule AND does **not** match any
exclude rule.

## Resetting uid-only changes

Running seedgen does not generate deterministic output between different clusters, because resource UIDs will be different. However, the seedgen tool does normalize timestamps. In order to minimise a git diff, you may want to revert/reset uid-only JSON record changes...

`git diff -G` matches changed line content without its leading `+` or `-`, so
the pattern below matches any changed line other than a `"uid"` field. A record
is reset only if every changed line is a `"uid"` field.

Preview:

```
comm -23 \
  <(git diff --name-only --diff-filter=M -- records | sort) \
  <(git diff --name-only --diff-filter=M -G'^[[:space:]]*([^[:space:]"]|"([^u]|u[^i]|ui[^d]|uid[^"]))' -- records | sort)
```

Reset:

```
comm -23 \
  <(git diff --name-only --diff-filter=M -- records | sort) \
  <(git diff --name-only --diff-filter=M -G'^[[:space:]]*([^[:space:]"]|"([^u]|u[^i]|ui[^d]|uid[^"]))' -- records | sort) |
xargs git checkout --
```

## Install

```
go install github.com/podplane/seedgen@latest
```

## Building and testing

```
make build      # builds bin/seedgen
make test       # runs unit tests with the race detector
make precommit  # gofmt + golangci-lint
```

## Learn More

Learn more about Podplane at the official project website: [podplane.dev](https://podplane.dev)

## License

Podplane is licensed under the Apache License, Version 2.0.
Copyright The Podplane Authors.

See the [LICENSE](./LICENSE) file for details.

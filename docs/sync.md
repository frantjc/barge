# `barge sync`

```sh
barge sync <config> <destination>
```

`barge sync` copies every chart that a config file lists to one destination. Where [`barge copy`](copy.md) copies one chart, `barge sync` can copy many charts from many sources, and every version of each that matches a constraint.

Pass `-` as `<config>` to read the config from stdin.

## Config

```yaml
sources:
  # Every version of chartmuseum >= 3.10 from a Helm repository.
  - url: https://chartmuseum.github.io/charts
    charts:
      chartmuseum: ">= 3.10"

  # Two charts from a repository added with `helm repo add`.
  - url: repo://bitnami
    namespace: bitnami
    charts:
      nginx: "~18.1"
      redis: "19.6.4"

  # One chart, with no version selection.
  - url: git+https://github.com/my-org/charts/charts/my-chart?ref=v1.2.3
```

Each entry of `sources` has:

| Field | Description |
| --- | --- |
| `url` | Where to read charts from: any [source](schemes.md#sources). |
| `charts` | Optional. A map of chart names to [semver constraints](https://github.com/Masterminds/semver#checking-version-constraints). Every version of the chart that matches is copied; use `"*"` for all of them. |
| `namespace` | Optional. A path under the destination to put this source's charts in. |

Without `charts`, `url` is read as one chart, as with `barge copy`. With `charts`, `url` must be a source that barge can list versions from: `https://`, `oci://`, `repo://`, or a local directory of `<chart>-<version>.tgz` archives.

`$VAR` and `${VAR}` in `url`, and in `<destination>`, are replaced with environment variables.

An example config is at [`barge-sync.yml`](../barge-sync.yml).

## Destinations

Not every [destination](schemes.md#destinations) can be synced to. Each that can puts a chart in its own place:

| Destination | Where a chart goes |
| --- | --- |
| `oci://registry/path` | `oci://registry/path/<namespace>/<chart>:<version>` |
| `artifactory://host/artifactory/repo` | `artifactory://host/artifactory/repo/<namespace>/<chart>-<version>.tgz` |
| `chartmuseum://host` | Uploaded to ChartMuseum. `namespace` is not supported. |
| A local directory | `<directory>/<namespace>/<chart>-<version>.tgz`. The directory must exist. |

For `oci://`, `<chart>` is the name that the config gives the chart under `charts`, or else the chart's own name.

## Flags

| Flag | Description |
| --- | --- |
| `-c`, `--concurrency` | The most charts to sync at once. Defaults to the number of CPUs. |
| `--fail-fast` | Stop at the first chart that fails to sync. Otherwise, barge syncs every chart it can and reports every failure at the end. |

`barge sync` also takes the [global flags](README.md#global-flags) and [Helm's flags](README.md#helm-flags).

## Example

```sh
helm repo add chartmuseum https://chartmuseum.github.io/charts
helm repo update chartmuseum
barge sync barge-sync.yml oci://ghcr.io/my-org/charts
```

Or from stdin, into a local directory:

```sh
mkdir ./charts
barge sync - ./charts <<EOF
sources:
  - url: https://chartmuseum.github.io/charts
    charts:
      chartmuseum: "3.9.0"
EOF
```

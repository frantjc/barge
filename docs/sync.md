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

An example config is at [`barge-sync.yml`](https://github.com/frantjc/barge/blob/main/barge-sync.yml).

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

<!-- barge sync --help -->

```
Copy the charts that a config lists to a destination

Usage:
  barge sync config dest [flags]

Flags:
      --burst-limit int                 client-side default throttling limit (default 100)
  -c, --concurrency int                 Max number of concurrent syncs (default the number of CPUs)
      --fail-fast                       Exit when the first source fails to sync
      --kube-apiserver string           the address and the port for the Kubernetes API server
      --kube-as-group stringArray       group to impersonate for the operation, this flag can be repeated to specify multiple groups.
      --kube-as-user string             username to impersonate for the operation
      --kube-ca-file string             the certificate authority file for the Kubernetes API server connection
      --kube-context string             name of the kubeconfig context to use
      --kube-insecure-skip-tls-verify   if true, the Kubernetes API server's certificate will not be checked for validity. This will make your HTTPS connections insecure
      --kube-tls-server-name string     server name to use for Kubernetes API server certificate validation. If it is not provided, the hostname used to contact the server is used
      --kube-token string               bearer token used for authentication
      --kubeconfig string               path to the kubeconfig file
  -n, --namespace string                namespace scope for this request
      --qps float32                     queries per second used when communicating with the Kubernetes API, not including bursting
      --registry-config string          path to the registry config file (default "~/.config/helm/registry/config.json")
      --repository-cache string         path to the directory containing cached repository indexes (default "~/.cache/helm/repository")
      --repository-config string        path to the file containing repository names and URLs (default "~/.config/helm/repositories.yaml")

Global Flags:
  -d, --debug           Print debug logs
  -h, --help            Help for barge
  -q, --quiet           Minimize logs
  -v, --verbose count   More verbose logging
```

<!-- /barge sync --help -->

Without `--fail-fast`, barge syncs every chart it can and reports every failure at the end.

See [global flags](README.md#global-flags) and [Helm flags](README.md#helm-flags) for more about the flags that `barge sync` shares with `barge copy` and with `helm`.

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

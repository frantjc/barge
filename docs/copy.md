# `barge copy`

```sh
barge copy <source> <destination>
barge cp <source> <destination>
```

`barge copy` reads one chart from `<source>` and writes it to `<destination>`. Both are URLs; a URL with no scheme is a local path. See [sources and destinations](schemes.md) for every scheme.

Quote URLs that contain `?`, or your shell may try to expand them.

## Examples

Move a chart from an HTTP(S) Helm repository to an OCI registry:

```sh
barge cp https://example.com/charts/example-1.0.0.tgz oci://ghcr.io/my-org/charts/example
```

Pick a version out of a Helm repository's `index.yaml`, rather than linking to the archive:

```sh
barge cp 'https://chartmuseum.github.io/charts/chartmuseum?version=3.9.0' oci://ghcr.io/my-org/charts/chartmuseum
```

Copy a chart from a repository added with `helm repo add` into Artifactory:

```sh
helm repo add chartmuseum https://chartmuseum.github.io/charts
helm repo update chartmuseum
barge cp repo://chartmuseum/chartmuseum artifactory://example.com/artifactory/helm-local
```

Save the chart of an installed Helm release:

```sh
barge cp 'release://my-release?namespace=my-namespace' ./my-release.tgz
```

Package a chart straight from a Git repository, at a branch or tag:

```sh
barge cp 'git+https://github.com/chartmuseum/charts/src/chartmuseum?ref=main' ./chartmuseum.tgz
```

Unpack a chart archive to read its source:

```sh
mkdir ./example
barge cp ./example-1.0.0.tgz ./example
```

Turn an OCI chart back into an archive:

```sh
barge cp oci://ghcr.io/frantjc/barge/charts/test ./test.tgz
```

## Versions

When the source doesn't name a version, barge picks one:

| Source | Without a version |
| --- | --- |
| `oci://` | The highest semver tag, like `helm pull`, falling back to `latest`. |
| `repo://` | The newest version in the repository's index. |
| `https://` | The URL is fetched as is, so it must point to an archive. |

When writing to `oci://`, barge tags the chart with its version unless the URL gives a tag, as in `oci://ghcr.io/my-org/charts/example:stable`.

## Local paths

A local path, or a `file://` URL, is read as a chart archive or a chart directory, whichever it is. Written to, an existing directory gets the chart's unpacked source; anything else becomes a `.tgz` archive. To be explicit, use [`archive://`](schemes.md#archive) or [`directory://`](schemes.md#directory).

## Flags

<!-- barge copy --help -->

```
Copy a chart from a source to a destination

Usage:
  barge copy src dest [flags]

Aliases:
  copy, cp

Flags:
      --burst-limit int                 client-side default throttling limit (default 100)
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

<!-- /barge copy --help -->

See [global flags](README.md#global-flags) and [Helm flags](README.md#helm-flags) for more about the flags that `barge copy` shares with `barge sync` and with `helm`.

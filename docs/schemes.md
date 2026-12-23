# Sources and destinations

Barge reads charts from sources and writes them to destinations, each a URL. A URL's scheme says what it is. A URL with no scheme is a local path, the same as `file://`.

| Scheme | Source | Destination | [Sync](sync.md) from | [Sync](sync.md) to |
| --- | :---: | :---: | :---: | :---: |
| [local path, `file`](#file) | ✓ | ✓ | ✓ | ✓ |
| [`archive`](#archive) | ✓ | ✓ | | |
| [`directory`](#directory) | ✓ | ✓ | ✓ | ✓ |
| [`http`, `https`](#https) | ✓ | | ✓ | |
| [`oci`](#oci) | ✓ | ✓ | ✓ | ✓ |
| [`repo`](#repo) | ✓ | | ✓ | |
| [`release`](#release) | ✓ | | | |
| [`git`](#git) | ✓ | | | |
| [`artifactory`](#artifactory) | | ✓ | | ✓ |
| [`chartmuseum`](#chartmuseum) | | ✓ | | ✓ |

Where a scheme ends in `+http`, barge talks plain HTTP rather than HTTPS, such as for a registry on localhost.

## Sources

### `file`

```
./path/to/chart
./path/to/chart-1.0.0.tgz
file:///abs/path/to/chart
```

A chart archive or a chart directory, whichever is there. To sync from it, point to a directory of `<chart>-<version>.tgz` archives.

### `archive`

```
archive://./chart-1.0.0.tgz
```

Aliases: `tar`, `tarball`, `tgz`, `package`, `pkg`. A chart archive.

### `directory`

```
directory://./path/to/chart
```

Aliases: `dir`, `source`, `src`. A chart's unpacked source. To sync from it, point to a directory of `<chart>-<version>.tgz` archives.

### `https`

```
https://example.com/charts/example-1.0.0.tgz
https://example.com/charts/example?version=1.0.0
```

Also `http`. Either a chart archive, or a Helm repository's URL followed by a chart's name and a `version` query parameter, which barge looks up in the repository's `index.yaml`. To sync from it, use the repository's URL, e.g. `https://example.com/charts`.

### `oci`

```
oci://ghcr.io/my-org/charts/example
oci://ghcr.io/my-org/charts/example:1.0.0
oci://ghcr.io/my-org/charts/example?version=1.0.0
```

Also `oci+https`, `oci+http`. A chart in an OCI registry. Without a tag or `version`, barge pulls the highest semver tag. To sync from it, use the path that the charts are under, e.g. `oci://ghcr.io/my-org/charts`.

### `repo`

```
repo://my-repo/example
repo://my-repo/example?version=1.0.0
```

A chart in a Helm repository added with `helm repo add my-repo <url>`. Barge reads Helm's cached index, so run `helm repo update` first. Without `version`, barge copies the newest version. To sync from it, use `repo://my-repo`.

### `release`

```
release://my-release
release://my-release?namespace=my-namespace
```

The chart of an installed Helm release. Barge connects to the cluster with Helm's Kubernetes flags, e.g. `--kubeconfig` and `--kube-context`. The namespace defaults to `-n`/`--namespace`, or else to the kubeconfig's.

### `git`

```
git+https://github.com/my-org/charts/charts/example?ref=v1.0.0
git+https://dev.azure.com/my-org/my-project/_git/charts/example
git+ssh://git@gitlab.example.com/my-group/charts.git//example
```

Also `git`, `git+http`, `git+ssh`, `git+file`. A chart's source in a Git repository. `ref` is a branch, a tag or a full `refs/...` name, and defaults to the default branch.

Separate the repository from the chart's directory within it with `//`. Without one, the chart is at the repository's root, unless barge knows where the repository ends on that host:

| Host | Repository |
| --- | --- |
| `github.com` | `<owner>/<repo>` |
| GitHub Enterprise: `*.ghe.com`, `$GH_HOST`, or a host logged into with `gh auth login` | `<owner>/<repo>` |
| `codeberg.org` | `<owner>/<repo>` |
| `bitbucket.org` | `<workspace>/<repo>` |
| `dev.azure.com` | `<org>/<project>/_git/<repo>` |
| `<org>.visualstudio.com` | `<project>/_git/<repo>` |
| `ssh.dev.azure.com` | `v3/<org>/<project>/<repo>` |

Anything after the repository is the chart's directory. On other hosts, such as GitLab, whose groups nest to any depth, use `//`.

## Destinations

### `file`

```
./path/to/chart-1.0.0.tgz
./path/to/existing-directory
```

Written to an existing directory, the chart's unpacked source goes in it. Otherwise, barge writes a chart archive. Synced to, the path must be an existing directory, and charts go in it as `<namespace>/<chart>-<version>.tgz`.

### `archive`

```
archive://./chart-1.0.0.tgz
```

Aliases: `tar`, `tarball`, `tgz`, `package`, `pkg`. Always a chart archive, even if it means replacing a file.

### `directory`

```
directory://./path/to/chart
```

Alias: `dir`. Always the chart's unpacked source. Synced to, the path must be an existing directory, and charts go in it as `<namespace>/<chart>-<version>.tgz`, as with [`file`](#file-1).

### `oci`

```
oci://ghcr.io/my-org/charts/example
oci://ghcr.io/my-org/charts/example:stable
```

Also `oci+https`, `oci+http`. Pushes the chart to an OCI registry, tagged with its version unless the URL gives a tag or `version`. Synced to, charts go in `<url>/<namespace>/<chart>:<version>`.

### `artifactory`

```
artifactory://example.com/artifactory/helm-local
```

Aliases: `rt`, `jfrog`, each also with `+https` or `+http`. Uploads the chart to a JFrog Artifactory Helm repository as `<url>/<chart>-<version>.tgz`. Synced to, charts go in `<url>/<namespace>/`.

### `chartmuseum`

```
chartmuseum://charts.example.com
```

Alias: `cm`, each also with `+https` or `+http`. Uploads the chart through ChartMuseum's API. Synced to, a source can't have a `namespace`.

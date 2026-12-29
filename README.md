# barge [![CI](https://github.com/frantjc/barge/actions/workflows/ci.yml/badge.svg?branch=main&event=push)](https://github.com/frantjc/barge/actions) [![godoc](https://pkg.go.dev/badge/github.com/frantjc/barge.svg)](https://pkg.go.dev/github.com/frantjc/barge) [![license](https://img.shields.io/github/license/frantjc/barge)](LICENSE)

Barge copies Helm Charts between archives, releases, repositories, OCI registries, source code, and more.

**See the [docs](docs/README.md) for how to install and use `barge`**: [`barge copy`](docs/copy.md), [`barge sync`](docs/sync.md), every [source and destination](docs/schemes.md) and [authentication](docs/authentication.md).

## use cases

- You want to move your Charts from an old HTTP(S) Helm repository to a new OCI Helm registry.

```sh
barge cp https://example.com/charts/example-1.0.0.tgz oci://ghcr.io/frantjc/charts/example:1.0.0
```

- You need to copy OSS Helm Charts into an internal registry or repository.

```sh
helm repo add chartmuseum https://chartmuseum.github.io/charts
barge cp repo://chartmuseum/chartmuseum artifactory://example.com/artifactory/helm-local
```

- You want to save a one-off Helm release for re-use later.

```sh
barge cp release://example archive://example.tgz
```

- You want to inspect a Helm Chart archive's source code before using it.

```sh
mkdir ./test
barge cp https://github.com/frantjc/barge/raw/refs/heads/main/testdata/test-0.1.0.tgz ./test
```

- You want to turn an OCI Helm Chart back into a regular archive.

```sh
barge cp oci://ghcr.io/frantjc/barge/charts/test ./test.tgz
```

- [**You want to do all of the above at once.**](barge-sync.yml)

```sh
helm repo add chartmuseum https://chartmuseum.github.io/charts
barge sync barge-sync.yml oci://example.io
```

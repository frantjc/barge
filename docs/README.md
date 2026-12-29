# Barge

Barge copies Helm Charts from one place to another. Every place is a URL whose scheme says what kind of place it is: `oci://`, `https://`, `repo://`, `release://`, `git+https://`, a local path and more.

- [Install](#install): Homebrew, mise, Go or a release binary.
- [`barge copy`](copy.md): copy one chart from a source to a destination.
- [`barge sync`](sync.md): copy many charts, and many versions of them, from a config file.
- [Sources and destinations](schemes.md): every URL scheme that barge reads from and writes to.
- [Authentication](authentication.md): where barge finds credentials, and how to give it some.

## Install

With [Homebrew](https://brew.sh), from [frantjc/homebrew-tap](https://github.com/frantjc/homebrew-tap):

```sh
brew install --cask frantjc/tap/barge
```

With [mise](https://mise.jdx.dev):

```sh
mise use --global github:frantjc/barge
```

With Go:

```sh
go install github.com/frantjc/barge/cmd/barge@latest
```

Or download a binary for your platform from the [latest GitHub release](https://github.com/frantjc/barge/releases/latest).

Check that it works:

```sh
barge --version
```

## Global flags

<!-- barge --help -->

```
Usage:
  barge [command]

Available Commands:
  completion  Generate the autocompletion script for the specified shell
  copy        Copy a chart from a source to a destination
  help        Help about any command
  sync        Copy the charts that a config lists to a destination

Flags:
  -d, --debug           Print debug logs
  -h, --help            Help for barge
  -q, --quiet           Minimize logs
  -v, --verbose count   More verbose logging
      --version         Version for barge

Use "barge [command] --help" for more information about a command.
```

<!-- /barge --help -->

Setting the `DEBUG` environment variable to anything also turns on debug logs. Debug logs say which [credential provider](authentication.md) barge used for each host.

### Helm flags

`barge copy` and `barge sync` accept Helm's own flags, and Helm's environment variables (`HELM_REPOSITORY_CONFIG`, `HELM_REGISTRY_CONFIG`, `KUBECONFIG`, `HELM_NAMESPACE`, ...). Barge uses them to find the same repositories, registry logins and Kubernetes clusters that `helm` does:

| Flag | Used for |
| --- | --- |
| `--repository-config`, `--repository-cache` | [`repo://`](schemes.md#repo) sources, and credentials from `helm repo add`. |
| `--registry-config` | Credentials from `helm registry login`. |
| `--kubeconfig`, `--kube-context`, `-n`/`--namespace`, ... | [`release://`](schemes.md#release) sources. |

See [`barge copy`'s flags](copy.md#flags) for the full list.

## Retries

Barge retries requests that fail transiently, such as with a 429, a 5xx or a dropped connection, with exponential backoff. You don't need to wrap it in a retry loop.

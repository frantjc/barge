# Authentication

Barge looks for credentials where other tools already keep them, so you usually don't need to give it any. If you've run `helm registry login`, `helm repo add --username`, `docker login` or `gh auth login`, barge finds those credentials for the same hosts.

## Where barge looks

For each URL, barge tries these in order:

1. **The URL itself**, as in `oci://user:password@registry.example.com/charts`. When given, these are the only credentials barge tries.
2. **[Environment variables](#environment-variables)** for the URL's scheme.
3. **Cloud identity** for Azure Container Registry (`*.azurecr.io`) and Amazon ECR (`*.amazonaws.com`), or for the provider named by a `provider` query parameter, as in `oci://us-docker.pkg.dev/my-project/charts?provider=gcp`. Barge uses the ambient identity, such as a workload identity or a logged-in cloud CLI.
4. **Helm repositories**: the credentials given to `helm repo add --username --password`, for the repository whose URL best matches.
5. **Helm registries**: `helm registry login`.
6. **netrc**: `$NETRC`, or else `~/.netrc`, matched by host. Barge ignores the `default` entry.
7. **GitHub**: `$GH_TOKEN`, `$GITHUB_TOKEN`, `$GH_ENTERPRISE_TOKEN` or `gh auth login`, for github.com, ghcr.io and GitHub Enterprise hosts that `gh` knows.
8. **Docker**: `docker login`, including credential helpers.

If a server rejects the credentials from one place with a 401, barge tries the next. If nowhere has credentials, barge goes without.

To see which credentials barge used for each host, turn on debug logs with `-d`, `-v` or `DEBUG=1`.

## Environment variables

```sh
BARGE_<SCHEME>_<LOCATION>_USERNAME
BARGE_<SCHEME>_<LOCATION>_PASSWORD
BARGE_<SCHEME>_<LOCATION>_TOKEN
```

`<LOCATION>` is `SOURCE` or `DESTINATION`, so that a copy between two places of the same kind can use different credentials for each. `<SCHEME>` is the URL's scheme in upper case, with `+`, `-` and `.` replaced by `_`. A `PASSWORD` is sent with its `USERNAME` as basic auth; a `TOKEN` is sent as a bearer token.

For example, to push to Artifactory with an access token:

```sh
export BARGE_ARTIFACTORY_DESTINATION_TOKEN=...
barge cp ./example-1.0.0.tgz artifactory://example.com/artifactory/helm-local
```

Barge also tries the scheme's canonical name, so `BARGE_ARTIFACTORY_DESTINATION_TOKEN` applies to `rt://` and `jfrog+https://` too, and `BARGE_OCI_SOURCE_PASSWORD` to `oci+http://`. The variable for the scheme as written wins. Every `git+...` scheme uses `BARGE_GIT_SOURCE_*`. A `repo://` source uses the variables for the scheme of the repository's URL, such as `BARGE_HTTPS_SOURCE_*`.

Environment variables apply to every host of their scheme, so barge only sends them to URLs that you gave it, never to chart URLs that it finds in a repository's index. And if a server rejects them, barge stops there rather than trying other credentials.

## Charts on other hosts

A Helm repository's index can point to charts on other hosts. Barge sends the repository's credentials only to charts on the repository's own host. For a chart elsewhere, it only uses credentials stored for that chart's host, such as from `docker login` or `~/.netrc`.

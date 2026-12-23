package git

import (
	"slices"
	"strings"

	ghauth "github.com/cli/go-gh/v2/pkg/auth"
)

// repoSegments returns how many of the leading segments of a URL's path, parts,
// name the repository on host, for providers whose layout is known, so that
// the rest can be taken as the chart's path within it. It returns 0 for any
// other host, whose repositories could be nested arbitrarily deep, e.g.
// GitLab's, and so need // to separate the repository from the chart's path.
func repoSegments(host string, parts []string) int {
	host = strings.ToLower(host)

	switch {
	case isOwnerRepoHost(host):
		// <owner>/<repo>
		return 2
	case host == "ssh.dev.azure.com":
		// v3/<org>/<project>/<repo>
		return 4
	case host == "dev.azure.com" || strings.HasSuffix(host, ".visualstudio.com"):
		// <org>/<project>/_git/<repo> on dev.azure.com, or
		// <project>/_git/<repo> on <org>.visualstudio.com. The project
		// can be left out when it's named the same as the repository.
		if i := slices.Index(parts, "_git"); i >= 0 {
			return i + 2
		}
	}

	return 0
}

// isOwnerRepoHost reports whether host lays its repositories out as
// <owner>/<repo>: GitHub, GitHub Enterprise, Codeberg and Bitbucket Cloud.
func isOwnerRepoHost(host string) bool {
	switch host {
	case "github.com", "codeberg.org", "bitbucket.org":
		return true
	}

	return isGitHubEnterpriseHost(host)
}

// isGitHubEnterpriseHost reports whether host is a GitHub Enterprise Cloud
// tenant, i.e. *.ghe.com, or a GitHub Enterprise Server that the gh CLI knows
// about, by $GH_HOST or `gh auth login`.
func isGitHubEnterpriseHost(host string) bool {
	if ghauth.IsTenancy(host) {
		return true
	}

	return slices.ContainsFunc(ghauth.KnownHosts(), func(known string) bool {
		return strings.EqualFold(known, host)
	})
}

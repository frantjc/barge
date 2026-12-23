package git

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRemoteAndPathFromURL(t *testing.T) {
	// Isolate gh's known hosts from the user's own gh config, and make
	// github.example.com a GitHub Enterprise Server that gh knows about.
	t.Setenv("GH_CONFIG_DIR", t.TempDir())
	t.Setenv("GH_HOST", "github.example.com")
	t.Setenv("GH_TOKEN", "")
	t.Setenv("GITHUB_TOKEN", "")
	t.Setenv("GH_ENTERPRISE_TOKEN", "")
	t.Setenv("GITHUB_ENTERPRISE_TOKEN", "")

	for _, tc := range []struct {
		url, remote, rel string
	}{
		// // always separates the repository from the chart's path.
		{"git+https://github.com/org/repo//charts/my-chart", "https://github.com/org/repo", "charts/my-chart"},
		{"git+https://gitlab.com/group/sub/repo//charts/my-chart", "https://gitlab.com/group/sub/repo", "charts/my-chart"},
		{"git+ssh://git@example.com/org/repo.git//my-chart?ref=v1", "ssh://git@example.com/org/repo.git", "my-chart"},
		{"git+https://github.com/org/repo//", "https://github.com/org/repo", "."},

		// GitHub.
		{"git://github.com/org/repo/charts/my-chart", "git://github.com/org/repo", "charts/my-chart"},
		{"git+https://github.com/org/repo", "https://github.com/org/repo", "."},
		{"git+ssh://git@github.com/org/repo.git/charts/my-chart", "ssh://git@github.com/org/repo.git", "charts/my-chart"},
		// GitHub Enterprise Server, known to gh, and Cloud.
		{"git+https://github.example.com/org/repo/charts/my-chart", "https://github.example.com/org/repo", "charts/my-chart"},
		{"git+https://acme.ghe.com/org/repo/charts/my-chart", "https://acme.ghe.com/org/repo", "charts/my-chart"},
		// Codeberg.
		{"git+https://codeberg.org/org/repo/charts/my-chart", "https://codeberg.org/org/repo", "charts/my-chart"},
		// Bitbucket Cloud.
		{"git+https://bitbucket.org/workspace/repo/charts/my-chart", "https://bitbucket.org/workspace/repo", "charts/my-chart"},
		{"git+ssh://git@bitbucket.org/workspace/repo.git/my-chart", "ssh://git@bitbucket.org/workspace/repo.git", "my-chart"},
		// Azure DevOps.
		{"git+https://dev.azure.com/org/project/_git/repo/charts/my-chart", "https://dev.azure.com/org/project/_git/repo", "charts/my-chart"},
		{"git+https://org@dev.azure.com/org/project/_git/repo/charts/my-chart", "https://org@dev.azure.com/org/project/_git/repo", "charts/my-chart"},
		{"git+https://dev.azure.com/org/_git/repo/my-chart", "https://dev.azure.com/org/_git/repo", "my-chart"},
		{"git+https://org.visualstudio.com/project/_git/repo/my-chart", "https://org.visualstudio.com/project/_git/repo", "my-chart"},
		{"git+ssh://git@ssh.dev.azure.com/v3/org/project/repo/charts/my-chart", "ssh://git@ssh.dev.azure.com/v3/org/project/repo", "charts/my-chart"},
		{"git+https://dev.azure.com/org/project/_git/repo", "https://dev.azure.com/org/project/_git/repo", "."},

		// Other hosts can't be inferred, so the whole path is the repository.
		{"git+https://gitlab.com/group/sub/repo/charts/my-chart", "https://gitlab.com/group/sub/repo/charts/my-chart", "."},
		{"git+https://github.other.com/org/repo/my-chart", "https://github.other.com/org/repo/my-chart", "."},
		{"git+https://example.com/tfs/collection/_git/repo/my-chart", "https://example.com/tfs/collection/_git/repo/my-chart", "."},
	} {
		t.Run(tc.url, func(t *testing.T) {
			u, err := url.Parse(tc.url)
			require.NoError(t, err)

			remote, rel := remoteAndPathFromURL(u)
			require.Equal(t, tc.remote, remote.String())
			require.Equal(t, tc.rel, rel)
		})
	}
}

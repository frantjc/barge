package git

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"

	"github.com/frantjc/barge"
	"github.com/frantjc/barge/internal/credential"
	"github.com/frantjc/barge/internal/util"
	billy "github.com/go-git/go-billy/v5"
	"github.com/go-git/go-billy/v5/memfs"
	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/transport"
	githttp "github.com/go-git/go-git/v5/plumbing/transport/http"
	"github.com/go-git/go-git/v5/storage/memory"
	github "github.com/google/go-github/v72/github"
	"helm.sh/helm/v3/pkg/chart"
	"helm.sh/helm/v3/pkg/chart/loader"
)

func init() {
	barge.RegisterSource(
		new(source),
		"git",
		"git+file",
		"git+http",
		"git+https",
		"git+ssh",
	)
}

type source struct{}

func (s *source) Open(ctx context.Context, u *url.URL) (*chart.Chart, error) {
	remote, rel := remoteAndPathFromURL(u)
	ref := u.Query().Get("ref")

	var c *chart.Chart
	err := credential.Try(ctx, remote, credential.Source, []string{"git"}, func(cred *credential.Credential) error {
		var err error
		if remote.Hostname() == "github.com" {
			c, err = s.openGitHub(ctx, remote, cred, rel, ref)
		} else {
			c, err = s.openGit(ctx, remote, cred, rel, ref)
		}

		if isRejected(err, cred != nil) {
			return credential.Rejected(err)
		}

		return err
	})

	return c, err
}

// errUnauthorized marks an HTTP 401 that isn't otherwise typed.
var errUnauthorized = errors.New("unauthorized")

// isRejected reports whether err is the remote rejecting credentials.
// GitHub's API answers 404 rather than 401 for a private repository that the
// given token can't see, so with credentials, a 404 from it counts too, for
// another provider's token to be tried. Without, a 404 is just that.
func isRejected(err error, withCredentials bool) bool {
	if err == nil {
		return false
	}

	if errors.Is(err, errUnauthorized) ||
		errors.Is(err, transport.ErrAuthenticationRequired) ||
		errors.Is(err, transport.ErrAuthorizationFailed) {
		return true
	}

	var ghErr *github.ErrorResponse
	if !errors.As(err, &ghErr) || ghErr.Response == nil {
		return false
	}

	switch ghErr.Response.StatusCode {
	case http.StatusUnauthorized:
		return true
	case http.StatusNotFound:
		return withCredentials
	}

	return false
}

func (s *source) openGitHub(ctx context.Context, remote *url.URL, cred *credential.Credential, rel, ref string) (*chart.Chart, error) {
	owner, repo, err := ownerAndRepo(remote)
	if err != nil {
		return nil, err
	}

	client := github.NewClient(githubHTTPClient(cred))
	archiveURL, _, err := client.Repositories.GetArchiveLink(ctx, owner, repo, github.Tarball, &github.RepositoryContentGetOptions{Ref: ref}, 3)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, archiveURL.String(), nil)
	if err != nil {
		return nil, err
	}

	res, err := githubHTTPClient(cred).Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if statusCode := res.StatusCode; statusCode == http.StatusUnauthorized {
		return nil, fmt.Errorf("get github tarball: %s: %w", res.Status, errUnauthorized)
	} else if statusCode < 200 || statusCode >= 300 {
		return nil, fmt.Errorf("get github tarball: %s", res.Status)
	}

	return loadChartFromTarball(res.Body, rel)
}

func (s *source) openGit(ctx context.Context, remote *url.URL, cred *credential.Credential, rel, ref string) (*chart.Chart, error) {
	fs, err := clone(ctx, remote, cred, ref)
	if err != nil {
		return nil, err
	}

	return loadChartFromFilesystem(fs, rel)
}

func clone(ctx context.Context, remote *url.URL, cred *credential.Credential, ref string) (billy.Filesystem, error) {
	auth := authMethod(cred)
	options := []*git.CloneOptions{{
		URL:   remote.String(),
		Depth: 1,
		Tags:  git.NoTags,
		Auth:  auth,
	}}

	if ref != "" {
		options = append([]*git.CloneOptions{
			{
				URL:           remote.String(),
				Depth:         1,
				SingleBranch:  true,
				ReferenceName: plumbing.NewBranchReferenceName(ref),
				Tags:          git.NoTags,
				Auth:          auth,
			},
			{
				URL:           remote.String(),
				Depth:         1,
				SingleBranch:  true,
				ReferenceName: plumbing.NewTagReferenceName(ref),
				Tags:          git.NoTags,
				Auth:          auth,
			},
		}, options...)

		if strings.HasPrefix(ref, "refs/") {
			options = append([]*git.CloneOptions{{
				URL:           remote.String(),
				Depth:         1,
				SingleBranch:  true,
				ReferenceName: plumbing.ReferenceName(ref),
				Tags:          git.NoTags,
				Auth:          auth,
			}}, options...)
		}
	}

	var err error
	for _, opt := range options {
		fs := memfs.New()
		_, err = git.CloneContext(ctx, memory.NewStorage(), fs, opt)
		if err == nil {
			return fs, nil
		}
	}

	return nil, err
}

func authMethod(cred *credential.Credential) transport.AuthMethod {
	switch {
	case cred == nil:
		return nil
	case cred.Token != "":
		return &githttp.TokenAuth{Token: cred.Token}
	case cred.Password != "":
		return &githttp.BasicAuth{Username: cred.Username, Password: cred.Password}
	}

	return nil
}

func loadChartFromTarball(r io.Reader, rel string) (*chart.Chart, error) {
	zr, err := gzip.NewReader(r)
	if err != nil {
		return nil, err
	}
	defer zr.Close()

	tr := tar.NewReader(zr)

	// Find the root directory in the tarball (GitHub adds a prefix)
	var rootPrefix string
	files := []*loader.BufferedFile{}

	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}

		// Skip pax headers and directories
		if header.Typeflag == tar.TypeDir || header.Typeflag == tar.TypeXGlobalHeader {
			continue
		}

		// Detect root prefix from first regular file
		if rootPrefix == "" {
			parts := strings.Split(header.Name, "/")
			if len(parts) > 0 {
				rootPrefix = parts[0] + "/"
			}
		}

		// Remove root prefix and check if it's in our target subdirectory
		name := strings.TrimPrefix(header.Name, rootPrefix)

		// If rel is specified, only include files under that path
		if rel != "" && rel != "." {
			relPath := rel
			if !strings.HasSuffix(relPath, "/") {
				relPath = relPath + "/"
			}
			if !strings.HasPrefix(name, relPath) {
				continue
			}
			name = strings.TrimPrefix(name, relPath)
		}

		// Skip if name is empty after trimming
		if name == "" {
			continue
		}

		// Read file data
		data, err := io.ReadAll(tr)
		if err != nil {
			return nil, err
		}

		files = append(files, &loader.BufferedFile{
			Name: name,
			Data: data,
		})
	}

	if len(files) == 0 {
		return nil, fmt.Errorf("no files found in subdirectory %q", rel)
	}

	return loader.LoadFiles(files)
}

func loadChartFromFilesystem(fs billy.Filesystem, rel string) (*chart.Chart, error) {
	root := "/"
	if cleaned := cleanRelativePath(rel); cleaned != "" {
		root = path.Join("/", cleaned)
	}

	files := []*loader.BufferedFile{}
	if err := walkFiles(fs, root, "", &files); err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("chart path %q not found in repository", rel)
	}

	return loader.LoadFiles(files)
}

func walkFiles(fs billy.Filesystem, root, prefix string, files *[]*loader.BufferedFile) error {
	entries, err := fs.ReadDir(root)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		name := entry.Name()
		full := path.Join(root, name)
		rel := name
		if prefix != "" {
			rel = path.Join(prefix, name)
		}

		if entry.IsDir() {
			if err := walkFiles(fs, full, rel, files); err != nil {
				return err
			}
			continue
		}

		f, err := fs.Open(full)
		if err != nil {
			return err
		}

		data, err := io.ReadAll(f)
		f.Close()
		if err != nil {
			return err
		}

		*files = append(*files, &loader.BufferedFile{Name: rel, Data: data})
	}

	return nil
}

func cleanRelativePath(rel string) string {
	if rel == "" || rel == "." || rel == "/" {
		return ""
	}

	return strings.TrimPrefix(path.Clean("/"+rel), "/")
}

func ownerAndRepo(remote *url.URL) (string, string, error) {
	parts := strings.Split(strings.Trim(strings.TrimPrefix(remote.Path, "/"), "/"), "/")
	if len(parts) < 2 {
		return "", "", fmt.Errorf("invalid github repository path: %s", remote.Path)
	}

	return parts[0], strings.TrimSuffix(parts[1], ".git"), nil
}

func githubHTTPClient(cred *credential.Credential) *http.Client {
	if cred == nil || (cred.Token == "" && cred.Password == "") {
		return util.HTTPClient
	}

	return &http.Client{Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
		clone := req.Clone(req.Context())
		cred.SetAuth(clone)
		return util.HTTPClient.Transport.RoundTrip(clone)
	})}
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func remoteAndPathFromURL(u *url.URL) (*url.URL, string) {
	repoPath := u.Path
	rel := "."

	// Check for explicit // separator first
	if before, after, ok := strings.Cut(u.Path, "//"); ok {
		repoPath = before
		if trimmed := strings.TrimPrefix(after, "/"); trimmed != "" {
			rel = trimmed
		}
	} else {
		// Without //, infer where the repository ends from the layout of
		// well-known providers, e.g. github.com/<owner>/<repo>/<path>.
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		if n := repoSegments(u.Hostname(), parts); n > 0 && len(parts) > n {
			repoPath = "/" + strings.Join(parts[:n], "/")
			rel = strings.Join(parts[n:], "/")
		}
	}

	remote := *u
	remote.RawQuery = ""
	remote.Fragment = ""
	remote.Path = repoPath

	if scheme, ok := strings.CutPrefix(remote.Scheme, "git+"); ok {
		remote.Scheme = scheme
	}

	return &remote, rel
}

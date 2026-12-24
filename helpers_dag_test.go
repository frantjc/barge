//go:build dagger

package barge_test

import (
	"context"
	"crypto/rand"
	"net"
	"net/url"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"dagger.io/dagger"
	"dagger.io/dagger/core"
	"github.com/frantjc/barge/internal/credential"
	"github.com/frantjc/barge/internal/dagger/clients/k3s"
	"github.com/stretchr/testify/require"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

// Chartmuseum starts ChartMuseum, configured by env, pairs of environment
// variable names and values, e.g. "BASIC_AUTH_USER", "barge".
func Chartmuseum(t testing.TB, client *dagger.Client, env ...string) *url.URL {
	t.Helper()
	dag := core.NewQuery(client)
	require.Zero(t, len(env)%2, "env must be name-value pairs")
	ctx := t.Context()
	container := dag.Container()
	if cred, err := (credential.GitHub{}).Credential(ctx, &credential.Request{URL: &url.URL{Scheme: "https", Host: "ghcr.io"}}); err == nil && cred != nil {
		container = container.WithRegistryAuth("ghcr.io", cred.Username, dag.SetSecret("github-password", cred.Password))
	}
	chartmuseum, err := container.
		From("ghcr.io/helm/chartmuseum:v0.16.5").
		WithExposedPort(8080).
		WithEnvVariable("CACHEBUSTER", rand.Text()).
		WithEnvVariable("DEBUG", "1").
		WithEnvVariable("STORAGE", "local").
		WithEnvVariable("STORAGE_LOCAL_ROOTDIR", "/tmp").
		With(func(c *core.Container) *core.Container {
			for i := 0; i < len(env); i += 2 {
				c = c.WithEnvVariable(env[i], env[i+1])
			}
			return c
		}).
		AsService().
		Start(ctx)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err = chartmuseum.Stop(Context(t))
		require.NoError(t, err)
	})
	rawChartmuseumURL := Endpoint(t, client, chartmuseum, "chartmuseum+http")
	chartmuseumURL, err := url.Parse(rawChartmuseumURL)
	require.NoError(t, err)
	return chartmuseumURL
}

func Distribution(t testing.TB, client *dagger.Client) *url.URL {
	t.Helper()
	dag := core.NewQuery(client)
	ctx := t.Context()
	distribution, err := dag.Container().
		From("docker.io/distribution/distribution:3").
		WithExposedPort(5000).
		WithEnvVariable("CACHEBUSTER", rand.Text()).
		AsService().
		Start(ctx)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err = distribution.Stop(Context(t))
		require.NoError(t, err)
	})
	rawDistributionURL := Endpoint(t, client, distribution, "oci+http")
	distributionURL, err := url.Parse(rawDistributionURL)
	require.NoError(t, err)
	return distributionURL
}

// K3s starts an ephemeral k3s cluster for the test and returns the path to a
// kubeconfig for it. The cluster stops when the test ends.
func K3s(t testing.TB, client *dagger.Client) string {
	t.Helper()
	// The name that kube-apiserver's certificate is issued for. The cluster is
	// reached wherever Dagger serves it, verifying the certificate against it.
	const alias = "k3s"

	cluster := k3s.Connect(client).K3s().Cluster(k3s.K3sClusterOpts{
		// The engine shares identical Services between sessions, so make this
		// cluster unique to the test.
		Args: []string{"--node-label", "barge.test/cluster=" + rand.Text()},
	})

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()

	svc, err := cluster.Service(k3s.K3sClusterServiceOpts{Alias: alias}).Start(ctx)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err = svc.Stop(Context(t))
		require.NoError(t, err)
	})

	rawKubeconfig, err := cluster.KubeConfig(k3s.K3sClusterKubeConfigOpts{Alias: alias}).Contents(ctx)
	require.NoError(t, err)
	kubeconfig, err := clientcmd.Load([]byte(rawKubeconfig))
	require.NoError(t, err)
	server := Endpoint(t, client, svc, "https")
	for _, c := range kubeconfig.Clusters {
		c.Server = server
		c.TLSServerName = alias
	}
	path := filepath.Join(t.TempDir(), "config")
	require.NoError(t, clientcmd.WriteToFile(*kubeconfig, path))

	// k3s accepts connections before kube-apiserver is ready.
	restCfg, err := clientcmd.BuildConfigFromFlags("", path)
	require.NoError(t, err)
	cli, err := kubernetes.NewForConfig(restCfg)
	require.NoError(t, err)
	for {
		_, err := cli.Discovery().RESTClient().Get().AbsPath("/readyz").DoRaw(ctx)
		if err == nil {
			break
		}
		select {
		case <-ctx.Done():
			require.NoError(t, err, "waiting for kube-apiserver")
		case <-time.After(time.Second):
		}
	}

	return path
}

func Dag(t testing.TB) *dagger.Client {
	t.Helper()
	ctx := context.WithoutCancel(t.Context())
	client, err := dagger.Connect(ctx)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, client.Close())
	})
	return client
}

// Endpoint returns the scheme://host:port at which the Service's first endpoint can be reached both in and out of Dagger.
func Endpoint(t testing.TB, client *dagger.Client, svc *core.Service, scheme string) string {
	t.Helper()
	dag := core.NewQuery(client)

	ctx := Context(t)

	names, err := svc.Endpoints(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, names, "service has no endpoints")
	name := names[0]

	hostname, err := svc.Hostname(ctx)
	require.NoError(t, err)

	var host string
	if _, err := net.DefaultResolver.LookupHost(ctx, hostname); err == nil {
		port, err := svc.EndpointByName(name).TCPPort(ctx)
		require.NoError(t, err)

		host = net.JoinHostPort(hostname, strconv.Itoa(port))
	} else {
		// Tunnel the endpoint to a free port on the host.
		tunnel, err := dag.Host().Tunnel(
			svc.WithEndpoint(name, svc.EndpointByName(name).WithTCPPort(0)),
		).Start(ctx)
		require.NoError(t, err)

		t.Cleanup(func() {
			require.NoError(t, tunnel.Stop(Context(t)))
		})

		host, err = tunnel.Address(ctx, name)
		require.NoError(t, err)
	}

	return (&url.URL{Scheme: scheme, Host: host}).String()
}

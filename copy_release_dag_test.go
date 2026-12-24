//go:build dagger

package barge_test

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/frantjc/barge"
	_ "github.com/frantjc/barge/internal/archive"
	_ "github.com/frantjc/barge/internal/file"
	_ "github.com/frantjc/barge/internal/release"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestCopyRelease(t *testing.T) {
	ctx := Context(t)

	kubeconfig := K3s(t, Dag(t))
	// Helm's settings are global, so this test mustn't run in parallel with
	// others that use them.
	settings := barge.HelmSettings()
	prev := settings.KubeConfig
	settings.KubeConfig = kubeconfig
	t.Cleanup(func() {
		settings.KubeConfig = prev
	})

	_, archiveURL := Archive(t)
	chart := filepath.Join(archiveURL.Host, archiveURL.Path)
	release := "r" + uuid.NewString()
	namespace := "r" + uuid.NewString()

	create := Command(t, "helm", "upgrade", "--install", release, chart, "--kubeconfig", kubeconfig, "--namespace", namespace, "--create-namespace")
	require.NoError(t, create.Run())

	require.NoError(t, barge.Copy(ctx, fmt.Sprintf("release://%s?namespace=%s", release, namespace), t.TempDir()))
}

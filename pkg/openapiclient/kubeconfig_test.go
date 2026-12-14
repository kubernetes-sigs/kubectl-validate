package openapiclient

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/client-go/tools/clientcmd"
)

func newOpenAPIServer(t *testing.T, hits *atomic.Int32) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"paths":{}}`))
	}))
	t.Cleanup(server.Close)
	return server
}

func TestKubeConfigOverrides(t *testing.T) {
	var hitsA, hitsB atomic.Int32
	serverA := newOpenAPIServer(t, &hitsA)
	serverB := newOpenAPIServer(t, &hitsB)

	kubeconfig := fmt.Sprintf(`apiVersion: v1
kind: Config
current-context: a
clusters:
- name: a
  cluster:
    server: %s
- name: b
  cluster:
    server: %s
contexts:
- name: a
  context:
    cluster: a
- name: b
  context:
    cluster: b
`, serverA.URL, serverB.URL)
	path := filepath.Join(t.TempDir(), "kubeconfig")
	require.NoError(t, os.WriteFile(path, []byte(kubeconfig), 0o600))
	t.Setenv(clientcmd.RecommendedConfigPathEnvVar, path)

	client := NewKubeConfig(clientcmd.ConfigOverrides{CurrentContext: "b"})
	_, err := client.Paths()
	require.NoError(t, err)
	require.Zero(t, hitsA.Load(), "expected no requests to the current-context server")
	require.NotZero(t, hitsB.Load(), "expected requests to the server of the overridden context")
}

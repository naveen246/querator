package transport_test

import (
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	v1 "github.com/duh-rpc/duh-go/proto/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/kapetan-io/querator/daemon"
	"github.com/kapetan-io/querator/transport"
)

func TestOpenAPIPathsAreServed(t *testing.T) {
	raw, err := os.ReadFile("../openapi.yaml")
	require.NoError(t, err)

	var spec struct {
		Paths map[string]struct {
			Post map[string]any `yaml:"post"`
		} `yaml:"paths"`
	}
	require.NoError(t, yaml.Unmarshal(raw, &spec))
	require.NotEmpty(t, spec.Paths)

	d, err := daemon.NewDaemon(t.Context(), daemon.Config{ListenAddress: "127.0.0.1:0"})
	require.NoError(t, err)
	defer func() { assert.NoError(t, d.Shutdown(t.Context())) }()

	client := &http.Client{
		Timeout: 5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	baseURL := "http://" + d.Listener.Addr().String()
	for _, path := range slices.Sorted(maps.Keys(spec.Paths)) {
		t.Run(path, func(t *testing.T) {
			require.NotNil(t, spec.Paths[path].Post, "missing POST operation for %s", path)
			resp, err := client.Post(baseURL+path, "application/json", strings.NewReader("{}"))
			require.NoError(t, err)
			defer func() { assert.NoError(t, resp.Body.Close()) }()
			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)

			// Only these operations accept an empty request on a fresh daemon.
			switch path {
			case transport.RPCQueuesList, transport.RPCQueuesRebalance, transport.RPCStorageBackendsList:
				require.Equal(t, http.StatusOK, resp.StatusCode, "POST %s: %s", path, body)
				var result map[string]json.RawMessage
				require.NoError(t, json.Unmarshal(body, &result))
				assert.NotNil(t, result, "POST %s: expected a JSON object", path)
				assert.NotContains(t, result, "code", "POST %s: unexpected error response: %s", path, body)
			default:
				require.Equal(t, http.StatusBadRequest, resp.StatusCode, "POST %s: %s", path, body)
				var reply v1.Reply
				require.NoError(t, json.Unmarshal(body, &reply))
				assert.Equal(t, int32(http.StatusBadRequest), reply.Code)
				assert.NotEmpty(t, reply.Message)
				assert.NotContains(t, reply.Message, "no such method")
			}
		})
	}
}

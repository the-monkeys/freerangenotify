package application

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStreamOrigins(t *testing.T) {
	var s Settings
	require.NoError(t, json.Unmarshal([]byte(`{"retry_attempts":3}`), &s))
	require.Nil(t, s.StreamOrigins)
	values := []string{"https://Store.Example.com:443/", "http://localhost:5173", "https://store.example.com", "https://[::1]:9443"}
	s.StreamOrigins = &values
	require.NoError(t, s.NormalizeStreamOrigins())
	require.Equal(t, []string{"https://store.example.com", "http://localhost:5173", "https://[::1]:9443"}, *s.StreamOrigins)
	for _, bad := range []string{"", "null", "*", "https://*.example.com", "https://user@example.com", "https://example.com/a", "https://example.com?", "https://example.com#", "https://example.com:65536", "https://example.com:0", "https://example.com:", "ftp://example.com", "http://example.com", "https://-example.com", "https://example.com,https://other.com", "https://[fe80::1%25eth0]", "https://example..com", "https://127.1", "https://127.0.0.01"} {
		input := []string{bad}
		s.StreamOrigins = &input
		require.Error(t, s.NormalizeStreamOrigins(), bad)
	}
	empty := []string{}
	s.StreamOrigins = &empty
	require.NoError(t, s.NormalizeStreamOrigins())
	data, err := json.Marshal(s)
	require.NoError(t, err)
	require.Contains(t, string(data), `"stream_origins":[]`)
}

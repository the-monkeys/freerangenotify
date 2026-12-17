package dto

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/the-monkeys/freerangenotify/internal/domain/application"
)

func TestBrowserAPIOriginsPatch(t *testing.T) {
	sites := []string{"https://stream.example.com"}
	old := application.Settings{StreamOrigins: &sites}
	updated, err := MergeSettingsPatch(old, []byte(`{"api_origins":[" https://SHOP.example.com:443/ ","https://shop.example.com"]}`), nil)
	require.NoError(t, err)
	require.Equal(t, []string{"https://shop.example.com"}, *updated.APIOrigins)
	require.Equal(t, sites, *updated.StreamOrigins)
	require.Nil(t, old.APIOrigins)
	for _, raw := range []string{`{"api_origins":null}`, `{"api_origins":["*"]}`, `{"api_origins":["http://shop.example.com"]}`, `{"api_origins":["https://shop.example.com/path"]}`} {
		_, err = MergeSettingsPatch(updated, []byte(raw), nil)
		require.Error(t, err)
	}
	cleared, err := MergeSettingsPatch(updated, []byte(`{"api_origins":[]}`), nil)
	require.NoError(t, err)
	later, err := MergeSettingsPatch(cleared, []byte(`{"retry_attempts":3}`), nil)
	require.NoError(t, err)
	require.NotNil(t, later.APIOrigins)
	require.Empty(t, *later.APIOrigins)
	require.Equal(t, sites, *later.StreamOrigins)
}

package dto

import (
	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/domain/application"
	"testing"
)

func TestStreamOriginPatchPreservesExistingRules(t *testing.T) {
	origins := []string{"https://shop.example.com"}
	original := application.Settings{StreamOrigins: &origins, RetryAttempts: 3}
	legacy, err := PreserveSettingsSecrets(original, application.Settings{RetryAttempts: 4}, nil)
	require.NoError(t, err)
	require.Equal(t, original.StreamOrigins, legacy.StreamOrigins)
	for _, raw := range []string{`{"stream_origins":null}`, `{"stream_origins":["*"]}`, `{"stream_origins":["https://shop.example.com/path"]}`} {
		_, err = MergeSettingsPatch(original, []byte(raw), nil)
		require.Error(t, err)
	}
	removed, err := MergeSettingsPatch(original, []byte(`{"stream_origins":[]}`), nil)
	require.NoError(t, err)
	require.NotNil(t, removed.StreamOrigins)
	require.Empty(t, *removed.StreamOrigins)
	require.Equal(t, 3, removed.RetryAttempts)
	require.Equal(t, []string{"https://shop.example.com"}, *original.StreamOrigins)
}

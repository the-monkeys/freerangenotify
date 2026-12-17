package config

import (
	"strings"
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
)

func TestMSG91OperatorConfigurationDecodesPolicy(t *testing.T) {
	v := viper.New()
	v.SetConfigType("yaml")
	require.NoError(t, v.ReadConfig(strings.NewReader(`providers:
  msg91:
    enabled: true
    authkey: fixture-key
    sender_id: FRNAPP
    templates_json: >-
      [{"purpose":"sms","frn_template_id":"template-a","template_id":"flow-a","body":"Hello ##NAME## ##Name##","variables":{"NAME":"name","Name":"surname"}}]
    limits:
        messages_per_minute: 2
        units_per_minute: 3
        daily_units: 10
        daily_spend_minor: 100
        cost_minor_per_unit: 10
        currency: INR
        max_segments: 2
        rate_reference: https://msg91.com/in/pricing/sms
        rate_verified_at: "2026-01-01T00:00:00Z"
`)))
	var cfg Config
	require.NoError(t, v.Unmarshal(&cfg))
	require.True(t, cfg.Providers.MSG91.Enabled)
	require.Equal(t, "fixture-key", cfg.Providers.MSG91.AuthKey)
	connection, err := cfg.Providers.MSG91.ConnectionConfig()
	require.NoError(t, err)
	require.Equal(t, "name", connection.Templates[0].Variables["NAME"])
	require.Equal(t, "surname", connection.Templates[0].Variables["Name"])
	require.EqualValues(t, 100, connection.Limits.DailySpendMinor)
	require.NoError(t, connection.Validate())
}

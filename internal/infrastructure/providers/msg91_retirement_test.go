package providers

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestMSG91RetirementRemovesLegacyFactories(t *testing.T) {
	require.Nil(t, GetFactory("twilio"))
	require.Nil(t, GetFactory("whatsapp"))
	// MSG91 can only be constructed from a private admitted payload.
	require.Nil(t, GetFactory("msg91"))
}

package container

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/the-monkeys/freerangenotify/internal/config"
	"github.com/the-monkeys/freerangenotify/internal/domain/auth"
	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
	"github.com/the-monkeys/freerangenotify/internal/domain/notification"
	"github.com/the-monkeys/freerangenotify/internal/usecases/services"
)

type bootstrapWireAuth struct {
	auth.Service
	dispatcher interface {
		DispatchPhoneVerificationOTP(context.Context, string, string, string) error
	}
}

func (a *bootstrapWireAuth) SetPhoneOTPDispatcher(value interface {
	DispatchPhoneVerificationOTP(context.Context, string, string, string) error
}) { a.dispatcher = value }

func TestMSG91BootstrapWiringAllowsDisabledAndDedicatedPlatformConfiguration(t *testing.T) {
	platform := &channelconnection.Snapshot{Provider: "msg91", AppID: "original", SenderID: "FRNAPP"}
	for _, tc := range []struct {
		name     string
		system   map[notification.Channel]*channelconnection.Snapshot
		provider string
	}{
		{"nil configuration", nil, ""},
		{"disabled provider", map[notification.Channel]*channelconnection.Snapshot{}, ""},
		{"dedicated only", map[notification.Channel]*channelconnection.Snapshot{notification.Channel("msg91_sms"): platform}, "msg91"},
		{"default configured", map[notification.Channel]*channelconnection.Snapshot{notification.ChannelSMS: platform}, "msg91"},
		{"dedicated overrides legacy", map[notification.Channel]*channelconnection.Snapshot{notification.ChannelSMS: {Provider: "twilio"}, notification.Channel("msg91_sms"): platform}, "msg91"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := &bootstrapWireAuth{}
			c := &Container{AuthService: a, ChannelConnections: &services.ChannelConnectionService{System: tc.system}, ChannelDispatch: &services.ChannelDispatchService{}}
			cfg := &config.Config{}
			cfg.App.Environment = "local"
			require.NotPanics(t, func() { c.configurePhoneOTPDispatcher(cfg, nil, nil) })
			require.NotNil(t, a.dispatcher)
			d := a.dispatcher.(*services.PhoneOTPDispatcher)
			require.Equal(t, tc.provider, d.Snapshot.Provider)
			require.Equal(t, "__platform_auth", d.Snapshot.AppID)
			require.Equal(t, "local", d.Snapshot.EnvironmentID)
			require.Equal(t, "original", platform.AppID, "bootstrap metadata must not alter the system connection")
			if tc.provider == "" {
				require.Error(t, a.dispatcher.DispatchPhoneVerificationOTP(context.Background(), "owner", "+919876543210", "123456"))
			}
		})
	}
}

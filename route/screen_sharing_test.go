//go:build with_tailscale

package route_test

import (
	"testing"

	box "github.com/sagernet/sing-box"
	"github.com/sagernet/sing-box/adapter"
	C "github.com/sagernet/sing-box/constant"
	"github.com/sagernet/sing-box/include"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing/common/json"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"

	"github.com/stretchr/testify/require"
)

func TestScreenSharingPreMatch(t *testing.T) {
	ctx := include.Context(t.Context())
	for _, enabled := range []bool{false, true} {
		config, err := json.UnmarshalExtendedContext[option.Options](ctx, []byte(`{
    "endpoints":[{"type":"tailscale","tag":"peer"}],
    "route":{"rules":[{"inbound":"device","action":"route","outbound":"peer"}]}
  }`))
		require.NoError(t, err)
		config.Endpoints[0].Options.(*option.TailscaleEndpointOptions).PreserveScreenSharingPorts = enabled
		instance, err := box.New(box.Options{Context: ctx, Options: config})
		require.NoError(t, err)
		defer instance.Close()
		for _, tc := range []struct {
			network             string
			source, destination uint16
			preserve            bool
		}{
			{N.NetworkUDP, 5901, 5901, true},
			{N.NetworkTCP, 5901, 5901, false},
			{N.NetworkUDP, 5901, 5902, false},
			{N.NetworkUDP, 8100, 8100, false},
			{N.NetworkUDP, 63636, 61827, false},
		} {
			metadata := adapter.InboundContext{Inbound: "device", InboundType: C.TypeTun, Network: tc.network, Source: M.ParseSocksaddr("192.0.2.1"), Destination: M.ParseSocksaddr("100.64.0.2")}
			metadata.Source.Port = tc.source
			metadata.Destination.Port = tc.destination
			want := adapter.PreMatchFlow
			if enabled && tc.preserve {
				want = adapter.PreMatchContinue
			}
			got := instance.Router().PreMatch(metadata, nil)
			require.Equal(t, want, got.Action, "enabled %v case %+v", enabled, tc)
		}
	}
}

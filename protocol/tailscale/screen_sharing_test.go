//go:build with_gvisor

package tailscale

import (
	"context"
	"testing"

	"github.com/sagernet/sing-box/adapter"
	C "github.com/sagernet/sing-box/constant"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
)

func TestScreenSharingPort(t *testing.T) {
	for _, tc := range []struct {
		name, inbound  string
		src, dst, want uint16
	}{
		{"audio", C.TypeTun, 5900, 5900, 5900},
		{"video", C.TypeTun, 5901, 5901, 5901},
		{"second display", C.TypeTun, 5902, 5902, 5902},
		{"different source", C.TypeTun, 50111, 5901, 0},
		{"unrelated", C.TypeTun, 5903, 5903, 0},
		{"other inbound", "socks", 5900, 5900, 0},
		{"no metadata", "", 5900, 5900, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			if tc.inbound != "" {
				metadata := &adapter.InboundContext{
					InboundType: tc.inbound,
					Network:     N.NetworkUDP,
					Source:      M.Socksaddr{Port: tc.src},
					Destination: M.Socksaddr{Port: tc.dst},
				}
				if got := new(Endpoint).RequiresPacketSocket(metadata); got != (tc.want != 0) {
					t.Fatalf("RequiresPacketSocket = %v, want %v", got, tc.want != 0)
				}
				ctx = adapter.WithContext(ctx, metadata)
			}
			if got := screenSharingPort(ctx, M.Socksaddr{Port: tc.dst}); got != tc.want {
				t.Fatalf("port = %d, want %d", got, tc.want)
			}
		})
	}
}

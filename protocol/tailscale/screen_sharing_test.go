//go:build with_tailscale

package tailscale

import (
	"context"
	"net"
	"net/netip"
	"syscall"
	"testing"
	"time"

	"github.com/sagernet/sing-box/adapter"
	C "github.com/sagernet/sing-box/constant"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/transport/device"
	"github.com/sagernet/sing/common/bufio"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"

	"github.com/stretchr/testify/require"
)

func TestScreenSharingPort(t *testing.T) {
	for _, tc := range []struct {
		inbound, network string
		src, dst, want   uint16
	}{
		{C.TypeTun, N.NetworkUDP, 5900, 5900, 5900},
		{C.TypeTun, N.NetworkUDP, 5901, 5901, 5901},
		{C.TypeTun, N.NetworkUDP, 5902, 5902, 5902},
		{C.TypeTun, N.NetworkUDP, 55111, 5901, 0},
		{C.TypeTun, N.NetworkUDP, 5903, 5903, 0},
		{C.TypeTun, N.NetworkUDP, 5899, 5899, 0},
		{C.TypeTun, N.NetworkUDP, 8100, 8100, 0},
		{C.TypeTun, N.NetworkTCP, 5901, 5901, 0},
		{"socks", N.NetworkUDP, 5901, 5901, 0},
	} {
		metadata := &adapter.InboundContext{
			InboundType: tc.inbound, Network: tc.network,
			Source: M.Socksaddr{Port: tc.src}, Destination: M.SocksaddrFrom(netip.MustParseAddr("100.64.0.2"), tc.dst),
		}
		ctx := adapter.WithContext(t.Context(), metadata)
		destination := metadata.Destination.AddrPort()
		require.False(t, new(Endpoint).RequiresPacketSocket(metadata))
		enabled := &Endpoint{deviceOptions: device.Options{UDPBindPort: screenSharingPort}}
		require.Equal(t, tc.want != 0, enabled.RequiresPacketSocket(metadata), "%+v", tc)
		require.False(t, (&Endpoint{systemInterface: true}).RequiresPacketSocket(metadata))
		require.Equal(t, tc.want, screenSharingPort(ctx, destination), "%+v", tc)
		require.Zero(t, screenSharingPort(ctx, netip.AddrPortFrom(destination.Addr(), tc.dst+1)))
		require.Zero(t, screenSharingPort(ctx, netip.AddrPortFrom(destination.Addr().Next(), tc.dst)))
		require.Zero(t, screenSharingPort(t.Context(), destination))
	}
}

func TestScreenSharingRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name, local, remote string
		connected           bool
	}{
		{"ListenIPv4", "100.64.0.1:5900", "100.64.0.2:5900", false},
		{"DialIPv6", "[fd7a:115c:a1e0::1]:5901", "[fd7a:115c:a1e0::2]:5901", true},
		{"DialIPv4", "100.64.0.1:5902", "100.64.0.2:5902", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			local, remote := M.ParseSocksaddr(tc.local), M.ParseSocksaddr(tc.remote)
			newDevice := func(addr netip.Addr) device.Device {
				d, err := device.New(device.Options{
					Context: t.Context(), Logger: log.NewNOPFactory().Logger(), MTU: 1280,
					Configuration: device.Configuration{Address: []netip.Prefix{netip.PrefixFrom(addr, addr.BitLen())}},
					UDPBindPort:   screenSharingPort,
				})
				require.NoError(t, err)
				t.Cleanup(func() { d.Close() })
				return d
			}
			client, peer := newDevice(local.Addr), newDevice(remote.Addr)
			client.SetPacketWriter(peer.WriteInboundBuffers)
			peer.SetPacketWriter(client.WriteInboundBuffers)
			require.NoError(t, client.Start())
			require.NoError(t, peer.Start())
			metadata := func(source, destination M.Socksaddr) context.Context {
				return adapter.WithContext(t.Context(), &adapter.InboundContext{
					InboundType: C.TypeTun, Network: N.NetworkUDP, Source: source, Destination: destination,
				})
			}
			server, err := peer.ListenPacket(metadata(remote, local), local)
			require.NoError(t, err)
			defer server.Close()
			deadline := time.Now().Add(3 * time.Second)
			require.NoError(t, server.SetDeadline(deadline))
			ctx := metadata(local, remote)
			var clientConn net.PacketConn
			if tc.connected {
				conn, err := client.DialContext(ctx, N.NetworkUDP, remote)
				require.NoError(t, err)
				clientConn = bufio.NewUnbindPacketConnWithAddr(conn, remote)
			} else {
				clientConn, err = client.ListenPacket(ctx, remote)
				require.NoError(t, err)
			}
			defer clientConn.Close()
			require.NoError(t, clientConn.SetDeadline(deadline))
			_, err = clientConn.WriteTo([]byte("ping"), remote.UDPAddr())
			require.NoError(t, err)
			_, err = client.ListenPacket(ctx, remote)
			require.ErrorIs(t, err, syscall.EADDRINUSE)
			other, err := client.ListenPacket(t.Context(), remote)
			require.NoError(t, err)
			defer other.Close()
			require.NotEqual(t, local.Port, M.SocksaddrFromNet(other.LocalAddr()).Port)
			var payload [16]byte
			n, from, err := server.ReadFrom(payload[:])
			require.NoError(t, err)
			require.Equal(t, local.AddrPort(), M.SocksaddrFromNet(from).AddrPort())
			require.Equal(t, "ping", string(payload[:n]))
			_, err = server.WriteTo([]byte("pong"), local.UDPAddr())
			require.NoError(t, err)
			n, _, err = clientConn.ReadFrom(payload[:])
			require.NoError(t, err)
			require.Equal(t, "pong", string(payload[:n]))
		})
	}
}

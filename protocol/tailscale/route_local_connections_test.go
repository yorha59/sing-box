//go:build with_tailscale

package tailscale

import (
	"context"
	"net"
	"net/netip"
	"testing"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/adapter/endpoint"
	C "github.com/sagernet/sing-box/constant"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-tailscale"
	"github.com/sagernet/sing-tailscale/control"
	"github.com/sagernet/sing-tun"
	"github.com/sagernet/sing-tun/gtcpip/header"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
)

type localConnectionTestPort struct {
	tun.Port
}

func (*localConnectionTestPort) RoutedPort() {}

func (*localConnectionTestPort) PortAddresses() (netip.Addr, netip.Addr) {
	return netip.MustParseAddr("172.19.0.1"), netip.MustParseAddr("fd00::1")
}

type localConnectionTestNetwork struct {
	adapter.NetworkManager
	port tun.RoutedPort
}

func (n *localConnectionTestNetwork) HostPort() tun.RoutedPort {
	return n.port
}

type localConnectionTestRouter struct {
	adapter.Router
	metadata adapter.InboundContext
}

func (r *localConnectionTestRouter) RouteConnectionEx(_ context.Context, _ net.Conn, metadata adapter.InboundContext, _ N.CloseHandlerFunc) {
	r.metadata = metadata
}

func TestRouteLocalConnections(t *testing.T) {
	// Use the client's initial snapshot without starting a control connection.
	client := tailscale.NewClient(tailscale.Options{Hostname: "fixture"})
	client.Snapshot().Online = true
	client.Snapshot().Network = &control.NetworkMap{Self: &control.Node{Addresses: []netip.Prefix{
		netip.MustParsePrefix("100.64.0.2/32"),
		netip.MustParsePrefix("fd7a:115c:a1e0::2/128"),
	}}}
	for _, test := range []struct {
		name, source, destination, host, loopback string
	}{
		{"IPv4", "100.64.0.1:40404", "100.64.0.2:8100", "172.19.0.1:8100", "127.0.0.1:8100"},
		{"IPv6", "[fd7a:115c:a1e0::1]:40404", "[fd7a:115c:a1e0::2]:18207", "[fd00::1]:18207", "[::1]:18207"},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := netip.MustParseAddrPort(test.source)
			destination := netip.MustParseAddrPort(test.destination)
			port := &localConnectionTestPort{}
			router := &localConnectionTestRouter{}
			e := &Endpoint{
				Adapter: endpoint.NewAdapter(C.TypeTailscale, "fixture", nil, nil),
				ctx:     t.Context(),
				client:  client,
				network: &localConnectionTestNetwork{port: port},
				router:  router,
				logger:  log.NewNOPFactory().Logger(),
			}
			// The default host path stays intact for ordinary endpoints.
			verdict := e.JudgeFlow(uint8(header.TCPProtocolNumber), source, destination, nil)
			if verdict.Action != tun.ActionFlow || verdict.Port != port || verdict.Destination != netip.MustParseAddrPort(test.host) {
				t.Fatalf("default port routing changed: %+v", verdict)
			}

			e.routeLocal = true
			verdict = e.JudgeFlow(uint8(header.TCPProtocolNumber), source, destination, nil)
			if verdict.Action != tun.ActionAccept || verdict.Port != nil {
				t.Fatalf("expected userspace connection handling, got %+v", verdict)
			}
			e.NewConnectionEx(t.Context(), nil, M.SocksaddrFromNetIP(source), M.SocksaddrFromNetIP(destination), nil)
			metadata := router.metadata
			if metadata.Inbound != e.Tag() || metadata.Source.AddrPort() != source {
				t.Fatalf("missing access-rule metadata: inbound=%q source=%v", metadata.Inbound, metadata.Source)
			}
			if metadata.Destination.AddrPort() != netip.MustParseAddrPort(test.loopback) || metadata.OriginDestination.AddrPort() != destination {
				t.Fatalf("unexpected destination=%v origin=%v", metadata.Destination, metadata.OriginDestination)
			}
		})
	}
}

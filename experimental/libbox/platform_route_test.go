package libbox

import (
	"testing"

	"github.com/stretchr/testify/require"
)

type routeTestPlatform struct {
	PlatformInterface
	interfaces []NetworkInterface
}

func (p *routeTestPlatform) GetInterfaces() ([]NetworkInterface, error) {
	return p.interfaces, nil
}

func TestNetworkInterfaceRouteCapabilities(t *testing.T) {
	platform := &routeTestPlatform{interfaces: []NetworkInterface{
		{Name: "en0", IPv6RouteUnavailable: true, DNSSearchDomain: []string{"lan"}},
		{Name: "pdp_ip0", IPv4RouteUnavailable: true},
		{Name: "en1"},
	}}
	wrapper := &platformInterfaceWrapper{iif: platform}
	interfaces, err := wrapper.NetworkInterfaces()
	require.NoError(t, err)
	require.Len(t, interfaces, 3)
	require.Equal(t, []string{"lan"}, interfaces[0].DNSSearchDomains)
	require.True(t, interfaces[0].IPv6RouteUnavailable)
	require.False(t, interfaces[0].IPv4RouteUnavailable)
	require.False(t, interfaces[1].IPv6RouteUnavailable)
	require.True(t, interfaces[1].IPv4RouteUnavailable)
	require.False(t, interfaces[2].IPv6RouteUnavailable)
	require.False(t, interfaces[2].IPv4RouteUnavailable)
}

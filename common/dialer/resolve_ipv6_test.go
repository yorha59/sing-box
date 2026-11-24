package dialer

import (
	"net/netip"
	"slices"
	"testing"
)

func TestUsableDirectAddresses(t *testing.T) {
	ipv6 := netip.MustParseAddr("2001:db8::1")
	privateIPv6 := netip.MustParseAddr("fd00::1")
	ipv4 := netip.MustParseAddr("192.0.2.1")
	addresses := []netip.Addr{ipv6, privateIPv6, ipv4}

	if got := usableDirectAddresses(addresses, false, true); !slices.Equal(got, []netip.Addr{privateIPv6, ipv4}) {
		t.Fatalf("got %v, want private IPv6 and IPv4 candidates", got)
	}
	if !slices.Equal(addresses, []netip.Addr{ipv6, privateIPv6, ipv4}) {
		t.Fatalf("original address list was modified: %v", addresses)
	}
	onlyIPv6 := []netip.Addr{ipv6}
	if got := usableDirectAddresses(onlyIPv6, false, true); !slices.Equal(got, onlyIPv6) {
		t.Fatalf("got %v, want %v", got, onlyIPv6)
	}
}

func TestUsableDirectAddressesOnIPv6OnlyRoute(t *testing.T) {
	ipv4 := netip.MustParseAddr("192.0.2.1")
	mappedIPv4 := netip.MustParseAddr("::ffff:192.0.2.2")
	privateIPv4 := netip.MustParseAddr("192.168.1.1")
	nat64 := netip.MustParseAddr("64:ff9b::c000:201")
	addresses := []netip.Addr{ipv4, mappedIPv4, privateIPv4, nat64}
	if got := usableDirectAddresses(addresses, true, false); !slices.Equal(got, []netip.Addr{privateIPv4, nat64}) {
		t.Fatalf("got %v, want private IPv4 and DNS64 candidates", got)
	}
	for _, input := range [][]netip.Addr{{ipv4, mappedIPv4}, {nat64}} {
		if got := usableDirectAddresses(input, true, false); !slices.Equal(got, input) {
			t.Fatalf("single-family input %v changed to %v", input, got)
		}
	}
}

package providers

import (
	"net/netip"
	"net/url"
	"testing"
)

func TestCoverDestinationPolicy(t *testing.T) {
	for address, wanted := range map[string]bool{
		"https://coverartarchive.org/release/test/front-500": true,
		"https://ia600001.us.archive.org/1/items/cover.jpg":  true,
		"https://i.scdn.co/image/cover":                      true,
		"https://f4.bcbits.com/img/a123_10.jpg":              true,
		"https://f4.bcbits.com/stream/audio":                 false,
		"https://f4.bcbits.com.evil.example/img/a123_10.jpg": false,
		"https://coverartarchive.org.evil.example/cover":     false,
		"https://i.scdn.co:8443/image":                       false,
		"https://127.0.0.1/cover":                            false,
		"http://coverartarchive.org/release":                 false,
	} {
		u, err := url.Parse(address)
		if err != nil || allowedArtworkURL(u) != wanted {
			t.Errorf("unexpected result for %s", address)
		}
	}
	for address, wanted := range map[string]bool{"127.0.0.1": false, "169.254.169.254": false, "10.0.0.2": false, "::1": false, "::ffff:10.0.0.7": false, "8.8.8.8": true} {
		if publicAddress(netip.MustParseAddr(address)) != wanted {
			t.Errorf("unexpected IP check for %s", address)
		}
	}
}

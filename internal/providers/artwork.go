package providers

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"willem/internal/audio"
)

var ErrArtworkDestination = errors.New("artwork destination is not allowed")

func allowedArtworkURL(u *url.URL) bool {
	if u.Scheme != "https" || u.User != nil || (u.Port() != "" && u.Port() != "443") {
		return false
	}
	host := strings.ToLower(u.Hostname())
	switch host {
	case "coverartarchive.org", "archive.org", "i.scdn.co", "image-cdn-ak.spotifycdn.com", "cdn-images.dzcdn.net", "e-cdns-images.dzcdn.net", "i.discogs.com", "img.discogs.com":
		return true
	default:
		return strings.HasSuffix(host, ".archive.org")
	}
}

func publicAddress(address netip.Addr) bool {
	address = address.Unmap()
	return address.IsGlobalUnicast() && !address.IsPrivate() && !address.IsLinkLocalUnicast() &&
		!netip.MustParsePrefix("100.64.0.0/10").Contains(address)
}

func DownloadArtwork(ctx context.Context, rawURL string) ([]byte, error) {
	target, err := url.Parse(rawURL)
	if err != nil || !allowedArtworkURL(target) {
		return nil, ErrArtworkDestination
	}
	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(address)
			if err != nil {
				return nil, ErrArtworkDestination
			}
			resolved, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
			if err != nil {
				return nil, ErrArtworkDestination
			}
			dialer := net.Dialer{Timeout: 4 * time.Second}
			for _, ip := range resolved {
				if !publicAddress(ip) {
					continue
				}
				conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
				if err == nil {
					return conn, nil
				}
			}
			return nil, ErrArtworkDestination
		},
	}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 10 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) > 4 || !allowedArtworkURL(req.URL) {
			return ErrArtworkDestination
		}
		return nil
	}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return nil, ErrArtworkDestination
	}
	response, err := client.Do(req)
	if err != nil {
		return nil, ErrArtworkDestination
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, HTTPError{response.StatusCode}
	}
	payload, err := io.ReadAll(io.LimitReader(response.Body, audio.MaxDisplayArtworkBytes+1))
	if err != nil || len(payload) > audio.MaxDisplayArtworkBytes {
		return nil, errors.New("artwork exceeds the size limit")
	}
	return payload, nil
}

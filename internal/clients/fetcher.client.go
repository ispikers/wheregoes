package clients

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"os"
	"strconv"
	"syscall"
	"time"
)

var reservedPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("2002::/16"),
}

type FetcherResponse struct {
	StatusCode int
	Headers    http.Header
}

type FetcherClient interface {
	Fetch(context context.Context, url string) (FetcherResponse, error)
}

type defaultHttpFetcherClient struct {
	client *http.Client
}

func (f *defaultHttpFetcherClient) Fetch(ctx context.Context, url string) (FetcherResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return FetcherResponse{}, err
	}

	req.Header.Add("User-Agent", "wheregoes")
	req.Header.Add("Accept", "*/*")
	res, err := f.client.Do(req)
	if err != nil {
		return FetcherResponse{}, err
	}

	return FetcherResponse{
		StatusCode: res.StatusCode,
		Headers:    res.Header,
	}, nil
}

func NewHttpFetcherClient() FetcherClient {
	return &defaultHttpFetcherClient{
		client: &http.Client{
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func isPublicAddr(addr netip.Addr) bool {
	addr = addr.Unmap()
	if !addr.IsGlobalUnicast() || addr.IsPrivate() {
		return false
	}
	for _, prefix := range reservedPrefixes {
		if prefix.Contains(addr) {
			return false
		}
	}
	return true
}

func refuseNonPublicAddr(_, address string, _ syscall.RawConn) error {
	addrPort, err := netip.ParseAddrPort(address)
	if err != nil {
		return err
	}
	if !isPublicAddr(addrPort.Addr()) {
		return fmt.Errorf("refusing to connect to non-public address")
	}
	return nil
}

func NewPublicHttpFetcherClient() FetcherClient {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	// A proxy would connect on our behalf and bypass the address check.
	transport.Proxy = nil
	transport.DialContext = (&net.Dialer{
		Timeout: 10 * time.Second,
		Control: refuseNonPublicAddr,
	}).DialContext

	return &defaultHttpFetcherClient{
		client: &http.Client{
			Transport: transport,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func NewFetcherClientFromEnv(disableLocalByDefault bool) (FetcherClient, error) {
	disableLocal := disableLocalByDefault
	if value := os.Getenv("DISABLE_LOCAL"); value != "" {
		var err error
		if disableLocal, err = strconv.ParseBool(value); err != nil {
			return nil, fmt.Errorf("invalid DISABLE_LOCAL value %q: use true or false", value)
		}
	}

	if disableLocal {
		return NewPublicHttpFetcherClient(), nil
	}
	return NewHttpFetcherClient(), nil
}

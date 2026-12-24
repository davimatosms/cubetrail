// Package webpage reads public pages as text. It never reaches the internal network.
package webpage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"

	"golang.org/x/net/html/charset"
)

const (
	timeout      = 20 * time.Second
	maxPageBytes = 3 << 20
	maxRedirects = 5
)

var errInternal = errors.New("this address is in the internal network, which agents cannot reach")

// Page is what a reader sees, without scripts and menus.
type Page struct {
	URL   string // After the redirects.
	Title string
	Text  string
}

// Reader reads pages. The zero value is ready to use.
type Reader struct {
	allow func(netip.Addr) bool // Only the tests change it.
}

// ParseAddress accepts only what a public page can have.
func ParseAddress(address string) (*url.URL, error) {
	parsed, err := url.Parse(strings.TrimSpace(address))
	if err != nil || parsed.Scheme != "https" && parsed.Scheme != "http" || parsed.Hostname() == "" {
		return nil, errors.New("send a complete address that starts with https://")
	}
	if parsed.User != nil {
		return nil, errors.New("the address cannot have a user or password")
	}
	parsed.Fragment = ""
	return parsed, nil
}

// RefuseInternal catches the plain internal addresses before anyone is asked to approve them.
// Read checks again after resolving the name.
func RefuseInternal(address *url.URL) error {
	host := strings.ToLower(strings.TrimSuffix(address.Hostname(), "."))
	literal, err := netip.ParseAddr(host)
	if host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") || err == nil && !isPublic(literal.Unmap()) {
		return errInternal
	}
	return nil
}

// Read returns the text of a page. It follows redirects only inside the same site, because
// the user approved one site.
func (r Reader) Read(ctx context.Context, address *url.URL) (Page, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	allow := r.allow
	if allow == nil {
		allow = isPublic
	}
	dialer := guardedDialer(allow)
	// Without a proxy, which would connect in our place and skip the check.
	transport := &http.Transport{DialContext: dialer.DialContext, ForceAttemptHTTP2: true, DisableKeepAlives: true}
	client := &http.Client{Transport: transport, CheckRedirect: func(next *http.Request, previous []*http.Request) error {
		if len(previous) > maxRedirects {
			return errors.New("the page redirects too many times")
		}
		if !strings.EqualFold(next.URL.Hostname(), address.Hostname()) {
			return fmt.Errorf("the page moved to another site, %s. Read that address if it makes sense", next.URL.Redacted())
		}
		return nil
	}}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address.String(), nil)
	if err != nil {
		return Page{}, err
	}
	request.Header.Set("User-Agent", "CubeTrail")
	request.Header.Set("Accept", "text/html, text/plain, application/json;q=0.9, */*;q=0.1")
	response, err := client.Do(request)
	if err != nil {
		var failure *url.Error
		if errors.As(err, &failure) {
			err = failure.Err // Without the address, which the agent already knows.
		}
		return Page{}, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return Page{}, fmt.Errorf("the site answered %s", response.Status)
	}
	kind, _, _ := mime.ParseMediaType(response.Header.Get("Content-Type"))
	isHTML := kind == "text/html" || kind == "application/xhtml+xml"
	if !isHTML && !strings.HasPrefix(kind, "text/") && kind != "application/json" && !strings.HasSuffix(kind, "+json") && !strings.HasSuffix(kind, "xml") {
		return Page{}, fmt.Errorf("this is not a page with text, but %q", kind)
	}
	body, err := charset.NewReader(io.LimitReader(response.Body, maxPageBytes), response.Header.Get("Content-Type"))
	if err != nil {
		return Page{}, err
	}
	page := Page{URL: response.Request.URL.String()}
	if isHTML {
		page.Title, page.Text, err = extract(body, response.Request.URL)
		return page, err
	}
	content, err := io.ReadAll(body)
	page.Text = strings.ToValidUTF8(string(content), "\uFFFD")
	return page, err
}

// PublicDialer connects only to public addresses.
func PublicDialer() *net.Dialer { return guardedDialer(isPublic) }

func guardedDialer(allow func(netip.Addr) bool) *net.Dialer {
	return &net.Dialer{Control: func(_, address string, _ syscall.RawConn) error {
		// Checked here, after the name was resolved, so that a public name cannot hide an
		// internal address.
		target, err := netip.ParseAddrPort(address)
		if err != nil || !allow(target.Addr().Unmap()) {
			return errInternal
		}
		return nil
	}}
}

// internalRanges are not covered by the methods of netip.
var internalRanges = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"), // Carrier networks and VPNs such as Tailscale.
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"), // These carry an IPv4 address inside.
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("2001::/32"),
	netip.MustParsePrefix("fec0::/10"),
}

func isPublic(address netip.Addr) bool {
	if !address.IsGlobalUnicast() || address.IsPrivate() {
		return false
	}
	for _, internal := range internalRanges {
		if internal.Contains(address) {
			return false
		}
	}
	return true
}

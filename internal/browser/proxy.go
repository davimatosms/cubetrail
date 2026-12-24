package browser

import (
	"context"
	"io"
	"net"
	"net/http"
	"time"
)

// guardProxy is the only way out of the browser. It refuses the internal network after the
// name is resolved, which the browser alone would not do.
type guardProxy struct {
	dialer *net.Dialer
	server *http.Server
	client *http.Transport
	addr   string
}

func startProxy(dialer *net.Dialer) (*guardProxy, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	proxy := &guardProxy{dialer: dialer, addr: listener.Addr().String(), client: &http.Transport{DialContext: dialer.DialContext}}
	proxy.server = &http.Server{Handler: proxy, ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = proxy.server.Serve(listener) }()
	return proxy, nil
}

func (p *guardProxy) close() {
	_ = p.server.Close()
	p.client.CloseIdleConnections()
}

func (p *guardProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodConnect {
		p.tunnel(w, r)
		return
	}
	if !r.URL.IsAbs() || r.URL.Scheme != "http" {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	request := r.Clone(r.Context())
	request.RequestURI = ""
	request.Header.Del("Proxy-Connection")
	response, err := p.client.RoundTrip(request)
	if err != nil {
		http.Error(w, "CubeTrail could not open this address", http.StatusBadGateway)
		return
	}
	defer response.Body.Close()
	for name, values := range response.Header {
		w.Header()[name] = values
	}
	w.WriteHeader(response.StatusCode)
	_, _ = io.Copy(w, response.Body)
}

func (p *guardProxy) tunnel(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	target, err := p.dialer.DialContext(ctx, "tcp", r.Host)
	if err != nil {
		http.Error(w, "CubeTrail could not open this address", http.StatusBadGateway)
		return
	}
	defer target.Close()
	source, buffered, err := http.NewResponseController(w).Hijack()
	if err != nil {
		return
	}
	defer source.Close()
	if _, err := io.WriteString(source, "HTTP/1.1 200 Connection established\r\n\r\n"); err != nil {
		return
	}
	ended := make(chan struct{}, 2)
	go func() { _, _ = io.Copy(target, buffered); ended <- struct{}{} }()
	go func() { _, _ = io.Copy(source, target); ended <- struct{}{} }()
	<-ended
}

package probe

import (
	"net"
	"net/http"
	"time"
)

func newTransport() *http.Transport {
	val, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		val = &http.Transport{}
	}
	transport := val.Clone()
	dialer := &net.Dialer{
		Timeout:   5 * time.Second,
		KeepAlive: 30 * time.Second,
	}
	transport.DialContext = dialer.DialContext
	transport.TLSHandshakeTimeout = 5 * time.Second
	transport.ResponseHeaderTimeout = 5 * time.Second
	transport.MaxIdleConns = 100
	transport.MaxIdleConnsPerHost = 10
	transport.IdleConnTimeout = 90 * time.Second
	return transport
}

package lan

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"net/netip"
	"time"
)

const (
	certProbeTimeout    = 4 * time.Second
	rebindLookupTimeout = 3 * time.Second
)

// probeCert prüft den eigenen Caddy gegen die System-Roots: Nur eine öffentlich vertrauenswürdige Kette gilt
// als „grün", ein abgelaufenes Zertifikat ist certExpired, alles andere certNone.
func probeCert(ctx context.Context, addr, serverName string) certState {
	dialer := &tls.Dialer{NetDialer: &net.Dialer{Timeout: certProbeTimeout}, Config: &tls.Config{ServerName: serverName}}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return classifyHandshakeError(err)
	}
	_ = conn.Close()
	return certValid
}

func classifyHandshakeError(err error) certState {
	var invalid x509.CertificateInvalidError
	if errors.As(err, &invalid) && invalid.Reason == x509.Expired {
		return certExpired
	}
	return certNone
}

// checkRebind: Löst der eigene Name nicht auf die LAN-IP auf, greift vermutlich der DNS-Rebind-Schutz des
// Routers, und die grüne Adresse ist im WLAN unerreichbar.
func checkRebind(ctx context.Context, hostname string, lanIP netip.Addr, lookup func(context.Context, string) ([]netip.Addr, error)) bool {
	ctx, cancel := context.WithTimeout(ctx, rebindLookupTimeout)
	defer cancel()

	addrs, err := lookup(ctx, hostname)
	if err != nil {
		return false
	}
	for _, a := range addrs {
		if a.Unmap() == lanIP {
			return true
		}
	}
	return false
}

// systemLookupIP fragt den System-Resolver, also den Router: So lösen auch die Handys im WLAN auf.
func systemLookupIP(ctx context.Context, host string) ([]netip.Addr, error) {
	return net.DefaultResolver.LookupNetIP(ctx, "ip4", host)
}

package sarama

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"math/big"
	"net"
	"sync/atomic"
	"testing"
	"time"
)

// selfSignedTLSConfig returns a server TLS config with a certificate for 127.0.0.1.
func selfSignedTLSConfig(t *testing.T) *tls.Config {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "127.0.0.1"},
		IPAddresses:  []net.IP{net.IPv4(127, 0, 0, 1)},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}
}

// startClosingProxy mimics a TLS-passthrough proxy with no backend: it accepts
// the TCP connection, reads the ClientHello, then closes cleanly (FIN), so the
// client's TLS handshake reads EOF. It reads before closing on purpose: closing
// with unread data would send RST instead, which Sarama already recovers from.
func startClosingProxy(t *testing.T) (addr string, accepted *int32) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	accepted = new(int32)
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			atomic.AddInt32(accepted, 1)
			buf := make([]byte, 4096)
			_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
			_, _ = conn.Read(buf)
			_ = conn.Close()
		}
	}()
	return ln.Addr().String(), accepted
}

// A TLS handshake that reads EOF leaves the tls.Conn returning the same error
// forever without network I/O. If the seed broker is kept open after that, every
// later metadata refresh reuses it and fails, even once Kafka is reachable again.
func TestClientRecoversFromTLSHandshakeEOFOnSeedBroker(t *testing.T) {
	listener, err := tls.Listen("tcp", "127.0.0.1:0", selfSignedTLSConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	good := NewMockBrokerListener(t, 1, listener)
	defer good.Close()
	good.SetHandlerByMap(map[string]MockResponse{
		"MetadataRequest": NewMockMetadataResponse(t).SetBroker(good.Addr(), good.BrokerID()),
	})

	config := NewTestConfig()
	config.Net.TLS.Enable = true
	config.Net.TLS.Config = &tls.Config{InsecureSkipVerify: true}
	config.Metadata.Retry.Max = 0
	config.Metadata.RefreshFrequency = 0

	cl, err := NewClient([]string{good.Addr()}, config)
	if err != nil {
		t.Fatal(err)
	}
	defer safeClose(t, cl)
	c := cl.(*client)

	proxyAddr, accepted := startClosingProxy(t)
	bad := NewBroker(proxyAddr)
	c.lock.Lock()
	c.seedBrokers = append([]*Broker{bad}, c.seedBrokers...)
	c.lock.Unlock()

	err = c.RefreshMetadata()
	if !errors.Is(err, ErrFetchMetadataEOF) {
		t.Fatalf("first refresh: want ErrFetchMetadataEOF, got %v", err)
	}
	if connected, _ := bad.Connected(); connected {
		t.Error("the seed broker that hit the handshake EOF must be closed")
	}
	c.lock.RLock()
	stillFirst := len(c.seedBrokers) > 0 && c.seedBrokers[0] == bad
	c.lock.RUnlock()
	if stillFirst {
		t.Error("the seed broker that hit the handshake EOF must be deregistered")
	}

	for i := 0; i < 3; i++ {
		if err := c.RefreshMetadata(); err != nil {
			t.Fatalf("refresh %d after the EOF: want success via the next seed, got %v", i+2, err)
		}
	}
	if n := atomic.LoadInt32(accepted); n != 1 {
		t.Errorf("closing proxy accepted %d connections, want 1", n)
	}
}

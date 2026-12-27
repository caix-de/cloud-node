// Package tunnel implements the TLS connections to the access servers.
package tunnel

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"net"
	"time"
)

// Debug enables additional log output.
var Debug = false

const dialTimeout = 5 * time.Second

// Keyring holds the PEM encoded credentials of a TLS client.
type Keyring struct {
	Certificate string `json:"certificate"`
	Key         string `json:"key"`
	CA          string `json:"ca"`
}

// Validate checks that the credentials can be used.
func (k Keyring) Validate() error {
	_, err := newTLSConfig(k)
	return err
}

// newTLSConfig builds a TLS 1.3 client configuration that checks the server
// certificate against the CA of the keyring, but does not check the host name.
func newTLSConfig(keyring Keyring) (*tls.Config, error) {
	caPool := x509.NewCertPool()
	if !caPool.AppendCertsFromPEM([]byte(keyring.CA)) {
		return nil, fmt.Errorf("could not add CA certificate")
	}

	clientCert, err := tls.X509KeyPair([]byte(keyring.Certificate), []byte(keyring.Key))
	if err != nil {
		return nil, fmt.Errorf("could not load client certificate: %w", err)
	}

	return &tls.Config{
		Certificates: []tls.Certificate{clientCert},
		RootCAs:      caPool,
		MinVersion:   tls.VersionTLS13,
		MaxVersion:   tls.VersionTLS13,
		// Disables the built-in verification including the host name check.
		// VerifyPeerCertificate verifies the CA signature instead.
		InsecureSkipVerify:    true,
		VerifyPeerCertificate: verifySignedBy(caPool),
	}, nil
}

// verifySignedBy returns a verifier for server certificates issued by roots.
func verifySignedBy(roots *x509.CertPool) func([][]byte, [][]*x509.Certificate) error {
	return func(rawCerts [][]byte, _ [][]*x509.Certificate) error {
		if len(rawCerts) == 0 {
			return nil
		}

		cert, err := x509.ParseCertificate(rawCerts[0])
		if err != nil {
			return err
		}

		opts := x509.VerifyOptions{
			Roots:     roots,
			KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		}
		if _, err := cert.Verify(opts); err != nil {
			log.Printf("✗ Server certificate is not signed by the CA: %v", err)
			return err
		}

		log.Println("✓ Server certificate is signed by the CA")
		return nil
	}
}

// dial connects to an access server.
func dial(ctx context.Context, keyring Keyring, serverAddress string, timeout time.Duration) (*tls.Conn, error) {
	tlsConfig, err := newTLSConfig(keyring)
	if err != nil {
		return nil, err
	}
	dialer := &tls.Dialer{NetDialer: &net.Dialer{Timeout: timeout}, Config: tlsConfig}
	conn, err := dialer.DialContext(ctx, "tcp", serverAddress)
	if err != nil {
		return nil, err
	}
	return conn.(*tls.Conn), nil
}

func logTLSState(conn *tls.Conn) {
	state := conn.ConnectionState()
	log.Println("✓ TLS 1.3 tunnel established")
	log.Printf("✓ Cipher suite: %s", tls.CipherSuiteName(state.CipherSuite))

	if Debug && len(state.PeerCertificates) > 0 {
		log.Printf("✓ Server certificate: CN=%s, Org=%v",
			state.PeerCertificates[0].Subject.CommonName,
			state.PeerCertificates[0].Subject.Organization)
	}
}

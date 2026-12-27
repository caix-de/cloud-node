package tunnel

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"testing"
	"time"
)

type testCA struct {
	cert *x509.Certificate
	key  ed25519.PrivateKey
	pem  string
}

func certificateTemplate(name string) *x509.Certificate {
	return &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: name},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
	}
}

func encodePEM(blockType string, der []byte) string {
	return string(pem.EncodeToMemory(&pem.Block{Type: blockType, Bytes: der}))
}

func newTestCA(t *testing.T) testCA {
	t.Helper()
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := certificateTemplate("test CA")
	template.IsCA = true
	template.BasicConstraintsValid = true
	template.KeyUsage = x509.KeyUsageCertSign
	der, err := x509.CreateCertificate(rand.Reader, template, template, public, private)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return testCA{cert: cert, key: private, pem: encodePEM("CERTIFICATE", der)}
}

// issue returns certificate and key as PEM.
func (ca testCA) issue(t *testing.T, usage x509.ExtKeyUsage) (string, string) {
	t.Helper()
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := certificateTemplate("unrelated.host.name")
	template.ExtKeyUsage = []x509.ExtKeyUsage{usage}
	der, err := x509.CreateCertificate(rand.Reader, template, ca.cert, public, ca.key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(private)
	if err != nil {
		t.Fatal(err)
	}
	return encodePEM("CERTIFICATE", der), encodePEM("PRIVATE KEY", keyDER)
}

// handshake connects to a TLS server using the given certificate.
func handshake(t *testing.T, keyring Keyring, serverCert, serverKey string) error {
	t.Helper()
	pair, err := tls.X509KeyPair([]byte(serverCert), []byte(serverKey))
	if err != nil {
		t.Fatal(err)
	}
	listener, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{pair}})
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	go func() {
		if conn, err := listener.Accept(); err == nil {
			conn.(*tls.Conn).Handshake()
			conn.Close()
		}
	}()

	config, err := newTLSConfig(keyring)
	if err != nil {
		t.Fatal(err)
	}
	conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 5 * time.Second}, "tcp", listener.Addr().String(), config)
	if err != nil {
		return err
	}
	return conn.Close()
}

func TestServerVerification(t *testing.T) {
	ca, otherCA := newTestCA(t), newTestCA(t)
	clientCert, clientKey := ca.issue(t, x509.ExtKeyUsageClientAuth)
	keyring := Keyring{Certificate: clientCert, Key: clientKey, CA: ca.pem}

	tests := []struct {
		name   string
		issuer testCA
		usage  x509.ExtKeyUsage
		valid  bool
	}{
		{"own CA, any host name", ca, x509.ExtKeyUsageServerAuth, true},
		{"foreign CA", otherCA, x509.ExtKeyUsageServerAuth, false},
		{"client certificate as server", ca, x509.ExtKeyUsageClientAuth, false},
	}
	for _, test := range tests {
		cert, key := test.issuer.issue(t, test.usage)
		if err := handshake(t, keyring, cert, key); (err == nil) != test.valid {
			t.Errorf("%s: %v", test.name, err)
		}
	}
}

func TestInvalidKeyring(t *testing.T) {
	ca := newTestCA(t)
	for _, keyring := range []Keyring{{}, {CA: ca.pem}} {
		if _, err := newTLSConfig(keyring); err == nil {
			t.Error("expected an error")
		}
	}
}

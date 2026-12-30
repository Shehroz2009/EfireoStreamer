package server

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"time"
)

// EnsureSelfSignedTLS returns a TLS certificate for the given hostnames/IPs,
// generating and caching a self-signed ECDSA certificate on disk.
// Returns nil if generation fails and the caller should fall back to plain HTTP.
func EnsureSelfSignedTLS(cacheDir string, extraHosts []string) (*tls.Certificate, error) {
	certPath := filepath.Join(cacheDir, "tls-cert.pem")
	keyPath := filepath.Join(cacheDir, "tls-key.pem")

	// Try loading an existing certificate that is still valid and covers current LAN IPs.
	if cert, ok := loadTLSCert(certPath, keyPath, extraHosts); ok {
		return cert, nil
	}

	cert, err := generateSelfSignedCert(extraHosts)
	if err != nil {
		return nil, err
	}
	if err := writeTLSCertFiles(certPath, keyPath, cert); err != nil {
		// Still usable in-memory even if persistence fails.
		_ = err
	}
	return cert, nil
}

func loadTLSCert(certPath, keyPath string, requiredHosts []string) (*tls.Certificate, bool) {
	certPEM, err := os.ReadFile(certPath)
	if err != nil {
		return nil, false
	}
	keyPEM, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, false
	}
	cert, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return nil, false
	}
	// Reject expired certificates or certificates missing any current LAN IP so they get regenerated.
	if len(cert.Certificate) > 0 {
		if x509cert, err := x509.ParseCertificate(cert.Certificate[0]); err == nil {
			if time.Now().After(x509cert.NotAfter) {
				return nil, false
			}
			for _, h := range requiredHosts {
				ip := net.ParseIP(h)
				if ip == nil {
					continue
				}
				found := false
				for _, certIP := range x509cert.IPAddresses {
					if certIP.Equal(ip) {
						found = true
						break
					}
				}
				if !found {
					return nil, false
				}
			}
			return &cert, true
		}
	}
	return &cert, true
}

func generateSelfSignedCert(extraHosts []string) (*tls.Certificate, error) {
	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate key: %w", err)
	}

	serialLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serialNumber, err := rand.Int(rand.Reader, serialLimit)
	if err != nil {
		return nil, fmt.Errorf("serial: %w", err)
	}

	dnsNames := []string{"localhost"}
	ipAddresses := []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")}
	for _, h := range extraHosts {
		if ip := net.ParseIP(h); ip != nil {
			ipAddresses = append(ipAddresses, ip)
		} else if h != "" {
			dnsNames = append(dnsNames, h)
		}
	}

	template := x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			Organization: []string{"LANStream"},
			CommonName:   "LANStream Local",
		},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(10 * 365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
		DNSNames:              dnsNames,
		IPAddresses:           ipAddresses,
	}

	derBytes, err := x509.CreateCertificate(rand.Reader, &template, &template, &privateKey.PublicKey, privateKey)
	if err != nil {
		return nil, fmt.Errorf("create certificate: %w", err)
	}

	cert := &tls.Certificate{
		Certificate: [][]byte{derBytes},
		PrivateKey:  privateKey,
	}
	return cert, nil
}

func writeTLSCertFiles(certPath, keyPath string, cert *tls.Certificate) error {
	if err := os.MkdirAll(filepath.Dir(certPath), 0o700); err != nil {
		return err
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Certificate[0]})
	keyDER, err := x509.MarshalECPrivateKey(cert.PrivateKey.(*ecdsa.PrivateKey))
	if err != nil {
		return err
	}
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})

	if err := os.WriteFile(certPath, certPEM, 0o600); err != nil {
		return err
	}
	return os.WriteFile(keyPath, keyPEM, 0o600)
}
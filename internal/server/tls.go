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

const (
	caCertFilename   = "efireostreamer-ca.crt"
	caKeyFilename    = "efireostreamer-ca.key"
	leafCertFilename = "tls-cert.pem"
	leafKeyFilename  = "tls-key.pem"
)

// EnsureSelfSignedTLS returns a TLS certificate signed by a persistent local Root CA,
// rotating only the leaf certificate if expired or missing any current LAN IP.
func EnsureSelfSignedTLS(cacheDir string, extraHosts []string) (*tls.Certificate, error) {
	leaf, _, _, err := EnsureTLSWithCA(cacheDir, extraHosts)
	return leaf, err
}

// EnsureTLSWithCA loads or creates a persistent 10-year Root CA and a leaf server
// certificate signed by that CA covering localhost, loopback IPs, and extraHosts.
// When LAN IPs change, only the leaf certificate is regenerated so devices with
// the Root CA installed never need to reinstall it.
func EnsureTLSWithCA(cacheDir string, extraHosts []string) (*tls.Certificate, []byte, string, error) {
	caCertPath := filepath.Join(cacheDir, caCertFilename)
	caKeyPath := filepath.Join(cacheDir, caKeyFilename)
	leafCertPath := filepath.Join(cacheDir, leafCertFilename)
	leafKeyPath := filepath.Join(cacheDir, leafKeyFilename)

	caCert, caKey, caPEM, err := loadOrCreateRootCA(caCertPath, caKeyPath)
	if err != nil {
		return nil, nil, "", err
	}

	if leaf, ok := loadValidLeafCert(leafCertPath, leafKeyPath, caCert, extraHosts); ok {
		return leaf, caPEM, caCertPath, nil
	}

	leaf, leafDER, leafKey, err := generateLeafCert(caCert, caKey, extraHosts)
	if err != nil {
		return nil, nil, "", err
	}
	_ = writeLeafCertFiles(leafCertPath, leafKeyPath, leafDER, leafKey)
	return leaf, caPEM, caCertPath, nil
}

func loadOrCreateRootCA(certPath, keyPath string) (*x509.Certificate, *ecdsa.PrivateKey, []byte, error) {
	if cert, key, pemBytes, ok := loadRootCA(certPath, keyPath); ok {
		return cert, key, pemBytes, nil
	}

	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("generate CA key: %w", err)
	}
	serialLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serialNumber, err := rand.Int(rand.Reader, serialLimit)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("CA serial: %w", err)
	}

	tmpl := &x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			Organization: []string{"EfireoStreamer"},
			CommonName:   "EfireoStreamer Local Root CA",
		},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(10 * 365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
		MaxPathLenZero:        true,
	}

	derBytes, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &privateKey.PublicKey, privateKey)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("create CA certificate: %w", err)
	}
	caCert, err := x509.ParseCertificate(derBytes)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("parse CA certificate: %w", err)
	}

	caPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: derBytes})
	_ = writeCertAndKey(certPath, keyPath, caPEM, privateKey)
	return caCert, privateKey, caPEM, nil
}

func loadRootCA(certPath, keyPath string) (*x509.Certificate, *ecdsa.PrivateKey, []byte, bool) {
	certPEM, err := os.ReadFile(certPath)
	if err != nil {
		return nil, nil, nil, false
	}
	keyPEM, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, nil, nil, false
	}
	block, _ := pem.Decode(certPEM)
	if block == nil {
		return nil, nil, nil, false
	}
	caCert, err := x509.ParseCertificate(block.Bytes)
	if err != nil || !caCert.IsCA || time.Now().After(caCert.NotAfter) {
		return nil, nil, nil, false
	}
	keyBlock, _ := pem.Decode(keyPEM)
	if keyBlock == nil {
		return nil, nil, nil, false
	}
	caKey, err := x509.ParseECPrivateKey(keyBlock.Bytes)
	if err != nil {
		return nil, nil, nil, false
	}
	return caCert, caKey, certPEM, true
}

func loadValidLeafCert(certPath, keyPath string, caCert *x509.Certificate, requiredHosts []string) (*tls.Certificate, bool) {
	certPEM, err := os.ReadFile(certPath)
	if err != nil {
		return nil, false
	}
	keyPEM, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, false
	}
	cert, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil || len(cert.Certificate) == 0 {
		return nil, false
	}
	leafX509, err := x509.ParseCertificate(cert.Certificate[0])
	if err != nil {
		return nil, false
	}
	if time.Now().After(leafX509.NotAfter) {
		return nil, false
	}
	if err := leafX509.CheckSignatureFrom(caCert); err != nil {
		return nil, false
	}
	for _, h := range requiredHosts {
		ip := net.ParseIP(h)
		if ip == nil {
			continue
		}
		found := false
		for _, certIP := range leafX509.IPAddresses {
			if certIP.Equal(ip) {
				found = true
				break
			}
		}
		if !found {
			return nil, false
		}
	}
	cert.Certificate = [][]byte{cert.Certificate[0], caCert.Raw}
	return &cert, true
}

func generateLeafCert(caCert *x509.Certificate, caKey *ecdsa.PrivateKey, extraHosts []string) (*tls.Certificate, []byte, *ecdsa.PrivateKey, error) {
	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("generate leaf key: %w", err)
	}
	serialLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serialNumber, err := rand.Int(rand.Reader, serialLimit)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("leaf serial: %w", err)
	}

	dnsNames := []string{"localhost"}
	ipAddresses := []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")}
	for _, h := range extraHosts {
		if ip := net.ParseIP(h); ip != nil {
			dup := false
			for _, existing := range ipAddresses {
				if existing.Equal(ip) {
					dup = true
					break
				}
			}
			if !dup {
				ipAddresses = append(ipAddresses, ip)
			}
		} else if h != "" && h != "localhost" {
			dup := false
			for _, existing := range dnsNames {
				if existing == h {
					dup = true
					break
				}
			}
			if !dup {
				dnsNames = append(dnsNames, h)
			}
		}
	}

	tmpl := &x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			Organization: []string{"EfireoStreamer"},
			CommonName:   "EfireoStreamer Local",
		},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(3 * 365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  false,
		DNSNames:              dnsNames,
		IPAddresses:           ipAddresses,
	}

	derBytes, err := x509.CreateCertificate(rand.Reader, tmpl, caCert, &privateKey.PublicKey, caKey)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("create leaf certificate: %w", err)
	}

	leaf := &tls.Certificate{
		Certificate: [][]byte{derBytes, caCert.Raw},
		PrivateKey:  privateKey,
	}
	return leaf, derBytes, privateKey, nil
}

func writeLeafCertFiles(certPath, keyPath string, leafDER []byte, key *ecdsa.PrivateKey) error {
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: leafDER})
	return writeCertAndKey(certPath, keyPath, certPEM, key)
}

func writeCertAndKey(certPath, keyPath string, certPEM []byte, key *ecdsa.PrivateKey) error {
	if err := os.MkdirAll(filepath.Dir(certPath), 0o700); err != nil {
		return err
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return err
	}
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})

	if err := os.WriteFile(certPath, certPEM, 0o600); err != nil {
		return err
	}
	return os.WriteFile(keyPath, keyPEM, 0o600)
}

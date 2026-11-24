// Command embassy-devca creates a development certificate authority and one
// TLS certificate per Embassy node for the two-node demo (F-FND-08, F-GW-01).
//
//	go run ./cmd/embassy-devca -out ../../dev/embassy/certs -nodes node-a,node-b
//
// Output (PEM):
//
//	ca.pem, ca-key.pem          the dev CA (reused on later runs)
//	<node>.pem, <node>-key.pem  leaf certificate (leaf + CA chain) and key
//
// Each leaf is valid for <node>, embassy-<node>, localhost, 127.0.0.1 and ::1,
// plus any -extra-hosts. These certificates are for local development only:
// the CA key sits next to the certificates in plain text.
package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"flag"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	out := flag.String("out", "certs", "output directory")
	nodes := flag.String("nodes", "node-a,node-b", "comma-separated node names")
	extra := flag.String("extra-hosts", "", "comma-separated extra DNS names or IPs for every leaf")
	days := flag.Int("days", 365, "leaf certificate validity in days")
	flag.Parse()

	if err := run(*out, split(*nodes), split(*extra), *days, time.Now()); err != nil {
		fmt.Fprintln(os.Stderr, "embassy-devca:", err)
		os.Exit(1)
	}
}

func run(out string, nodes, extra []string, days int, now time.Time) error {
	if len(nodes) == 0 {
		return errors.New("no nodes given")
	}
	if days < 1 {
		return errors.New("-days must be at least 1")
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	caCert, caKey, err := loadOrCreateCA(out, now)
	if err != nil {
		return err
	}
	for _, n := range nodes {
		if err := writeLeaf(out, n, extra, days, caCert, caKey, now); err != nil {
			return fmt.Errorf("node %s: %w", n, err)
		}
		fmt.Printf("wrote %s.pem and %s-key.pem\n", filepath.Join(out, n), filepath.Join(out, n))
	}
	return nil
}

func loadOrCreateCA(dir string, now time.Time) (*x509.Certificate, *ecdsa.PrivateKey, error) {
	certPath, keyPath := filepath.Join(dir, "ca.pem"), filepath.Join(dir, "ca-key.pem")
	if certPEM, err := os.ReadFile(certPath); err == nil {
		keyPEM, err := os.ReadFile(keyPath)
		if err != nil {
			return nil, nil, fmt.Errorf("ca.pem exists but ca-key.pem cannot be read: %w", err)
		}
		cert, err := parseCert(certPEM)
		if err != nil {
			return nil, nil, fmt.Errorf("ca.pem: %w", err)
		}
		key, err := parseKey(keyPEM)
		if err != nil {
			return nil, nil, fmt.Errorf("ca-key.pem: %w", err)
		}
		if now.After(cert.NotAfter) {
			return nil, nil, fmt.Errorf("the dev CA in %s expired on %s; delete ca.pem and ca-key.pem to make a new one", dir, cert.NotAfter.Format("2006-01-02"))
		}
		return cert, key, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, nil, err
	}

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	tmpl := &x509.Certificate{
		SerialNumber:          serial(),
		Subject:               pkix.Name{CommonName: "Agent Tale Embassy Dev CA", Organization: []string{"Agent Tale (development only)"}},
		NotBefore:             now.Add(-time.Hour),
		NotAfter:              now.AddDate(5, 0, 0),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
		MaxPathLenZero:        true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return nil, nil, err
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, nil, err
	}
	if err := writePEM(certPath, "CERTIFICATE", der, 0o644); err != nil {
		return nil, nil, err
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return nil, nil, err
	}
	if err := writePEM(keyPath, "PRIVATE KEY", keyDER, 0o600); err != nil {
		return nil, nil, err
	}
	fmt.Printf("created dev CA %s\n", certPath)
	return cert, key, nil
}

func writeLeaf(dir, node string, extra []string, days int, ca *x509.Certificate, caKey *ecdsa.PrivateKey, now time.Time) error {
	if strings.ContainsAny(node, `/\ `) || node == "" || node == "ca" {
		return fmt.Errorf("invalid node name %q", node)
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	tmpl := &x509.Certificate{
		SerialNumber: serial(),
		Subject:      pkix.Name{CommonName: node, Organization: []string{"Agent Tale (development only)"}},
		NotBefore:    now.Add(-time.Hour),
		NotAfter:     now.AddDate(0, 0, days),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		// Client auth too: node-to-node peer calls can present the same cert.
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
	}
	for _, h := range append([]string{node, "embassy-" + node, "localhost", "127.0.0.1", "::1"}, extra...) {
		if ip := net.ParseIP(h); ip != nil {
			tmpl.IPAddresses = append(tmpl.IPAddresses, ip)
		} else {
			tmpl.DNSNames = append(tmpl.DNSNames, h)
		}
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, ca, &key.PublicKey, caKey)
	if err != nil {
		return err
	}
	chain := append(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: ca.Raw})...)
	if err := os.WriteFile(filepath.Join(dir, node+".pem"), chain, 0o644); err != nil {
		return err
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return err
	}
	// 0644 on purpose: the node container runs as a non-root user and must be
	// able to read its key from the bind mount. Development certificates only.
	return writePEM(filepath.Join(dir, node+"-key.pem"), "PRIVATE KEY", keyDER, 0o644)
}

func writePEM(path, typ string, der []byte, mode os.FileMode) error {
	return os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: typ, Bytes: der}), mode)
}

func parseCert(b []byte) (*x509.Certificate, error) {
	block, _ := pem.Decode(b)
	if block == nil || block.Type != "CERTIFICATE" {
		return nil, errors.New("no CERTIFICATE block")
	}
	return x509.ParseCertificate(block.Bytes)
}

func parseKey(b []byte) (*ecdsa.PrivateKey, error) {
	block, _ := pem.Decode(b)
	if block == nil {
		return nil, errors.New("no PEM block")
	}
	k, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	ec, ok := k.(*ecdsa.PrivateKey)
	if !ok {
		return nil, errors.New("CA key is not ECDSA")
	}
	return ec, nil
}

func serial() *big.Int {
	n, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 127))
	if err != nil {
		panic(err)
	}
	return n
}

func split(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

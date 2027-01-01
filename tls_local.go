package main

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
	"sort"
	"strings"
	"time"

	"nocmaterialpro.local/suite/internal/core"
)

const autoTLSValidity = 397 * 24 * time.Hour

func tlsMaterialForSettings(st core.Settings, dataDir, advertisedLANIP string) (certFile, keyFile, mode string, regenerated bool, err error) {
	certFile = strings.TrimSpace(st.DashboardTLSCertFile)
	keyFile = strings.TrimSpace(st.DashboardTLSKeyFile)
	if certFile != "" || keyFile != "" {
		if certFile == "" || keyFile == "" {
			return "", "", "custom", false, fmt.Errorf("certificato TLS personalizzato incompleto: specificare sia certificato sia chiave privata")
		}
		if _, err := tls.LoadX509KeyPair(certFile, keyFile); err != nil {
			return "", "", "custom", false, fmt.Errorf("certificato TLS personalizzato non valido: %w", err)
		}
		return certFile, keyFile, "custom", false, nil
	}

	tlsDir := filepath.Join(dataDir, "tls")
	certFile = filepath.Join(tlsDir, "noc_atlas_local_cert.pem")
	keyFile = filepath.Join(tlsDir, "noc_atlas_local_key.pem")
	dnsNames, ips := localTLSIdentities(advertisedLANIP)
	if autoTLSMaterialValid(certFile, keyFile, dnsNames, ips) {
		return certFile, keyFile, "automatic-local", false, nil
	}
	if err := os.MkdirAll(tlsDir, 0700); err != nil {
		return "", "", "automatic-local", false, err
	}
	if err := generateAutoTLSMaterial(certFile, keyFile, dnsNames, ips); err != nil {
		return "", "", "automatic-local", false, err
	}
	return certFile, keyFile, "automatic-local", true, nil
}

func localTLSIdentities(advertisedLANIP string) ([]string, []net.IP) {
	dnsSet := map[string]bool{"localhost": true}
	if host, err := os.Hostname(); err == nil {
		host = strings.TrimSpace(host)
		if host != "" {
			dnsSet[host] = true
		}
	}
	ipSet := map[string]net.IP{
		"127.0.0.1": net.ParseIP("127.0.0.1"),
		"::1":       net.ParseIP("::1"),
	}
	if forced := net.ParseIP(strings.TrimSpace(advertisedLANIP)); forced != nil && allowedTLSLocalIP(forced) {
		ipSet[forced.String()] = forced
	}
	ifaces, _ := net.Interfaces()
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip != nil && allowedTLSLocalIP(ip) {
				ipSet[ip.String()] = ip
			}
		}
	}

	dnsNames := make([]string, 0, len(dnsSet))
	for name := range dnsSet {
		dnsNames = append(dnsNames, name)
	}
	sort.Strings(dnsNames)
	keys := make([]string, 0, len(ipSet))
	for key := range ipSet {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	ips := make([]net.IP, 0, len(keys))
	for _, key := range keys {
		ips = append(ips, ipSet[key])
	}
	return dnsNames, ips
}

func allowedTLSLocalIP(ip net.IP) bool {
	if ip == nil {
		return false
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() {
		return true
	}
	if v4 := ip.To4(); v4 != nil {
		return v4[0] == 100 && v4[1] >= 64 && v4[1] <= 127
	}
	v6 := ip.To16()
	return v6 != nil && ip.To4() == nil && (v6[0]&0xfe) == 0xfc
}

func autoTLSMaterialValid(certFile, keyFile string, dnsNames []string, ips []net.IP) bool {
	pair, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil || len(pair.Certificate) == 0 {
		return false
	}
	cert, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil || time.Until(cert.NotAfter) < 30*24*time.Hour || time.Now().Before(cert.NotBefore) {
		return false
	}
	for _, name := range dnsNames {
		if !containsFold(cert.DNSNames, name) {
			return false
		}
	}
	for _, want := range ips {
		found := false
		for _, have := range cert.IPAddresses {
			if have.Equal(want) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func containsFold(values []string, want string) bool {
	for _, v := range values {
		if strings.EqualFold(v, want) {
			return true
		}
	}
	return false
}

func generateAutoTLSMaterial(certFile, keyFile string, dnsNames []string, ips []net.IP) error {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return fmt.Errorf("generazione chiave TLS: %w", err)
	}
	serialLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serial, err := rand.Int(rand.Reader, serialLimit)
	if err != nil {
		return fmt.Errorf("seriale certificato TLS: %w", err)
	}
	now := time.Now()
	tpl := &x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: "NOC Atlas Local HTTPS", Organization: []string{"NOC Atlas"}},
		NotBefore:    now.Add(-5 * time.Minute),
		NotAfter:     now.Add(autoTLSValidity),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     dnsNames,
		IPAddresses:  ips,
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		return fmt.Errorf("creazione certificato TLS: %w", err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return fmt.Errorf("serializzazione chiave TLS: %w", err)
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER})
	if len(certPEM) == 0 || len(keyPEM) == 0 {
		return fmt.Errorf("serializzazione PEM TLS fallita")
	}
	if err := os.WriteFile(certFile, certPEM, 0644); err != nil {
		return fmt.Errorf("scrittura certificato TLS: %w", err)
	}
	if err := os.WriteFile(keyFile, keyPEM, 0600); err != nil {
		return fmt.Errorf("scrittura chiave TLS: %w", err)
	}
	return nil
}

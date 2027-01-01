package main

import (
	"crypto/tls"
	"crypto/x509"
	"os"
	"path/filepath"
	"testing"
	"time"

	"nocmaterialpro.local/suite/internal/core"
)

func TestAutoTLSMaterialGenerationAndReuse(t *testing.T) {
	dir := t.TempDir()
	st := core.Settings{}
	certFile, keyFile, mode, regenerated, err := tlsMaterialForSettings(st, dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if mode != "automatic-local" || !regenerated {
		t.Fatalf("first auto TLS generation mode=%q regenerated=%v", mode, regenerated)
	}
	if filepath.Dir(certFile) != filepath.Join(dir, "tls") || filepath.Dir(keyFile) != filepath.Join(dir, "tls") {
		t.Fatalf("unexpected TLS paths cert=%q key=%q", certFile, keyFile)
	}
	pair, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	if err := cert.VerifyHostname("localhost"); err != nil {
		t.Fatalf("localhost SAN missing: %v", err)
	}
	if err := cert.VerifyHostname("127.0.0.1"); err != nil {
		t.Fatalf("loopback IP SAN missing: %v", err)
	}
	if time.Until(cert.NotAfter) < 300*24*time.Hour {
		t.Fatalf("auto TLS certificate validity unexpectedly short: %s", cert.NotAfter)
	}

	beforeCert, _ := os.ReadFile(certFile)
	beforeKey, _ := os.ReadFile(keyFile)
	certFile2, keyFile2, mode2, regenerated2, err := tlsMaterialForSettings(st, dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if certFile2 != certFile || keyFile2 != keyFile || mode2 != "automatic-local" || regenerated2 {
		t.Fatalf("valid TLS material was not reused: cert=%q key=%q mode=%q regenerated=%v", certFile2, keyFile2, mode2, regenerated2)
	}
	afterCert, _ := os.ReadFile(certFile)
	afterKey, _ := os.ReadFile(keyFile)
	if string(beforeCert) != string(afterCert) || string(beforeKey) != string(afterKey) {
		t.Fatal("valid TLS material changed unexpectedly between starts")
	}
}

func TestCustomTLSRequiresCertificateAndKey(t *testing.T) {
	st := core.Settings{DashboardTLSCertFile: filepath.Join(t.TempDir(), "cert.pem")}
	if _, _, _, _, err := tlsMaterialForSettings(st, t.TempDir(), ""); err == nil {
		t.Fatal("incomplete custom TLS material unexpectedly accepted")
	}
}

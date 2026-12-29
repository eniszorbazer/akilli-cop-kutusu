package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestKilidiAcEsiginAltindaOtoKilidiKaldirir(t *testing.T) {
	if otoKilitKalsin(true, 75, 80) {
		t.Error("%75 doluluk, %80 eşik: kilit açılmalıydı")
	}
}

func TestKilidiAcDoluKutudaOtoKilidiBirakir(t *testing.T) {
	if !otoKilitKalsin(true, 80, 80) {
		t.Error("%80 doluluk, %80 eşik: kilit kalmalıydı")
	}
}

func TestSertifikaDosyasiBozuksaHataVerir(t *testing.T) {
	yol := filepath.Join(t.TempDir(), "ca.crt")
	if err := os.WriteFile(yol, []byte("sertifika değil"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := tlsAyari(yol); err == nil {
		t.Error("bozuk sertifika kabul edildi")
	}
}

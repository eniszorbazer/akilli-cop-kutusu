package main

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
)

// "Kilidi aç" gelince otomatik kilit yalnızca kutu hâlâ doluysa kalır (firmware ile aynı).
func otoKilitKalsin(oto bool, doluluk, esik int) bool { return oto && doluluk >= esik }

// Sunucunun sertifikasını, kur.sh'in ürettiği ca.crt ile doğrular.
func tlsAyari(caDosyasi string) (*tls.Config, error) {
	pem, err := os.ReadFile(caDosyasi)
	if err != nil {
		return nil, err
	}
	havuz := x509.NewCertPool()
	if !havuz.AppendCertsFromPEM(pem) {
		return nil, fmt.Errorf("%s geçerli bir sertifika değil", caDosyasi)
	}
	return &tls.Config{RootCAs: havuz}, nil
}

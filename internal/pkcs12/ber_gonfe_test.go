package pkcs12

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"errors"
	"math/big"
	"testing"
	"time"
)

// toBER reescreve DER como o Windows exporta: todo construído com comprimento indefinido, e o OCTET STRING longo (o
// universal e o [0] IMPLICIT do conteúdo cifrado) em pedaços de 32 bytes.
func toBER(t *testing.T, der []byte) []byte {
	t.Helper()
	var out []byte
	for len(der) > 0 {
		var v asn1.RawValue
		rest, err := asn1.Unmarshal(der, &v)
		if err != nil {
			t.Fatal(err)
		}
		header := v.FullBytes[:len(v.FullBytes)-len(v.Bytes)]
		switch {
		case v.IsCompound:
			out = append(out, header[0], 0x80)
			out = append(out, toBER(t, v.Bytes)...)
			out = append(out, 0, 0)
		case v.Class == asn1.ClassUniversal && v.Tag == asn1.TagOctetString && len(v.Bytes) > 32:
			out = append(out, 0x24, 0x80)
			for chunk := v.Bytes; len(chunk) > 0; {
				n := min(32, len(chunk))
				out = append(out, 0x04, byte(n))
				out = append(out, chunk[:n]...)
				chunk = chunk[n:]
			}
			out = append(out, 0, 0)
		case v.Class == asn1.ClassContextSpecific && len(v.Bytes) > 32:
			// O [0] IMPLICIT OCTET STRING do conteúdo cifrado, também em pedaços.
			out = append(out, 0xa0|byte(v.Tag), 0x80)
			for chunk := v.Bytes; len(chunk) > 0; {
				n := min(32, len(chunk))
				out = append(out, 0x04, byte(n))
				out = append(out, chunk[:n]...)
				chunk = chunk[n:]
			}
			out = append(out, 0, 0)
		default:
			out = append(out, v.FullBytes...)
		}
		der = rest
	}
	return out
}

// O A1 exportado em BER (por fora, por dentro e no OCTET STRING em pedaços), com o MAC sobre o conteúdo em BER como o
// Windows grava: abre com a senha certa e é recusado com a errada.
func TestDecodeChainReadsBER(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "TRANSPORTES TESTE LTDA:11222333000181"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().AddDate(1, 0, 0)}
	certDER, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(certDER)
	if err != nil {
		t.Fatal(err)
	}
	pfxDER, err := LegacyRC2.Encode(key, cert, nil, "s3nha")
	if err != nil {
		t.Fatal(err)
	}
	var pfx pfxPdu
	if err := unmarshal(pfxDER, &pfx); err != nil {
		t.Fatal(err)
	}
	var octets asn1.RawValue
	if _, err := asn1.Unmarshal(pfx.AuthSafe.Content.Bytes, &octets); err != nil {
		t.Fatal(err)
	}
	inner := toBER(t, octets.Bytes)
	password, err := bmpStringZeroTerminated("s3nha")
	if err != nil {
		t.Fatal(err)
	}
	if err := computeMac(&pfx.MacData, inner, password); err != nil {
		t.Fatal(err)
	}
	mac, err := asn1.Marshal(pfx.MacData)
	if err != nil {
		t.Fatal(err)
	}
	oid, err := asn1.Marshal(oidDataContentType)
	if err != nil {
		t.Fatal(err)
	}
	octetString, err := asn1.Marshal(inner)
	if err != nil {
		t.Fatal(err)
	}
	// PFX { version 3, ContentInfo { data, [0] { OCTET STRING (o conteúdo em BER, em pedaços) } }, MacData }
	ber := []byte{0x30, 0x80, 0x02, 0x01, 0x03, 0x30, 0x80}
	ber = append(ber, oid...)
	ber = append(ber, 0xa0, 0x80)
	ber = append(ber, toBER(t, octetString)...)
	ber = append(ber, 0, 0, 0, 0)
	ber = append(ber, mac...)
	ber = append(ber, 0, 0)

	gotKey, gotCert, _, err := DecodeChain(ber, "s3nha")
	if err != nil {
		t.Fatalf("the BER PKCS#12 did not open: %v", err)
	}
	if !gotCert.Equal(cert) || !gotKey.(*rsa.PrivateKey).Equal(key) {
		t.Fatal("another key or certificate came out")
	}
	if _, _, _, err := DecodeChain(ber, "errada"); !errors.Is(err, ErrIncorrectPassword) {
		t.Fatalf("a wrong password opened the BER PKCS#12: %v", err)
	}
}

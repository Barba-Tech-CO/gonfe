package sefaz_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sisgt-sistemas/gonfe/internal/certtest"
	"github.com/sisgt-sistemas/gonfe/sefaz"
)

// O servidor pede o certificado do cliente listando autoridades que não são as da cadeia do emitente (o PFX sem as
// intermediárias, contra a SEFAZ que lista as raízes da ICP-Brasil): o certificado vai assim mesmo. Pelo Certificates,
// o Go não mandaria nada, e a SEFAZ responderia 403.
func TestConfigTLSMandaOCertificadoATodoPedido(t *testing.T) {
	outra, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	modelo := &x509.Certificate{SerialNumber: big.NewInt(7), Subject: pkix.Name{CommonName: "Outra Autoridade"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), IsCA: true, BasicConstraintsValid: true,
		KeyUsage: x509.KeyUsageCertSign}
	der, err := x509.CreateCertificate(rand.Reader, modelo, modelo, &outra.PublicKey, outra)
	if err != nil {
		t.Fatal(err)
	}
	autoridade, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	pedidas := x509.NewCertPool()
	pedidas.AddCert(autoridade)

	var recebido bool
	servidor := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		recebido = r.TLS != nil && len(r.TLS.PeerCertificates) > 0
	}))
	servidor.TLS = &tls.Config{ClientAuth: tls.RequestClientCert, ClientCAs: pedidas}
	servidor.StartTLS()
	defer servidor.Close()

	emitente := certtest.MustGerar(certtest.Opcoes{CNPJ: "12345678000195"})
	config, err := sefaz.ConfigTLS(emitente.TLS())
	if err != nil {
		t.Fatal(err)
	}
	if config.RootCAs == nil {
		t.Fatal("sem as raízes da ICP-Brasil")
	}
	// O servidor de teste não é da ICP-Brasil: as raízes dele entram só aqui.
	config.RootCAs = servidor.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs
	cliente := &http.Client{Transport: &http.Transport{TLSClientConfig: config}}
	resposta, err := cliente.Get(servidor.URL)
	if err != nil {
		t.Fatal(err)
	}
	_ = resposta.Body.Close()
	if !recebido {
		t.Fatal("o certificado do emitente não foi ao servidor")
	}
}

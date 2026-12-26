package icpbrasil_test

import (
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/sisgt-sistemas/gonfe/icpbrasil"
)

// As raízes embutidas são exatamente as conferidas no repositório do ITI (README.md): trocar um arquivo sem
// conferir não passa.
func TestRaizesConferidas(t *testing.T) {
	esperadas := map[string]string{
		"Autoridade Certificadora Raiz Brasileira v5":  "caa53fc6091c6951887c976e378f6ef89aa6377c55d97b6475422b71ed7e9b17",
		"Autoridade Certificadora Raiz Brasileira v10": "6e0bff069a26994c15de2c4888cc54af84882e5495b7fbf66be9ccffec7489f6",
		"Autoridade Certificadora Raiz Brasileira v12": "d8478e37ce19c690cf657381e68fe600e4e1a042536830f06847e03e554c4b01",
	}
	raizes, err := icpbrasil.Raizes()
	if err != nil {
		t.Fatal(err)
	}
	if len(raizes) != len(esperadas) {
		t.Fatalf("%d raízes embutidas, esperadas %d", len(raizes), len(esperadas))
	}
	for _, r := range raizes {
		soma := sha256.Sum256(r.Raw)
		if esperadas[r.Subject.CommonName] != hex.EncodeToString(soma[:]) {
			t.Errorf("%s: impressão %x não confere", r.Subject.CommonName, soma)
		}
		if !r.IsCA || r.Subject.String() != r.Issuer.String() {
			t.Errorf("%s não é uma raiz", r.Subject.CommonName)
		}
	}
}

// Uma AC de SSL da ICP-Brasil (AC SOLUTI SSL EV G3, do pacote do ITI) verifica pelo pool; só pelas raízes do
// sistema, não: é o erro que a conexão com a SEFAZ dava.
func TestPoolVerificaACDaICPBrasil(t *testing.T) {
	dados, err := os.ReadFile("testdata/AC-SOLUTI-SSL-EV-G3.crt")
	if err != nil {
		t.Fatal(err)
	}
	bloco, _ := pem.Decode(dados)
	intermediaria, err := x509.ParseCertificate(bloco.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	pool, err := icpbrasil.Pool()
	if err != nil {
		t.Fatal(err)
	}
	quando := time.Date(2026, 11, 14, 12, 0, 0, 0, time.UTC)
	if _, err := intermediaria.Verify(x509.VerifyOptions{Roots: pool, CurrentTime: quando, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageAny}}); err != nil {
		t.Fatalf("a AC da ICP-Brasil não verifica pelo pool: %v", err)
	}
	sistema, err := x509.SystemCertPool()
	if err != nil || sistema == nil {
		t.Skip("sem repositório do sistema para comparar")
	}
	_, err = intermediaria.Verify(x509.VerifyOptions{Roots: sistema, CurrentTime: quando, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageAny}})
	if err == nil || !strings.Contains(err.Error(), "unknown authority") {
		t.Fatalf("o sistema já confiava na ICP-Brasil (o teste perdeu o sentido): %v", err)
	}
}

// antecedencia é quanto antes do vencimento de uma raiz o gate passa a reprovar: um ano para baixar a nova do ITI,
// conferir pelos dois canais e lançar.
const antecedencia = 365 * 24 * time.Hour

// Nenhuma raiz embutida vence em menos de um ano: o gate avisa com folga, e não no dia em que a SEFAZ passar a
// recusar a conexão.
func TestRaizesNaoVencemTaoCedo(t *testing.T) {
	raizes, err := icpbrasil.Raizes()
	if err != nil {
		t.Fatal(err)
	}
	limite := time.Now().Add(antecedencia)
	for _, r := range raizes {
		if r.NotAfter.Before(limite) {
			t.Errorf("%s vence em %s: troque pela raiz nova do ITI (README.md) antes disso", r.Subject.CommonName, r.NotAfter.Format("02/01/2006"))
		}
	}
}

// O README lista exatamente as raízes embutidas, com a mesma impressão: o inventário não fica para trás.
func TestREADMEListaAsRaizes(t *testing.T) {
	leia, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	impressao := regexp.MustCompile("`([0-9A-F]{2}(?::[0-9A-F]{2}){31})`")
	listadas := map[string]bool{}
	for _, m := range impressao.FindAllStringSubmatch(string(leia), -1) {
		listadas[strings.ToLower(strings.ReplaceAll(m[1], ":", ""))] = true
	}
	raizes, err := icpbrasil.Raizes()
	if err != nil {
		t.Fatal(err)
	}
	if len(listadas) != len(raizes) {
		t.Errorf("o README lista %d impressões e há %d raízes embutidas", len(listadas), len(raizes))
	}
	for _, r := range raizes {
		soma := sha256.Sum256(r.Raw)
		if !listadas[hex.EncodeToString(soma[:])] {
			t.Errorf("%s não está no README", r.Subject.CommonName)
		}
	}
}

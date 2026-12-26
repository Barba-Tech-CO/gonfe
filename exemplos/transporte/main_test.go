package main

import (
	"errors"
	"testing"

	"github.com/sisgt-sistemas/gonfe/cte"
	"github.com/sisgt-sistemas/gonfe/internal/certtest"
	"github.com/sisgt-sistemas/gonfe/sefaz"
	"github.com/sisgt-sistemas/gonfe/xsd"
)

const (
	cnpjTransportadora = "12345678000195"
	chaveNFe           = "43260311222333000181550010000012341000012341"
)

// As receitas do llms.txt montam documentos que validam e passam nos esquemas oficiais: o que o guia ensina, a
// SEFAZ recebe.
func TestReceitasPassamNoEsquema(t *testing.T) {
	cert := certtest.MustGerar(certtest.Opcoes{CNPJ: cnpjTransportadora})

	c := montarCTe(cnpjTransportadora, chaveNFe)
	cte.AjustarParaHomologacao(c)
	if err := c.Preparar(); err != nil {
		t.Fatal(err)
	}
	if err := c.Validar(); err != nil {
		t.Fatalf("o CT-e da receita não valida: %v", err)
	}
	qr, err := sefaz.QRCodeCTe(sefaz.AutorizadorCTeSVRS, cte.Homologacao, c.Chave())
	if err != nil {
		t.Fatal(err)
	}
	c.InfCTeSupl = &cte.InfCTeSupl{QrCodCTe: qr}
	assinadoCTe, err := c.AssinarCom(cert)
	if err != nil {
		t.Fatal(err)
	}

	m := montarMDFe(cnpjTransportadora, c.Chave())
	if err := m.Preparar(); err != nil {
		t.Fatal(err)
	}
	if err := m.Validar(); err != nil {
		t.Fatalf("o MDF-e da receita não valida: %v", err)
	}
	assinadoMDFe, err := m.AssinarCom(cert)
	if err != nil {
		t.Fatal(err)
	}

	err = errors.Join(xsd.ValidarCTe(assinadoCTe), xsd.ValidarMDFe(assinadoMDFe))
	if errors.Is(err, xsd.ErrSemXmllint) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatalf("as receitas não passam no esquema: %v", err)
	}
}

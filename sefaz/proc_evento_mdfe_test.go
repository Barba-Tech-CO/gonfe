package sefaz_test

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha1" //nolint:gosec // G505: o leiaute do QR Code fixa o SHA-1.
	"encoding/base64"
	"errors"
	"strings"
	"testing"

	"github.com/sisgt-sistemas/gonfe/internal/certtest"
	"github.com/sisgt-sistemas/gonfe/mdfe"
	"github.com/sisgt-sistemas/gonfe/sefaz"
	"github.com/sisgt-sistemas/gonfe/tipos"
	"github.com/sisgt-sistemas/gonfe/uf"
	"github.com/sisgt-sistemas/gonfe/xmldsig"
	"github.com/sisgt-sistemas/gonfe/xsd"
)

const chaveMDFeDoProc = "43260312345678000195580010000000551445566773"

// retornoEncerramento é o retEventoMDFe de um encerramento registrado (cStat 132), com o xEvento.
const retornoEncerramento = `<retEventoMDFe versao="3.00" xmlns="http://www.portalfiscal.inf.br/mdfe"><infEvento>` +
	`<tpAmb>2</tpAmb><verAplic>RS20260304</verAplic><cOrgao>43</cOrgao><cStat>132</cStat>` +
	`<xMotivo>Encerramento de MDF-e homologado</xMotivo><chMDFe>` + chaveMDFeDoProc + `</chMDFe><tpEvento>110112</tpEvento>` +
	`<xEvento>Encerramento</xEvento><nSeqEvento>1</nSeqEvento><dhRegEvento>2026-03-05T18:00:30-03:00</dhRegEvento>` +
	`<nProt>943260000012345</nProt></infEvento></retEventoMDFe>`

// O procEventoMDFe junta o encerramento assinado, byte a byte, com o retorno da SEFAZ como veio: passa no esquema e a
// assinatura do evento continua conferindo dentro dele.
func TestProcEventoMDFePassaNoEsquema(t *testing.T) {
	cert := certtest.MustGerar(certtest.Opcoes{CNPJ: "12345678000195"})
	e, err := mdfe.NovoEncerramento(mdfe.DadosEncerramento{
		Chave: chaveMDFeDoProc, CNPJ: "12345678000195", Ambiente: mdfe.Homologacao, Protocolo: "943260000054321",
		UF: uf.RS, CodigoMunicipio: 4305108, DataEncerramento: tipos.Data{Time: tipos.DH("2026-03-05T18:00:00-03:00").Time},
		DataHora: tipos.DH("2026-03-05T18:00:00-03:00"),
	})
	if err != nil {
		t.Fatal(err)
	}
	assinado, err := e.AssinarCom(cert)
	if err != nil {
		t.Fatal(err)
	}
	s := novoServidor(t, func(int32, string) (int, string) { return 200, enveloparMDFe(retornoEncerramento) })
	ret, err := clienteMDFeApontando(t, s.URL).EnviarEvento(context.Background(), assinado)
	if err != nil {
		t.Fatal(err)
	}
	if ret.InfEvento.XEvento != "Encerramento" {
		t.Errorf("xEvento = %q", ret.InfEvento.XEvento)
	}
	proc, err := sefaz.MontarProcEventoMDFe(assinado, ret)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(proc, []byte(retornoEncerramento)) {
		t.Fatalf("o retorno não foi ao proc como a SEFAZ o mandou: %s", proc)
	}
	if err := xmldsig.Verificar(proc); err != nil {
		t.Fatalf("a assinatura do evento não confere no proc: %v", err)
	}
	if _, err := sefaz.MontarProcEventoMDFe(assinado, nil); err == nil {
		t.Fatal("montou o proc sem o retorno")
	}
	if _, err := sefaz.MontarProcEventoMDFe([]byte(`<outro/>`), ret); err == nil {
		t.Fatal("montou o proc sem o evento")
	}

	// Um retorno sem os bytes (lido de outro lugar) é remontado e também passa no esquema.
	remontado, err := sefaz.MontarProcEventoMDFe(assinado, &sefaz.RetEventoMDFe{InfEvento: ret.InfEvento})
	if err != nil {
		t.Fatal(err)
	}
	err = errors.Join(xsd.Validar(proc, xsd.ProcEventoMDFe), xsd.Validar(remontado, xsd.ProcEventoMDFe))
	if errors.Is(err, xsd.ErrSemXmllint) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatalf("o procEventoMDFe não passa no esquema: %v\n%s\n%s", err, proc, remontado)
	}
}

// A consulta devolve os eventos registrados com os bytes da SEFAZ, prontos para guardar, e continua dizendo se o
// manifesto foi encerrado.
func TestEventosDaConsultaDoMDFeComOsBytes(t *testing.T) {
	evento := `<eventoMDFe versao="3.00"><infEvento Id="ID110112` + chaveMDFeDoProc + `01"/></eventoMDFe>`
	consulta := `<retConsSitMDFe versao="3.00" xmlns="http://www.portalfiscal.inf.br/mdfe"><tpAmb>2</tpAmb>` +
		`<verAplic>RS</verAplic><cStat>132</cStat><xMotivo>Encerrado</xMotivo><cUF>43</cUF><chMDFe>` + chaveMDFeDoProc + `</chMDFe>` +
		`<procEventoMDFe versao="3.00">` + evento + retornoEncerramento + `</procEventoMDFe></retConsSitMDFe>`
	s := novoServidor(t, func(int32, string) (int, string) { return 200, enveloparMDFe(consulta) })
	sit, err := clienteMDFeApontando(t, s.URL).ConsultarMDFe(context.Background(), chaveMDFeDoProc)
	if err != nil {
		t.Fatal(err)
	}
	if !sit.Encerrado() {
		t.Error("a consulta não reconheceu o encerramento")
	}
	if len(sit.ProcEventoMDFe) != 1 {
		t.Fatalf("eventos da consulta: %+v", sit.ProcEventoMDFe)
	}
	xml := sit.ProcEventoMDFe[0].XML()
	if !bytes.HasPrefix(xml, []byte(`<procEventoMDFe xmlns="http://www.portalfiscal.inf.br/mdfe" versao="3.00">`+evento)) ||
		!bytes.Contains(xml, []byte(retornoEncerramento)) {
		t.Fatalf("o proc da consulta perdeu bytes: %s", xml)
	}
}

// O QR Code da contingência offline leva o sign: a assinatura RSA-SHA1 da chave, que confere com a chave pública do
// certificado do emitente; e o MDF-e em contingência com ele valida e passa no esquema.
func TestQRCodeMDFeAssinado(t *testing.T) {
	cert := certtest.MustGerar(certtest.Opcoes{CNPJ: "12345678000195"})
	qr, err := sefaz.QRCodeMDFeAssinado(mdfe.Homologacao, chaveMDFeDoProc, cert)
	if err != nil {
		t.Fatal(err)
	}
	base, sign, ok := strings.Cut(qr, "&sign=")
	if !ok || base != mdfe.URLQRCode+"?chMDFe="+chaveMDFeDoProc+"&tpAmb=2" {
		t.Fatalf("QR Code = %s", qr)
	}
	assinatura, err := base64.StdEncoding.DecodeString(sign)
	if err != nil {
		t.Fatal(err)
	}
	resumo := sha1.Sum([]byte(chaveMDFeDoProc))
	if err := rsa.VerifyPKCS1v15(cert.Folha.PublicKey.(*rsa.PublicKey), crypto.SHA1, resumo[:], assinatura); err != nil {
		t.Fatalf("o sign não confere: %v", err)
	}
	if _, err := sefaz.QRCodeMDFeAssinado(mdfe.Homologacao, chaveMDFeDoProc, nil); err == nil {
		t.Error("assinou sem certificado")
	}
	normal, err := clienteMDFeApontando(t, "https://exemplo").QRCode(chaveMDFeDoProc)
	if err != nil || normal != base {
		t.Errorf("ClienteMDFe.QRCode = %q, %v", normal, err)
	}
}

package sefaz_test

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/sisgt-sistemas/gonfe/cte"
	"github.com/sisgt-sistemas/gonfe/internal/certtest"
	"github.com/sisgt-sistemas/gonfe/sefaz"
	"github.com/sisgt-sistemas/gonfe/tipos"
	"github.com/sisgt-sistemas/gonfe/uf"
	"github.com/sisgt-sistemas/gonfe/xmldsig"
	"github.com/sisgt-sistemas/gonfe/xsd"
)

// O procEventoCTe junta o evento assinado, byte a byte, com o retorno da SEFAZ: passa no esquema e a assinatura do
// evento continua conferindo dentro dele.
func TestProcEventoCTePassaNoEsquema(t *testing.T) {
	const chave = "43260312345678000195570010000009871122334411"
	cert := certtest.MustGerar(certtest.Opcoes{CNPJ: "12345678000195"})
	e, err := cte.NovoCancelamento(cte.DadosCancelamento{
		Chave: chave, CNPJ: "12345678000195", Ambiente: cte.Homologacao, Protocolo: "143260000054321",
		Justificativa: "Conhecimento emitido com o tomador errado", UF: uf.RS, DataHora: tipos.DH("2026-03-04T10:00:00-03:00"),
	})
	if err != nil {
		t.Fatal(err)
	}
	assinado, err := e.AssinarCom(cert)
	if err != nil {
		t.Fatal(err)
	}
	s := novoServidor(t, func(int32, string) (int, string) {
		return 200, enveloparCTe(`<retEventoCTe versao="4.00" xmlns="http://www.portalfiscal.inf.br/cte"><infEvento>` +
			`<tpAmb>2</tpAmb><verAplic>RS20260304</verAplic><cOrgao>43</cOrgao><cStat>135</cStat>` +
			`<xMotivo>Evento registrado e vinculado ao CT-e</xMotivo><chCTe>` + chave + `</chCTe><tpEvento>110111</tpEvento>` +
			`<xEvento>Cancelamento</xEvento><nSeqEvento>1</nSeqEvento><dhRegEvento>2026-03-04T10:00:30-03:00</dhRegEvento>` +
			`<nProt>143260000077777</nProt></infEvento></retEventoCTe>`)
	})
	ret, err := clienteCTeApontando(t, s.URL).EnviarEvento(context.Background(), assinado)
	if err != nil {
		t.Fatal(err)
	}
	proc, err := sefaz.MontarProcEventoCTe(assinado, ret)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(proc, []byte("<xEvento>Cancelamento</xEvento>")) {
		t.Fatalf("o retorno perdeu o xEvento: %s", proc)
	}
	if err := xmldsig.Verificar(proc); err != nil {
		t.Fatalf("a assinatura do evento não confere no proc: %v", err)
	}
	err = xsd.Validar(proc, xsd.ProcEventoCTe)
	if errors.Is(err, xsd.ErrSemXmllint) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatalf("o procEventoCTe não passa no esquema: %v\n%s", err, proc)
	}
	if _, err := sefaz.MontarProcEventoCTe(assinado, nil); err == nil {
		t.Fatal("montou o proc sem o retorno")
	}
}

// O retorno vai ao proc como a SEFAZ o mandou, com a assinatura dela; e a consulta traz os eventos registrados, com
// os bytes, para o emissor conferir o que a SEFAZ tem.
func TestRetornoBrutoEEventosDaConsulta(t *testing.T) {
	const chave = "43260312345678000195570010000009871122334411"
	retorno := `<retEventoCTe versao="4.00" xmlns="http://www.portalfiscal.inf.br/cte"><infEvento Id="ID143260000077777">` +
		`<tpAmb>2</tpAmb><verAplic>RS</verAplic><cOrgao>43</cOrgao><cStat>135</cStat><xMotivo>Evento registrado</xMotivo>` +
		`<nProt>143260000077777</nProt></infEvento><Signature xmlns="http://www.w3.org/2000/09/xmldsig#">ASSINATURA-DA-SEFAZ</Signature></retEventoCTe>`
	s := novoServidor(t, func(int32, string) (int, string) { return 200, enveloparCTe(retorno) })
	ret, err := clienteCTeApontando(t, s.URL).EnviarEvento(context.Background(),
		[]byte(`<eventoCTe versao="4.00" xmlns="http://www.portalfiscal.inf.br/cte"><infEvento/></eventoCTe>`))
	if err != nil {
		t.Fatal(err)
	}
	proc, err := sefaz.MontarProcEventoCTe([]byte(`<eventoCTe versao="4.00"><infEvento/></eventoCTe>`), ret)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(proc, []byte("ASSINATURA-DA-SEFAZ")) {
		t.Fatalf("o proc perdeu a assinatura do retorno: %s", proc)
	}

	consulta := `<retConsSitCTe versao="4.00" xmlns="http://www.portalfiscal.inf.br/cte"><tpAmb>2</tpAmb><verAplic>RS</verAplic>` +
		`<cStat>101</cStat><xMotivo>Cancelamento homologado</xMotivo><cUF>43</cUF>` +
		`<procEventoCTe versao="4.00"><eventoCTe versao="4.00"><infEvento Id="ID110111` + chave + `001"/></eventoCTe>` + retorno + `</procEventoCTe>` +
		`</retConsSitCTe>`
	s2 := novoServidor(t, func(int32, string) (int, string) { return 200, enveloparCTe(consulta) })
	sit, err := clienteCTeApontando(t, s2.URL).ConsultarCTe(context.Background(), chave)
	if err != nil {
		t.Fatal(err)
	}
	if len(sit.ProcEventoCTe) != 1 || !bytes.Contains(sit.ProcEventoCTe[0].XML(), []byte(`<procEventoCTe xmlns="http://www.portalfiscal.inf.br/cte" versao="4.00"><eventoCTe`)) ||
		!bytes.Contains(sit.ProcEventoCTe[0].XML(), []byte("ASSINATURA-DA-SEFAZ")) {
		t.Fatalf("eventos da consulta: %+v", sit.ProcEventoCTe)
	}
}

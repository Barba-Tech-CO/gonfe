package sefaz_test

import (
	"context"
	"errors"
	"regexp"
	"testing"

	"github.com/sisgt-sistemas/gonfe/sefaz"
	"github.com/sisgt-sistemas/gonfe/xsd"
)

var consultaDeStatus = regexp.MustCompile(`<consStatServCTe .*</consStatServCTe>`)

// A consulta de status vai como o esquema pede, com o cUF (MOC 4.00, HP04): é por ele que a Sefaz Virtual de
// Contingência responde se está ativa para a UF (113, com a desativação prevista) ou não (114).
func TestStatusServicoCTeComOCUF(t *testing.T) {
	var enviado string
	s := novoServidor(t, func(_ int32, corpo string) (int, string) {
		enviado = consultaDeStatus.FindString(corpo)
		return 200, enveloparStatusCTe(`<retConsStatServCTe versao="4.00" xmlns="http://www.portalfiscal.inf.br/cte"><tpAmb>2</tpAmb>` +
			`<verAplic>SVC-SP</verAplic><cStat>113</cStat><xMotivo>Servico SVC em operacao. Desativacao prevista para a UF em 15/11/26, as 18:00 horas</xMotivo>` +
			`<cUF>43</cUF><dhRecbto>2026-11-14T16:00:00-03:00</dhRecbto><xObs>Contingencia ativada pela SEFAZ-RS</xObs></retConsStatServCTe>`)
	})
	ret, err := clienteCTeApontando(t, s.URL).StatusServico(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if ret.CStat != sefaz.StatusSVCAtiva || ret.XObs != "Contingencia ativada pela SEFAZ-RS" || ret.CUF != 43 {
		t.Fatalf("status %+v", ret)
	}
	if err := xsd.Validar([]byte(enviado), xsd.ConsStatServCTe); err != nil && !errors.Is(err, xsd.ErrSemXmllint) {
		t.Fatalf("a consulta de status não passa no esquema: %v\n%s", err, enviado)
	}
	if enviado == "" || !regexp.MustCompile(`<cUF>43</cUF>`).MatchString(enviado) {
		t.Fatalf("consulta sem o cUF: %q", enviado)
	}
}

func enveloparStatusCTe(conteudo string) string {
	return `<?xml version="1.0" encoding="utf-8"?><soap:Envelope xmlns:soap="http://www.w3.org/2003/05/soap-envelope"><soap:Body>` +
		`<cteResultMsg xmlns="http://www.portalfiscal.inf.br/cte/wsdl/CTeStatusServicoV4">` + conteudo + `</cteResultMsg></soap:Body></soap:Envelope>`
}

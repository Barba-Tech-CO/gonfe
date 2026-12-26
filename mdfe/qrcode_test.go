package mdfe_test

import (
	"strings"
	"testing"

	"github.com/sisgt-sistemas/gonfe/mdfe"
)

// O Preparar põe o QR Code da emissão normal com a chave atual: refeito quando o número muda, e válido para o Validar.
func TestPrepararPreencheOQRCode(t *testing.T) {
	m := manifestoExemplo()
	if err := m.Preparar(); err != nil {
		t.Fatal(err)
	}
	esperado := mdfe.URLQRCode + "?chMDFe=" + m.Chave() + "&tpAmb=2"
	if m.InfMDFeSupl == nil || m.InfMDFeSupl.QrCodMDFe != esperado {
		t.Fatalf("QR Code = %+v; esperado %s", m.InfMDFeSupl, esperado)
	}
	if err := m.Validar(); err != nil {
		t.Fatalf("o manifesto com o QR Code do Preparar não valida: %v", err)
	}

	m.InfMDFe.Ide.NMDF = 56
	m.InfMDFe.Ide.CMDF = ""
	if err := m.Preparar(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(m.InfMDFeSupl.QrCodMDFe, "chMDFe="+m.Chave()+"&") {
		t.Errorf("o QR Code ficou com a chave antiga: %s (chave %s)", m.InfMDFeSupl.QrCodMDFe, m.Chave())
	}
}

// O Validar aplica as regras F114 a F118 do Anexo I: o QR Code existe, aponta o Portal, traz a chave do manifesto e
// leva o sign só na contingência offline.
func TestValidarConfereOQRCode(t *testing.T) {
	casos := []struct {
		nome   string
		mexer  func(m *mdfe.MDFe)
		trecho string
	}{
		{"contingência sem QR Code (480)", func(m *mdfe.MDFe) {
			m.InfMDFe.Ide.TpEmis = mdfe.EmissaoContingencia
			m.InfMDFeSupl = nil
		}, "480"},
		{"contingência sem o sign (482)", func(m *mdfe.MDFe) {
			m.InfMDFe.Ide.TpEmis = mdfe.EmissaoContingencia
			qr, _ := mdfe.QRCode(mdfe.Homologacao, m.Chave())
			m.InfMDFeSupl = &mdfe.InfMDFeSupl{QrCodMDFe: qr}
		}, "482"},
		{"endereço de outro portal (479)", func(m *mdfe.MDFe) {
			m.InfMDFeSupl.QrCodMDFe = strings.Replace(m.InfMDFeSupl.QrCodMDFe, "dfe-portal.svrs", "outro", 1)
		}, "479"},
		{"chave de outro manifesto (481)", func(m *mdfe.MDFe) {
			m.InfMDFeSupl.QrCodMDFe = strings.Replace(m.InfMDFeSupl.QrCodMDFe, m.Chave(), "43260312345678000195580010000000991445566770", 1)
		}, "481"},
		{"emissão normal com o sign (488)", func(m *mdfe.MDFe) { m.InfMDFeSupl.QrCodMDFe += "&sign=QUJD+/0=" }, "488"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			m := manifestoExemplo()
			if err := m.Preparar(); err != nil {
				t.Fatal(err)
			}
			c.mexer(m)
			campos := camposComErro(t, m.Validar())
			msg, ok := campos["infMDFeSupl.qrCodMDFe"]
			if !ok || !strings.Contains(msg, c.trecho) {
				t.Errorf("esperado erro em infMDFeSupl.qrCodMDFe com %s; apontados: %v", c.trecho, campos)
			}
		})
	}
}

// Maiúsculas e minúsculas no endereço não contam (F115), e o QR Code recusa chave e ambiente inválidos.
func TestQRCodeDoMDFe(t *testing.T) {
	m := manifestoExemplo()
	if err := m.Preparar(); err != nil {
		t.Fatal(err)
	}
	m.InfMDFeSupl.QrCodMDFe = strings.Replace(m.InfMDFeSupl.QrCodMDFe, "qrCode", "QRCode", 1)
	if err := m.Validar(); err != nil {
		t.Errorf("o endereço com outra caixa foi recusado: %v", err)
	}
	if _, err := mdfe.QRCode(mdfe.Homologacao, "123"); err == nil {
		t.Error("aceitou chave inválida")
	}
	if _, err := mdfe.QRCode("3", m.Chave()); err == nil {
		t.Error("aceitou ambiente inválido")
	}
}

// O endereço é o que o Portal do MDF-e publica em Serviços (https://dfe-portal.svrs.rs.gov.br/MDFe/Servicos,
// conferido em 2026-11-14), igual em produção e em homologação; a SEFAZ recusa outro com 479. Mudou no Portal, muda
// aqui e na constante.
func TestEnderecoDoQRCodeEhODoPortal(t *testing.T) {
	if mdfe.URLQRCode != "https://dfe-portal.svrs.rs.gov.br/mdfe/qrCode" {
		t.Errorf("URLQRCode = %q, diferente do publicado pelo Portal do MDF-e", mdfe.URLQRCode)
	}
}

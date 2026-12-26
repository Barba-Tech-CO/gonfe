package mdfe

import (
	"fmt"
	"strings"

	"github.com/sisgt-sistemas/gonfe/chave"
)

// URLQRCode é o endereço da consulta pelo QR Code do DAMDFE. É o mesmo em produção e em homologação, e a consulta
// distingue o ambiente pelo tpAmb (MOC 3.00b §9.2.1). O valor é o que o Portal do MDF-e publica em Serviços
// (https://dfe-portal.svrs.rs.gov.br/MDFe/Servicos), contra o qual a SEFAZ confere o QR Code (regra F115, rejeição
// 479); maiúsculas e minúsculas não contam.
const URLQRCode = "https://dfe-portal.svrs.rs.gov.br/mdfe/qrCode"

// QRCode devolve o texto do QR Code do DAMDFE (infMDFeSupl/qrCodMDFe) da emissão normal: URLQRCode seguido da chave
// de acesso e do tpAmb. O [MDFe.Preparar] já o preenche; a contingência offline leva também o sign, e o monta
// sefaz.QRCodeMDFeAssinado.
func QRCode(ambiente Ambiente, chaveAcesso string) (string, error) {
	if err := chave.Validar(chaveAcesso); err != nil {
		return "", fmt.Errorf("mdfe: QR Code: %w", err)
	}
	if ambiente != Producao && ambiente != Homologacao {
		return "", fmt.Errorf("mdfe: QR Code: ambiente %q inválido; use 1 ou 2", ambiente)
	}
	return URLQRCode + "?chMDFe=" + chaveAcesso + "&tpAmb=" + string(ambiente), nil
}

// preencherQRCode põe no manifesto o QR Code da emissão normal, sempre com a chave atual: um QR Code de uma chave
// anterior (o número mudou depois de um Preparar) seria recusado com 481. Na contingência offline o QR Code leva a
// assinatura do emitente, que o pacote não tem: fica o que o chamador pôs.
func (m *MDFe) preencherQRCode() error {
	if m.InfMDFe.Ide.TpEmis == EmissaoContingencia {
		return nil
	}
	qr, err := QRCode(m.InfMDFe.Ide.TpAmb, m.Chave())
	if err != nil {
		return err
	}
	m.InfMDFeSupl = &InfMDFeSupl{QrCodMDFe: qr}
	return nil
}

// validarQRCode confere o QR Code pelas regras F114 a F118 do MOC 3.00b (Anexo I): presente, no endereço do Portal,
// com a chave do manifesto, e com o sign só na contingência offline.
func (m *MDFe) validarQRCode() Erros {
	const campo = "infMDFeSupl.qrCodMDFe"
	if m.InfMDFeSupl == nil || m.InfMDFeSupl.QrCodMDFe == "" {
		return Erros{erro(campo, "o QR Code é obrigatório (rejeição 480): o Preparar o preenche na emissão normal; "+
			"na contingência, use sefaz.QRCodeMDFeAssinado")}
	}
	qr := m.InfMDFeSupl.QrCodMDFe
	var e Erros
	if !strings.HasPrefix(strings.ToLower(qr), strings.ToLower(URLQRCode)+"?") {
		e = append(e, erro(campo, "o endereço precisa ser %s (rejeição 479)", URLQRCode))
	}
	if ch := parametroQRCode(qr, "chMDFe"); m.Chave() != "" && ch != m.Chave() {
		e = append(e, erro(campo, "a chave do QR Code (%s) não é a do manifesto (rejeição 481)", ch))
	}
	assinado := parametroQRCode(qr, "sign") != ""
	switch {
	case m.InfMDFe.Ide.TpEmis == EmissaoContingencia && !assinado:
		e = append(e, erro(campo, "a contingência offline exige o sign (rejeição 482): use sefaz.QRCodeMDFeAssinado"))
	case m.InfMDFe.Ide.TpEmis != EmissaoContingencia && assinado:
		e = append(e, erro(campo, "a emissão normal não leva o sign (rejeição 488)"))
	}
	return e
}

// parametroQRCode lê um parâmetro do QR Code sem decodificar: o sign é Base64, e o "+" dele não é espaço.
func parametroQRCode(qr, nome string) string {
	_, consulta, _ := strings.Cut(qr, "?")
	for _, par := range strings.Split(consulta, "&") {
		if valor, ok := strings.CutPrefix(par, nome+"="); ok {
			return valor
		}
	}
	return ""
}

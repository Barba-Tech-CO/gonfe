package sefaz

import (
	"crypto"
	"crypto/sha1" //nolint:gosec // G505: o leiaute do QR Code fixa o SHA-1.
	"encoding/base64"
	"fmt"

	"github.com/sisgt-sistemas/gonfe/certificado"
	"github.com/sisgt-sistemas/gonfe/chave"
	"github.com/sisgt-sistemas/gonfe/cte"
)

// qrCodeCTe são os endereços da consulta pelo QR Code do DACTE, por autorizador, como o Portal do CT-e os publica nas
// páginas de web services de produção e de homologação. MG, MS e PR usam o mesmo endereço nos dois ambientes; a
// contingência usa o endereço do autorizador de origem dela (SVC-RS o da SVRS, SVC-SP o de SP). Como os endpoints,
// confira-os antes de entrar em produção.
var qrCodeCTe = map[AutorizadorCTe]enderecosCTe{
	AutorizadorCTeMG: {
		producao:    "https://portalcte.fazenda.mg.gov.br/portalcte/sistema/qrcode.xhtml",
		homologacao: "https://portalcte.fazenda.mg.gov.br/portalcte/sistema/qrcode.xhtml",
	},
	AutorizadorCTeMS: {
		producao:    "http://www.dfe.ms.gov.br/cte/qrcode",
		homologacao: "http://www.dfe.ms.gov.br/cte/qrcode",
	},
	AutorizadorCTeMT: {
		producao:    "https://www.sefaz.mt.gov.br/cte/qrcode",
		homologacao: "https://homologacao.sefaz.mt.gov.br/cte/qrcode",
	},
	AutorizadorCTePR: {
		producao:    "http://www.fazenda.pr.gov.br/cte/qrcode",
		homologacao: "http://www.fazenda.pr.gov.br/cte/qrcode",
	},
	AutorizadorCTeSP: {
		producao:    "https://nfe.fazenda.sp.gov.br/CTeConsulta/qrCode",
		homologacao: "https://homologacao.nfe.fazenda.sp.gov.br/CTeConsulta/qrCode",
	},
	AutorizadorCTeSVCSP: {
		producao:    "https://nfe.fazenda.sp.gov.br/CTeConsulta/qrCode",
		homologacao: "https://homologacao.nfe.fazenda.sp.gov.br/CTeConsulta/qrCode",
	},
	AutorizadorCTeSVRS: {
		producao:    "https://dfe-portal.svrs.rs.gov.br/cte/qrCode",
		homologacao: "https://dfe-portal.svrs.rs.gov.br/cte/qrCode",
	},
	AutorizadorCTeSVCRS: {
		producao:    "https://dfe-portal.svrs.rs.gov.br/cte/qrCode",
		homologacao: "https://dfe-portal.svrs.rs.gov.br/cte/qrCode",
	},
}

// QRCodeCTe devolve o texto do QR Code do DACTE (infCTeSupl/qrCodCTe): o endereço da consulta com a chave de acesso e
// o tpAmb. O autorizador é o da UF de origem do emitente, também na contingência SVC: a SVC recusa com 851 o
// endereço dela própria (o ACBr chegou ao mesmo pelo fórum). Na normal e na SVC o QR Code vai sem o sign (854); a
// contingência offline (tpEmis 2) o exige: use QRCodeCTeAssinado.
func QRCodeCTe(autorizador AutorizadorCTe, ambiente cte.Ambiente, chaveAcesso string) (string, error) {
	enderecos, ok := qrCodeCTe[autorizador]
	if !ok {
		return "", fmt.Errorf("sefaz: autorizador de CT-e %q sem endereço de QR Code", autorizador)
	}
	if err := chave.Validar(chaveAcesso); err != nil {
		return "", fmt.Errorf("sefaz: QR Code do CT-e: %w", err)
	}
	endereco := enderecos.producao
	switch ambiente {
	case cte.Producao:
	case cte.Homologacao:
		endereco = enderecos.homologacao
	default:
		return "", fmt.Errorf("sefaz: ambiente %q inválido; use 1 ou 2", ambiente)
	}
	return endereco + "?chCTe=" + chaveAcesso + "&tpAmb=" + string(ambiente), nil
}

// QRCodeCTeAssinado devolve o QR Code da contingência offline (tpEmis 2) e do EPEC: o mesmo endereço, com o sign, a
// assinatura RSA-SHA1 em Base64 da chave de acesso feita com o certificado que assina o CT-e (MOC 4.00 §9.2.2;
// NT 2026.004). Sem ele, a rejeição é a 853.
func QRCodeCTeAssinado(autorizador AutorizadorCTe, ambiente cte.Ambiente, chaveAcesso string, cert *certificado.Certificado) (string, error) {
	base, err := QRCodeCTe(autorizador, ambiente, chaveAcesso)
	if err != nil {
		return "", err
	}
	if cert == nil {
		return "", fmt.Errorf("sefaz: o QR Code da contingência offline exige o certificado do emitente")
	}
	resumo := sha1.Sum([]byte(chaveAcesso)) //nolint:gosec // G401: SHA-1 fixado pelo leiaute do QR Code.
	assinatura, err := cert.Assinar(resumo[:], crypto.SHA1)
	if err != nil {
		return "", fmt.Errorf("sefaz: assinar o QR Code: %w", err)
	}
	return base + "&sign=" + base64.StdEncoding.EncodeToString(assinatura), nil
}

// QRCode devolve o texto do QR Code do DACTE para a chave, no autorizador e no ambiente do cliente.
func (c *ClienteCTe) QRCode(chaveAcesso string) (string, error) {
	return QRCodeCTe(c.autorizador, c.cfg.Ambiente, chaveAcesso)
}

package sefaz

import (
	"crypto"
	"crypto/sha1" //nolint:gosec // G505: o leiaute do QR Code fixa o SHA-1.
	"encoding/base64"
	"errors"
	"fmt"

	"github.com/sisgt-sistemas/gonfe/certificado"
	"github.com/sisgt-sistemas/gonfe/mdfe"
)

// QRCodeMDFe devolve o texto do QR Code do DAMDFE (infMDFeSupl/qrCodMDFe) da emissão normal. O MDF-e tem um endereço
// só, o do Portal na SVRS, nos dois ambientes ([mdfe.URLQRCode]), e o [mdfe.MDFe.Preparar] já preenche o grupo: esta
// função serve a quem monta o QR Code à parte.
func QRCodeMDFe(ambiente mdfe.Ambiente, chaveAcesso string) (string, error) {
	qr, err := mdfe.QRCode(ambiente, chaveAcesso)
	if err != nil {
		return "", fmt.Errorf("sefaz: %w", err)
	}
	return qr, nil
}

// QRCodeMDFeAssinado devolve o QR Code da contingência offline (tpEmis 2): o da emissão normal com o sign, a
// assinatura RSA-SHA1 em Base64 da chave de acesso, feita com o certificado que assina o MDF-e (MOC 3.00b §9.2.2).
// Sem ele, a rejeição é a 482; com um valor que não confere, a 496. Preencha o grupo depois do Preparar, que gera a
// chave e, nessa forma de emissão, não mexe no QR Code:
//
//	m.InfMDFeSupl = &mdfe.InfMDFeSupl{QrCodMDFe: qr}
func QRCodeMDFeAssinado(ambiente mdfe.Ambiente, chaveAcesso string, cert *certificado.Certificado) (string, error) {
	base, err := QRCodeMDFe(ambiente, chaveAcesso)
	if err != nil {
		return "", err
	}
	if cert == nil {
		return "", errors.New("sefaz: o QR Code da contingência offline exige o certificado do emitente")
	}
	resumo := sha1.Sum([]byte(chaveAcesso)) //nolint:gosec // G401: SHA-1 fixado pelo leiaute do QR Code.
	assinatura, err := cert.Assinar(resumo[:], crypto.SHA1)
	if err != nil {
		return "", fmt.Errorf("sefaz: assinar o QR Code: %w", err)
	}
	return base + "&sign=" + base64.StdEncoding.EncodeToString(assinatura), nil
}

// QRCode devolve o texto do QR Code do DAMDFE da emissão normal para a chave, no ambiente do cliente.
func (c *ClienteMDFe) QRCode(chaveAcesso string) (string, error) {
	return QRCodeMDFe(c.cfg.Ambiente, chaveAcesso)
}

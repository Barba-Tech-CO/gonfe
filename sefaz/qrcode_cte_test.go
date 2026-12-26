package sefaz_test

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha1" //nolint:gosec // o leiaute do QR Code fixa o SHA-1.
	"encoding/base64"
	"regexp"
	"strings"
	"testing"

	"github.com/sisgt-sistemas/gonfe/chave"
	"github.com/sisgt-sistemas/gonfe/cte"
	"github.com/sisgt-sistemas/gonfe/internal/certtest"
	"github.com/sisgt-sistemas/gonfe/sefaz"
	"github.com/sisgt-sistemas/gonfe/uf"
)

// qrCodCTe é o padrão do infCTeSupl/qrCodCTe do esquema 4.00, sem o sign da contingência fora do ar.
var qrCodCTe = regexp.MustCompile(`^(HTTPS?|https?)://.*\?chCTe=[0-9]{6}[A-Z0-9]{12}[0-9]{26}&tpAmb=[1-2]$`)

// qrCodCTeAssinado é o mesmo padrão com o sign, como o esquema 4.00 o aceita na contingência offline.
var qrCodCTeAssinado = regexp.MustCompile(`^(HTTPS?|https?)://.*\?chCTe=[0-9]{6}[A-Z0-9]{12}[0-9]{26}&tpAmb=[1-2](&sign=[!-\x{ff}][ -\x{ff}]*[!-\x{ff}]|[!-\x{ff}])$`)

func chaveCTe(t *testing.T) string {
	t.Helper()
	c, err := chave.Nova(chave.Chave{CUF: 43, Ano: 26, Mes: 11, CNPJ: "11222333000181", Modelo: 57, Serie: 1, Numero: 1, TpEmis: 1, CNF: "12345678"})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// Todo autorizador de CT-e tem o endereço do QR Code nos dois ambientes, e o texto segue o padrão do esquema.
func TestQRCodeCTeDeTodoAutorizador(t *testing.T) {
	ch := chaveCTe(t)
	autorizadores := []sefaz.AutorizadorCTe{
		sefaz.AutorizadorCTeMG, sefaz.AutorizadorCTeMS, sefaz.AutorizadorCTeMT, sefaz.AutorizadorCTePR, sefaz.AutorizadorCTeSP,
		sefaz.AutorizadorCTeSVRS, sefaz.AutorizadorCTeSVCRS, sefaz.AutorizadorCTeSVCSP,
	}
	for _, a := range autorizadores {
		for _, ambiente := range []cte.Ambiente{cte.Producao, cte.Homologacao} {
			qr, err := sefaz.QRCodeCTe(a, ambiente, ch)
			if err != nil {
				t.Fatalf("%s, ambiente %s: %v", a, ambiente, err)
			}
			if !qrCodCTe.MatchString(qr) || !strings.HasSuffix(qr, "&tpAmb="+string(ambiente)) {
				t.Errorf("%s, ambiente %s: %q fora do padrão", a, ambiente, qr)
			}
		}
	}
	if qr, _ := sefaz.QRCodeCTe(sefaz.AutorizadorCTeSP, cte.Homologacao, ch); !strings.HasPrefix(qr, "https://homologacao.nfe.fazenda.sp.gov.br/") {
		t.Errorf("SP em homologação aponta para %q", qr)
	}
}

func TestQRCodeCTeRecusa(t *testing.T) {
	ch := chaveCTe(t)
	if _, err := sefaz.QRCodeCTe("XX", cte.Homologacao, ch); err == nil {
		t.Error("autorizador desconhecido passou")
	}
	if _, err := sefaz.QRCodeCTe(sefaz.AutorizadorCTeSVRS, "3", ch); err == nil {
		t.Error("ambiente 3 passou")
	}
	errada := ch[:43] + string(rune('0'+(ch[43]-'0'+1)%10))
	if _, err := sefaz.QRCodeCTe(sefaz.AutorizadorCTeSVRS, cte.Homologacao, errada); err == nil {
		t.Error("chave com dígito errado passou")
	}
}

// A Sefaz Virtual de Contingência de cada UF (NT 2012/004 §9): RS e as UFs da SVRS, MG e PR na SVC-SP; SP, MT, MS e
// as da SVSP na SVC-RS. E AP, PE e RR autorizam na SVSP (endereços de SP), não na SVRS.
func TestContingenciaCTePorUF(t *testing.T) {
	casos := map[uf.UF]struct {
		svc    sefaz.AutorizadorCTe
		tpEmis cte.TipoEmissao
		origem sefaz.AutorizadorCTe
	}{
		uf.RS: {sefaz.AutorizadorCTeSVCSP, cte.EmissaoSVCSP, sefaz.AutorizadorCTeSVRS},
		uf.BA: {sefaz.AutorizadorCTeSVCSP, cte.EmissaoSVCSP, sefaz.AutorizadorCTeSVRS},
		uf.MG: {sefaz.AutorizadorCTeSVCSP, cte.EmissaoSVCSP, sefaz.AutorizadorCTeMG},
		uf.PR: {sefaz.AutorizadorCTeSVCSP, cte.EmissaoSVCSP, sefaz.AutorizadorCTePR},
		uf.SP: {sefaz.AutorizadorCTeSVCRS, cte.EmissaoSVCRS, sefaz.AutorizadorCTeSP},
		uf.MT: {sefaz.AutorizadorCTeSVCRS, cte.EmissaoSVCRS, sefaz.AutorizadorCTeMT},
		uf.PE: {sefaz.AutorizadorCTeSVCRS, cte.EmissaoSVCRS, sefaz.AutorizadorCTeSP},
		uf.RR: {sefaz.AutorizadorCTeSVCRS, cte.EmissaoSVCRS, sefaz.AutorizadorCTeSP},
		uf.AP: {sefaz.AutorizadorCTeSVCRS, cte.EmissaoSVCRS, sefaz.AutorizadorCTeSP},
		uf.MS: {sefaz.AutorizadorCTeSVCRS, cte.EmissaoSVCRS, sefaz.AutorizadorCTeMS},
	}
	for estado, esperado := range casos {
		svc, tpEmis, err := sefaz.ContingenciaCTeDe(estado)
		if err != nil || svc != esperado.svc || tpEmis != esperado.tpEmis {
			t.Errorf("%s: SVC %s, tpEmis %s (%v)", estado, svc, tpEmis, err)
		}
		if origem, err := sefaz.AutorizadorCTeDe(estado); err != nil || origem != esperado.origem {
			t.Errorf("%s: autorizador %s (%v)", estado, origem, err)
		}
	}
}

// O QR Code da contingência offline leva o sign: a assinatura RSA-SHA1 da chave, que confere com a chave pública do
// certificado.
func TestQRCodeCTeAssinado(t *testing.T) {
	const chaveAcesso = "43260312345678000195570010000009871122334411"
	cert := certtest.MustGerar(certtest.Opcoes{CNPJ: "12345678000195"})
	texto, err := sefaz.QRCodeCTeAssinado(sefaz.AutorizadorCTeSVRS, cte.Homologacao, chaveAcesso, cert)
	if err != nil {
		t.Fatal(err)
	}
	if !qrCodCTeAssinado.MatchString(texto) {
		t.Fatalf("QR Code fora do padrão do esquema: %s", texto)
	}
	_, sign, ok := strings.Cut(texto, "&sign=")
	if !ok || !strings.HasPrefix(texto, "https://dfe-portal.svrs.rs.gov.br/cte/qrCode?chCTe="+chaveAcesso+"&tpAmb=2") {
		t.Fatalf("QR Code %s", texto)
	}
	assinatura, err := base64.StdEncoding.DecodeString(sign)
	if err != nil {
		t.Fatal(err)
	}
	resumo := sha1.Sum([]byte(chaveAcesso)) //nolint:gosec // o leiaute fixa o SHA-1.
	if err := rsa.VerifyPKCS1v15(cert.Folha.PublicKey.(*rsa.PublicKey), crypto.SHA1, resumo[:], assinatura); err != nil {
		t.Fatalf("o sign não confere com a chave pública: %v", err)
	}
	if _, err := sefaz.QRCodeCTeAssinado(sefaz.AutorizadorCTeSVRS, cte.Homologacao, chaveAcesso, nil); err == nil {
		t.Fatal("assinou sem certificado")
	}
}

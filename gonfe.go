// Package gonfe é a raiz de uma biblioteca para emissão de documentos fiscais
// eletrônicos brasileiros: CT-e, CT-e OS, CT-e Simplificado e MDF-e, NF-e e
// NFC-e. Monta o XML pelo leiaute, valida, assina, transmite à SEFAZ e gera os
// documentos auxiliares em PDF, em Go puro, sem CGO. A plataforma suportada e
// testada é Linux.
//
// Este pacote não contém funcionalidade: serve de porta de entrada para a
// documentação. O código está nos subpacotes, cada um com uma
// responsabilidade:
//
// Transporte:
//
//   - [github.com/sisgt-sistemas/gonfe/cte] — CT-e modelo 57, leiaute 4.00, e os
//     eventos do CT-e (cancelamento, carta de correção, comprovante e insucesso
//     de entrega, desacordo), que valem para os três modelos do CT-e.
//   - [github.com/sisgt-sistemas/gonfe/cteos] — CT-e Outros Serviços, modelo 67.
//   - [github.com/sisgt-sistemas/gonfe/ctesimp] — CT-e Simplificado.
//   - [github.com/sisgt-sistemas/gonfe/mdfe] — MDF-e modelo 58, leiaute 3.00, com
//     encerramento, cancelamento e inclusão de condutor.
//
// Notas fiscais:
//
//   - [github.com/sisgt-sistemas/gonfe/nfe] — NF-e e NFC-e no leiaute 4.00.
//   - [github.com/sisgt-sistemas/gonfe/nfce] — QR Code e URLs de consulta da NFC-e.
//   - [github.com/sisgt-sistemas/gonfe/evento] — eventos da NF-e e inutilização.
//   - [github.com/sisgt-sistemas/gonfe/dfe] — distribuição de DF-e.
//
// Comunicação, impressão e base:
//
//   - [github.com/sisgt-sistemas/gonfe/sefaz] — clientes dos serviços da NF-e, do
//     CT-e e do MDF-e (SOAP 1.2, TLS mútuo), endereços por UF, contingência
//     do CT-e (SVC) e QR Code do DACTE.
//   - [github.com/sisgt-sistemas/gonfe/danfe] — DACTE (A4, meia folha e dois por
//     A4), DACTE OS, DACTE simplificado, DAMDFE, comprovante de evento do CT-e,
//     DANFE e cupom da NFC-e, em PDF.
//   - [github.com/sisgt-sistemas/gonfe/certificado] — certificados A1 em PKCS#12
//     (DER ou BER).
//   - [github.com/sisgt-sistemas/gonfe/icpbrasil] — as raízes da ICP-Brasil em que
//     a conexão com a SEFAZ confia.
//   - [github.com/sisgt-sistemas/gonfe/xmldsig] — assinatura e verificação no perfil
//     de XML Signature da SEFAZ.
//   - [github.com/sisgt-sistemas/gonfe/xsd] — validação contra os esquemas
//     oficiais, pelo xmllint.
//   - [github.com/sisgt-sistemas/gonfe/chave] — chave de acesso de 44 posições.
//   - [github.com/sisgt-sistemas/gonfe/tipos] — decimal de precisão fixa, data e
//     data/hora nos formatos do leiaute.
//   - [github.com/sisgt-sistemas/gonfe/validacao] — CPF, CNPJ (inclusive
//     alfanumérico) e inscrição estadual.
//   - [github.com/sisgt-sistemas/gonfe/uf] — códigos do IBGE, nomes e fusos horários.
//
// # Emissão de um CT-e
//
//	cert, _ := certificado.CarregarArquivo("certificado.pfx", senha)
//
//	c := cte.Novo(cte.ModalRodoviario)
//	// ... preencher ide, emitente, partes, componentes do frete, ICMS e carga
//
//	c.Preparar()                 // normaliza, soma o vPrest e gera a chave
//	c.Validar()                  // cte.Erros; AssinarCom não valida
//
//	cliente, _ := sefaz.NovoClienteCTe(sefaz.ConfigCTe{
//		UF: uf.RS, Ambiente: cte.Homologacao, Certificado: cert,
//	})
//	qr, _ := cliente.QRCode(c.Chave())
//	c.InfCTeSupl = &cte.InfCTeSupl{QrCodCTe: qr}
//
//	assinado, _ := c.AssinarCom(cert)
//	ret, err := cliente.Autorizar(ctx, assinado) // rejeição: *sefaz.ErroSefaz
//	proc, _ := cte.MontarCTeProc(assinado, ret.ProtCTe)
//	pdf, _ := danfe.GerarDACTE(proc, danfe.Opcoes{})
//
// O MDF-e segue o mesmo caminho com [github.com/sisgt-sistemas/gonfe/mdfe] e
// sefaz.NovoClienteMDFe, e a NF-e com [github.com/sisgt-sistemas/gonfe/nfe] e
// sefaz.NovoCliente.
//
// # Mais documentação
//
// O guia para LLMs e agentes, com as regras e as receitas completas do CT-e e
// do MDF-e, é o arquivo llms.txt na raiz do repositório
// (https://github.com/sisgt-sistemas/gonfe/blob/main/llms.txt). Os guias por
// assunto estão no diretório docs, e os exemplos executáveis, no diretório
// exemplos.
//
// # Aviso legal
//
// Este projeto não tem vínculo com a Receita Federal do Brasil nem com nenhuma
// Secretaria de Fazenda estadual. A responsabilidade pelos documentos emitidos
// é de quem os emite.
package gonfe

import (
	_ "embed"
	"strings"
)

//go:embed VERSION
var versao string

// VersaoAtual devolve a versão desta biblioteca, lida do arquivo VERSION do
// módulo, como "1.7.0".
func VersaoAtual() string { return strings.TrimSpace(versao) }

// Versao era a versão desta biblioteca.
//
// Deprecated: a constante parou de acompanhar as versões na 0.5.0, porque o
// fluxo de release só mexe no arquivo VERSION. Use [VersaoAtual].
const Versao = "0.5.0"

// VersaoLeiaute é a versão do leiaute da NF-e, da NFC-e e do CT-e. O MDF-e
// segue o leiaute 3.00 (mdfe.Versao).
const VersaoLeiaute = "4.00"

// O comando transporte percorre, em homologação, o ciclo do CT-e rodoviário e do MDF-e: monta, valida, assina,
// autoriza, gera o DACTE, registra eventos e encerra o manifesto.
//
// Os trechos entre "// llms:inicio <nome>" e "// llms:fim" são as receitas do llms.txt, na raiz do repositório: um
// teste do internal/archtest confere que o llms.txt traz cada um exatamente como está aqui, e o gate compila este
// arquivo. Mude a receita aqui e copie para o llms.txt.
//
//	GONFE_CERT   caminho do certificado A1 (.pfx)
//	GONFE_SENHA  senha do certificado
//
// Uso:
//
//	transporte cte <chave da NF-e transportada>
//	transporte cancelar <cteProc.xml> <justificativa>
//	transporte mdfe <chave do CT-e autorizado>
//	transporte encerrar <mdfeProc.xml> <código IBGE do município>
//	transporte svc -
//	transporte dactes <cteProc.xml>...
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/sisgt-sistemas/gonfe/certificado"
	"github.com/sisgt-sistemas/gonfe/cte"
	"github.com/sisgt-sistemas/gonfe/danfe"
	"github.com/sisgt-sistemas/gonfe/mdfe"
	"github.com/sisgt-sistemas/gonfe/sefaz"
	"github.com/sisgt-sistemas/gonfe/tipos"
	"github.com/sisgt-sistemas/gonfe/uf"
)

func main() {
	if len(os.Args) < 3 {
		log.Fatal("uso: transporte cte|cancelar|mdfe|encerrar|svc|dactes <argumentos>; veja o comentário do pacote")
	}
	ctx, cancelar := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancelar()

	cert, err := carregarCertificado(os.Getenv("GONFE_CERT"), os.Getenv("GONFE_SENHA"))
	if err != nil {
		log.Fatal(err)
	}
	args := os.Args[2:]
	switch os.Args[1] {
	case "cte":
		err = emitirCTe(ctx, cert, montarCTe(cert.CNPJ(), args[0]))
	case "cancelar":
		err = cancelarCTe(ctx, cert, ler(args[0]), args[len(args)-1])
	case "mdfe":
		err = emitirMDFe(ctx, cert, montarMDFe(cert.CNPJ(), args[0]))
	case "encerrar":
		municipio, _ := strconv.Atoi(args[len(args)-1])
		err = encerrarMDFe(ctx, cert, ler(args[0]), municipio)
	case "svc":
		var tpEmis cte.TipoEmissao
		if _, tpEmis, err = clienteSVC(ctx, cert, cte.Homologacao); err == nil {
			log.Printf("SVC ativa: emita com tpEmis %s", tpEmis)
		}
	case "dactes":
		err = dactesMeiaFolha(args)
	default:
		err = fmt.Errorf("comando desconhecido: %s", os.Args[1])
	}
	if err != nil {
		log.Fatal(err)
	}
}

func ler(caminho string) []byte {
	dados, err := os.ReadFile(caminho)
	if err != nil {
		log.Fatal(err)
	}
	return dados
}

// llms:inicio certificado
func carregarCertificado(caminho, senha string) (*certificado.Certificado, error) {
	cert, err := certificado.CarregarArquivo(caminho, senha) // A1 em DER ou em BER
	if err != nil {
		return nil, err // certificado.ErrSenhaIncorreta quando a senha não confere
	}
	if cert.DiasParaVencer() < 30 {
		log.Printf("o certificado de %s vence em %d dias", cert.CNPJ(), cert.DiasParaVencer())
	}
	return cert, nil // serve como assinante (xmldsig.Assinante) e como certificado do TLS
}

// llms:fim

// llms:inicio cte-montar
func montarCTe(cnpjEmitente, chaveNFe string) *cte.CTe {
	c := cte.Novo(cte.ModalRodoviario) // modelo 57, normal, emissão normal

	ide := &c.InfCte.Ide
	ide.CFOP = "5353"
	ide.NatOp = "PRESTACAO DE SERVICO DE TRANSPORTE"
	ide.Serie, ide.NCT = 1, 987 // a numeração é sua: número autorizado não volta
	ide.DhEmi = tipos.AgoraEm(uf.RS.Fuso())
	ide.TpAmb = cte.Homologacao
	ide.CMunEnv, ide.XMunEnv, ide.UFEnv = 4314902, "PORTO ALEGRE", "RS"
	ide.CMunIni, ide.XMunIni, ide.UFIni = 4314902, "PORTO ALEGRE", "RS"
	ide.CMunFim, ide.XMunFim, ide.UFFim = 4305108, "CAXIAS DO SUL", "RS"
	ide.IndIEToma = cte.ContribuinteICMS
	ide.Toma3 = &cte.Toma3{Toma: cte.TomadorRemetente} // terceiro: ide.Toma4, nunca os dois

	c.InfCte.Emit = cte.Emit{
		CNPJ: cnpjEmitente, IE: "0961234567", XNome: "TRANSPORTES EXEMPLO LTDA", CRT: "3",
		EnderEmit: cte.EnderecoEmitente{
			XLgr: "AVENIDA DAS INDUSTRIAS", Nro: "2000", XBairro: "DISTRITO INDUSTRIAL",
			CMun: 4314902, XMun: "PORTO ALEGRE", CEP: "91150-000", UF: "RS", // a máscara sai no Preparar
		},
	}
	c.InfCte.Rem = &cte.Rem{
		CNPJ: "11222333000181", IE: "1234567890", XNome: "INDUSTRIA REMETENTE SA",
		EnderReme: &cte.Endereco{
			XLgr: "RUA DA FABRICA", Nro: "100", XBairro: "INDUSTRIAL",
			CMun: 4314902, XMun: "PORTO ALEGRE", CEP: "91000000", UF: "RS", CPais: 1058, XPais: "BRASIL",
		},
	}
	c.InfCte.Dest = &cte.Dest{
		CNPJ: "99999999000191", IE: "0987654321", XNome: "COMERCIO DESTINATARIO LTDA",
		EnderDest: &cte.Endereco{
			XLgr: "RUA DO COMERCIO", Nro: "500", XBairro: "CENTRO",
			CMun: 4305108, XMun: "CAXIAS DO SUL", CEP: "95010000", UF: "RS", CPais: 1058, XPais: "BRASIL",
		},
	}

	// Valores sempre em tipos.Decimal, nunca float64. O vTPrest e o vRec saem da soma dos componentes.
	c.InfCte.VPrest.Comp = []cte.Componente{
		{XNome: "FRETE PESO", VComp: tipos.D("850.00")},
		{XNome: "PEDAGIO", VComp: tipos.D("150.00")},
	}
	base := tipos.D("1000.00")
	c.InfCte.Imp.ICMS.ICMS00 = &cte.ICMS00{ // a biblioteca não calcula imposto: confere a coerência
		CST: "00", VBC: base, PICMS: tipos.D("12.00"), VICMS: base.Percentual(tipos.D("12.00"), 2),
	}

	c.InfCte.InfCTeNorm.InfCarga = cte.InfCarga{
		VCarga: tipos.Ptr(tipos.D("52000.00")), ProPred: "BEBIDAS",
		InfQ: []cte.InfQ{{CUnid: cte.UnidadeKG, TpMed: "PESO BRUTO", QCarga: tipos.D("12500.0000")}},
	}
	c.InfCte.InfCTeNorm.InfDoc = &cte.InfDoc{InfNFe: []cte.InfNFe{{Chave: chaveNFe}}}
	c.InfCte.InfCTeNorm.InfModal.Rodo = &cte.Rodo{RNTRC: "12345678"} // no 4.00, veículo e motorista vão no MDF-e
	return c
}

// llms:fim

// llms:inicio cte-emitir
func emitirCTe(ctx context.Context, cert *certificado.Certificado, c *cte.CTe) error {
	cte.AjustarParaHomologacao(c)        // o xNome exigido em homologação (rejeições 646 a 649); em produção não faz nada
	if err := c.Preparar(); err != nil { // normaliza, soma o vPrest e gera a chave
		return err
	}
	// AssinarCom não valida: valide antes, para não gastar uma ida à SEFAZ (e não cair no consumo indevido, 678).
	if err := c.Validar(); err != nil {
		var erros cte.Erros
		if errors.As(err, &erros) {
			for _, e := range erros {
				log.Printf("%s: %s", e.Campo, e.Mensagem) // Campo é o caminho no leiaute: "infCTeNorm.infCarga.vCarga"
			}
		}
		return err
	}

	cliente, err := sefaz.NovoClienteCTe(sefaz.ConfigCTe{UF: uf.RS, Ambiente: cte.Homologacao, Certificado: cert})
	if err != nil {
		return err
	}
	qr, err := cliente.QRCode(c.Chave()) // o infCTeSupl é obrigatório no 4.00 e fica fora da assinatura
	if err != nil {
		return err
	}
	c.InfCTeSupl = &cte.InfCTeSupl{QrCodCTe: qr}

	assinado, err := c.AssinarCom(cert) // Preparar (idempotente) + XML + assinatura do infCte
	if err != nil {
		return err
	}
	// Guarde o assinado antes de enviar: sem resposta, consulte a chave (cliente.ConsultarCTe), não reenvie outro.
	ret, err := cliente.Autorizar(ctx, assinado) // síncrono: a resposta já traz o protocolo
	var rejeicao *sefaz.ErroSefaz
	if errors.As(err, &rejeicao) {
		return fmt.Errorf("rejeitado com %d: %s", rejeicao.CStat, rejeicao.XMotivo) // ret também vem preenchido
	}
	if err != nil {
		return err // rede, TLS ou SOAP: o CT-e pode ter chegado; consulte antes de reenviar
	}
	proc, err := cte.MontarCTeProc(assinado, ret.ProtCTe) // o XML de distribuição: guarde-o
	if err != nil {
		return err
	}
	pdf, err := danfe.GerarDACTE(proc, danfe.Opcoes{Homologacao: true})
	if err != nil {
		return err
	}
	return errors.Join(os.WriteFile(c.Chave()+"-procCTe.xml", proc, 0o600), os.WriteFile(c.Chave()+".pdf", pdf, 0o600))
}

// llms:fim

// llms:inicio cte-evento
func cancelarCTe(ctx context.Context, cert *certificado.Certificado, procCTe []byte, justificativa string) error {
	c, prot, err := cte.LerCTeProc(procCTe)
	if err != nil {
		return err
	}
	ev, err := cte.NovoCancelamento(cte.DadosCancelamento{
		Chave: c.Chave(), CNPJ: c.InfCte.Emit.CNPJ, Ambiente: prot.InfProt.TpAmb,
		Protocolo: prot.InfProt.NProt, Justificativa: justificativa, // 15 a 255 caracteres; até 168 h depois
	}) // sem UF, o evento vai ao autorizador da UF da chave
	if err != nil {
		return err
	}
	assinado, err := ev.AssinarCom(cert)
	if err != nil {
		return err
	}
	cliente, err := sefaz.NovoClienteCTe(sefaz.ConfigCTe{UF: uf.RS, Ambiente: prot.InfProt.TpAmb, Certificado: cert})
	if err != nil {
		return err
	}
	ret, err := cliente.EnviarEvento(ctx, assinado) // um evento por vez; *sefaz.ErroSefaz se não registrado
	if err != nil {
		return err
	}
	proc, err := sefaz.MontarProcEventoCTe(assinado, ret) // procEventoCTe, com o retorno assinado pela SEFAZ
	if err != nil {
		return err
	}
	comprovante, err := danfe.GerarEventoCTe(proc, danfe.Opcoes{})
	if err != nil {
		return err
	}
	return errors.Join(os.WriteFile(c.Chave()+"-canc.xml", proc, 0o600), os.WriteFile(c.Chave()+"-canc.pdf", comprovante, 0o600))
}

// llms:fim

// llms:inicio cte-contingencia
// clienteSVC devolve o cliente da Sefaz Virtual de Contingência da UF e o tpEmis que o CT-e precisa levar.
func clienteSVC(ctx context.Context, cert *certificado.Certificado, ambiente cte.Ambiente) (*sefaz.ClienteCTe, cte.TipoEmissao, error) {
	svc, tpEmis, err := sefaz.ContingenciaCTeDe(uf.RS) // RS: SVC-SP (tpEmis 8); SP: SVC-RS (7)
	if err != nil {
		return nil, "", err
	}
	cliente, err := sefaz.NovoClienteCTe(sefaz.ConfigCTe{UF: uf.RS, Ambiente: ambiente, Certificado: cert, Autorizador: svc})
	if err != nil {
		return nil, "", err
	}
	status, err := cliente.StatusServico(ctx) // leva o cUF: a SVC diz se está ativa para a UF
	if err != nil {
		return nil, "", err
	}
	if status.CStat != sefaz.StatusSVCAtiva { // 114: a SEFAZ de origem não ativou a SVC
		return nil, "", fmt.Errorf("SVC inativa para a UF: %d %s", status.CStat, status.XMotivo)
	}
	// No CT-e: ide.TpEmis = tpEmis, número novo (a chave muda), sem dhCont nem xJust (só na offline, tpEmis 2).
	return cliente, tpEmis, nil
}

// llms:fim

// llms:inicio mdfe
func montarMDFe(cnpjEmitente, chaveCTe string) *mdfe.MDFe {
	m := mdfe.Novo(mdfe.ModalRodoviario)

	ide := &m.InfMDFe.Ide
	ide.TpAmb = mdfe.Homologacao
	ide.TpEmit = mdfe.EmitentePrestadorServico // transportadora com CT-e
	ide.Serie, ide.NMDF = 1, 55
	ide.DhEmi = tipos.AgoraEm(uf.RS.Fuso())
	ide.UFIni, ide.UFFim = "RS", "RS"
	ide.InfMunCarrega = []mdfe.InfMunCarrega{{CMunCarrega: 4314902, XMunCarrega: "PORTO ALEGRE"}}

	m.InfMDFe.Emit = mdfe.Emit{
		CNPJ: cnpjEmitente, IE: "0961234567", XNome: "TRANSPORTES EXEMPLO LTDA",
		EnderEmit: mdfe.Endereco{
			XLgr: "AVENIDA DAS INDUSTRIAS", Nro: "2000", XBairro: "DISTRITO INDUSTRIAL",
			CMun: 4314902, XMun: "PORTO ALEGRE", CEP: "91150000", UF: "RS",
		},
	}
	m.InfMDFe.InfModal.Rodo = &mdfe.Rodo{
		InfANTT: &mdfe.InfANTT{RNTRC: "12345678"},
		VeicTracao: mdfe.VeicTracao{
			Placa: "ABC1D23", Tara: 8500, CapKG: 22000, UF: "RS",
			TpRod: mdfe.RodadoCavaloMec, TpCar: mdfe.CarroceriaFechadaBau,
			Condutor: []mdfe.Condutor{{XNome: "JOAO DA SILVA", CPF: "52998224725"}},
		},
	}
	m.InfMDFe.InfDoc.InfMunDescarga = []mdfe.InfMunDescarga{{
		CMunDescarga: 4305108, XMunDescarga: "CAXIAS DO SUL",
		InfCTe: []mdfe.InfCTe{{ChCTe: chaveCTe}},
	}}
	m.InfMDFe.ProdPred = &mdfe.ProdPred{TpCarga: "05", XProd: "BEBIDAS", NCM: "2202.10.00"} // NCM perde os pontos
	// qCTe, qNFe e qMDFe saem do Preparar; o valor e o peso, não: vêm da pesagem e das notas.
	m.InfMDFe.Tot = mdfe.Tot{VCarga: tipos.D("52000.00"), CUnid: mdfe.UnidadeKG, QCarga: tipos.D("12500.0000")}
	return m
}

func emitirMDFe(ctx context.Context, cert *certificado.Certificado, m *mdfe.MDFe) error {
	// O Preparar também preenche o QR Code (infMDFeSupl), com o endereço único da SVRS; na contingência offline
	// (tpEmis 2), preencha depois dele com sefaz.QRCodeMDFeAssinado.
	if err := m.Preparar(); err != nil {
		return err
	}
	if err := m.Validar(); err != nil { // mdfe.Erros, como no CT-e
		return err
	}
	// O MDF-e é centralizado na SVRS para todas as UFs.
	cliente, err := sefaz.NovoClienteMDFe(sefaz.ConfigMDFe{UF: uf.RS, Ambiente: mdfe.Homologacao, Certificado: cert})
	if err != nil {
		return err
	}
	// Manifesto em aberto bloqueia o seguinte, e a rejeição não diz qual: consulte antes de emitir.
	pendentes, err := cliente.NaoEncerrados(ctx, m.InfMDFe.Emit.CNPJ)
	if err != nil {
		return err
	}
	for _, chave := range pendentes.Chaves() {
		log.Printf("encerrar antes de emitir: %s", chave)
	}
	assinado, err := m.AssinarCom(cert) // também não valida
	if err != nil {
		return err
	}
	ret, err := cliente.Autorizar(ctx, assinado) // síncrono; rejeição como *sefaz.ErroSefaz
	if err != nil {
		return err
	}
	proc, err := mdfe.MontarMDFeProc(assinado, ret.ProtMDFe)
	if err != nil {
		return err
	}
	pdf, err := danfe.GerarDAMDFE(proc, danfe.Opcoes{Homologacao: true})
	if err != nil {
		return err
	}
	return errors.Join(os.WriteFile(m.Chave()+"-procMDFe.xml", proc, 0o600), os.WriteFile(m.Chave()+".pdf", pdf, 0o600))
}

func encerrarMDFe(ctx context.Context, cert *certificado.Certificado, procMDFe []byte, municipio int) error {
	m, prot, err := mdfe.LerMDFeProc(procMDFe)
	if err != nil {
		return err
	}
	ev, err := mdfe.NovoEncerramento(mdfe.DadosEncerramento{
		Chave: m.Chave(), CNPJ: m.InfMDFe.Emit.CNPJ, Ambiente: prot.InfProt.TpAmb,
		Protocolo: prot.InfProt.NProt, UF: uf.RS,
		CodigoMunicipio: municipio, // onde a viagem terminou de fato
	})
	if err != nil {
		return err
	}
	assinado, err := ev.AssinarCom(cert)
	if err != nil {
		return err
	}
	cliente, err := sefaz.NovoClienteMDFe(sefaz.ConfigMDFe{UF: uf.RS, Ambiente: prot.InfProt.TpAmb, Certificado: cert})
	if err != nil {
		return err
	}
	ret, err := cliente.EnviarEvento(ctx, assinado) // o encerramento responde 132, os demais 135
	if err != nil {
		return err
	}
	if !ret.Registrado() {
		return fmt.Errorf("encerramento não registrado: %d %s", ret.InfEvento.CStat, ret.InfEvento.XMotivo)
	}
	proc, err := sefaz.MontarProcEventoMDFe(assinado, ret) // procEventoMDFe: guarde-o
	if err != nil {
		return err
	}
	return os.WriteFile(m.Chave()+"-enc.xml", proc, 0o600)
}

// llms:fim

// llms:inicio dacte-meia-folha
func dactesMeiaFolha(arquivos []string) error {
	var procs [][]byte
	for _, a := range arquivos {
		procs = append(procs, ler(a))
	}
	// Um DACTE por meia folha (A5 paisagem), sem canhoto por padrão (CanhotoNaMeiaFolha liga)...
	a5, err := danfe.GerarDACTE(procs[0], danfe.Opcoes{Papel: danfe.PapelA5})
	if err != nil {
		return err // danfe.ErrNaoCabe quando os documentos não cabem na meia folha
	}
	// ...ou dois por A4 retrato, com a linha de corte.
	a4, err := danfe.GerarDACTEsEmA4(procs, danfe.Opcoes{})
	if err != nil {
		return err
	}
	return errors.Join(os.WriteFile("dacte-a5.pdf", a5, 0o600), os.WriteFile("dactes-a4.pdf", a4, 0o600))
}

// llms:fim

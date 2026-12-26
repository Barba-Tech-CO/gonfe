package cte_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/sisgt-sistemas/gonfe/cte"
	"github.com/sisgt-sistemas/gonfe/internal/certtest"
	"github.com/sisgt-sistemas/gonfe/tipos"
	"github.com/sisgt-sistemas/gonfe/uf"
	"github.com/sisgt-sistemas/gonfe/xsd"
)

// nfeEntregue é a chave de uma NF-e (modelo 55) com o dígito certo.
const nfeEntregue = "43260312345678000195550010000001231000001231"

func localExemplo() cte.LocalEntrega {
	return cte.LocalEntrega{
		Latitude: "-30.034647", Longitude: "-51.217658",
		Hash:         cte.HashEntrega(chaveDoConhecimento, []byte("assinatura do recebedor")),
		DataHoraHash: tipos.DH("2026-03-05T14:31:00-03:00"),
	}
}

func comprovanteExemplo() cte.DadosComprovanteEntrega {
	return cte.DadosComprovanteEntrega{
		Chave: chaveDoConhecimento, CNPJ: cnpjTransportadora, Ambiente: cte.Homologacao, UF: uf.RS,
		DataHora: tipos.DH("2026-03-05T14:35:00-03:00"), Protocolo: "143260000054321",
		Entrega: tipos.DH("2026-03-05T14:30:00-03:00"), Documento: "1234567890", Nome: "Maria da Silva",
		Local: localExemplo(), NFe: []string{nfeEntregue},
	}
}

func insucessoExemplo() cte.DadosInsucessoEntrega {
	return cte.DadosInsucessoEntrega{
		Chave: chaveDoConhecimento, CNPJ: cnpjTransportadora, Ambiente: cte.Homologacao, UF: uf.RS,
		DataHora: tipos.DH("2026-03-05T14:35:00-03:00"), Protocolo: "143260000054321",
		Tentativa: tipos.DH("2026-03-05T14:30:00-03:00"), Numero: 1, Motivo: cte.MotivoOutros,
		Justificativa: "Portaria fechada no horário combinado com o cliente",
		Local:         localExemplo(), NFe: []string{nfeEntregue},
	}
}

func cancelamentoEntregaExemplo() cte.DadosCancelamentoEntrega {
	return cte.DadosCancelamentoEntrega{
		Chave: chaveDoConhecimento, CNPJ: cnpjTransportadora, Ambiente: cte.Homologacao, UF: uf.RS,
		DataHora: tipos.DH("2026-03-05T15:00:00-03:00"), Protocolo: "143260000054321", ProtocoloEvento: "143260000099999",
	}
}

// Cada evento do CT-e, assinado, passa no envelope (eventoCTe) e o detalhe no esquema do tipo: é o que a SEFAZ confere
// antes das regras de negócio. Sem isto, o Id de 54 caracteres passou anos sem ninguém ver.
func TestEventosPassamNoEsquema(t *testing.T) {
	cert := certtest.MustGerar(certtest.Opcoes{CNPJ: cnpjTransportadora})
	semNFe := comprovanteExemplo()
	semNFe.NFe, semNFe.Local.Latitude, semNFe.Local.Longitude = nil, "", ""
	motivoSimples := insucessoExemplo()
	motivoSimples.Motivo, motivoSimples.Justificativa, motivoSimples.Numero = cte.MotivoRecusaDoRecebedor, "", 0
	carta := cte.DadosCartaCorrecao{
		Chave: chaveDoConhecimento, CNPJ: cnpjTransportadora, Ambiente: cte.Homologacao, UF: uf.RS, Sequencia: 2,
		DataHora:  tipos.DH("2026-03-04T10:00:00-03:00"),
		Correcoes: []cte.Correcao{{GrupoAlterado: "compl", CampoAlterado: "xObs", ValorAlterado: "Entregar pela doca 3"}},
	}
	desacordo := cte.DadosDesacordo{
		Chave: chaveDoConhecimento, CNPJ: cnpjTransportadora, Ambiente: cte.Homologacao, UF: uf.RS,
		DataHora: tipos.DH("2026-03-04T10:00:00-03:00"), Observacao: "Carga entregue com avaria na embalagem",
	}
	casos := map[string]func() (*cte.Evento, error){
		"cancelamento":           func() (*cte.Evento, error) { return cte.NovoCancelamento(cancelamentoExemplo()) },
		"carta de correção":      func() (*cte.Evento, error) { return cte.NovaCartaCorrecao(carta) },
		"desacordo":              func() (*cte.Evento, error) { return cte.NovoDesacordo(desacordo) },
		"comprovante":            func() (*cte.Evento, error) { return cte.NovoComprovanteEntrega(comprovanteExemplo()) },
		"comprovante sem NF-e":   func() (*cte.Evento, error) { return cte.NovoComprovanteEntrega(semNFe) },
		"insucesso":              func() (*cte.Evento, error) { return cte.NovoInsucessoEntrega(insucessoExemplo()) },
		"insucesso sem motivo 4": func() (*cte.Evento, error) { return cte.NovoInsucessoEntrega(motivoSimples) },
		"cancela o comprovante": func() (*cte.Evento, error) {
			return cte.NovoCancelamentoComprovanteEntrega(cancelamentoEntregaExemplo())
		},
		"cancela o insucesso": func() (*cte.Evento, error) { return cte.NovoCancelamentoInsucessoEntrega(cancelamentoEntregaExemplo()) },
	}
	for nome, montar := range casos {
		t.Run(nome, func(t *testing.T) {
			e, err := montar()
			if err != nil {
				t.Fatal(err)
			}
			assinado, err := e.AssinarCom(cert)
			if err != nil {
				t.Fatal(err)
			}
			err = xsd.ValidarEventoCTe(assinado)
			if errors.Is(err, xsd.ErrSemXmllint) {
				t.Skip(err)
			}
			if err != nil {
				t.Fatalf("não passa no esquema: %v\n%s", err, assinado)
			}
		})
	}
}

// O esquema do tipo recusa o detalhe errado, que o envelope sozinho aceitaria: um nDoc de 21 caracteres.
func TestEsquemaDoDetalheRecusa(t *testing.T) {
	cert := certtest.MustGerar(certtest.Opcoes{CNPJ: cnpjTransportadora})
	e, err := cte.NovoComprovanteEntrega(comprovanteExemplo())
	if err != nil {
		t.Fatal(err)
	}
	e.InfEvento.DetEvento.EvComprovanteEntrega.NDoc = strings.Repeat("1", 21)
	assinado, err := e.AssinarCom(cert)
	if err != nil {
		t.Fatal(err)
	}
	err = xsd.ValidarEventoCTe(assinado)
	if errors.Is(err, xsd.ErrSemXmllint) {
		t.Skip(err)
	}
	if !errors.Is(err, xsd.ErrInvalido) || !strings.Contains(err.Error(), "nDoc") {
		t.Fatalf("um nDoc de 21 caracteres passou: %v", err)
	}
}

// O complementar não tem modal: passa no esquema do documento sem exigir o do modal.
func TestComplementarPassaNoEsquema(t *testing.T) {
	cert := certtest.MustGerar(certtest.Opcoes{CNPJ: cnpjTransportadora})
	c := conhecimentoExemplo()
	c.InfCte.Ide.TpCTe = cte.CTeComplemento
	c.InfCte.InfCTeNorm = nil
	c.InfCte.InfCteComp = &cte.InfCteComp{Chave: chaveDoConhecimento}
	if err := c.Preparar(); err != nil {
		t.Fatal(err)
	}
	assinado, err := c.AssinarCom(cert)
	if err != nil {
		t.Fatal(err)
	}
	err = xsd.ValidarCTe(assinado)
	if errors.Is(err, xsd.ErrSemXmllint) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatalf("o complementar não passa: %v", err)
	}
}

// O hash da entrega é o SHA-1 em Base64 da chave seguida da imagem em Base64 (NT 2019.001): 28 caracteres, e muda
// com a imagem.
func TestHashEntrega(t *testing.T) {
	a := cte.HashEntrega(chaveDoConhecimento, []byte("foto"))
	if len(a) != 28 || !strings.HasSuffix(a, "=") {
		t.Fatalf("hash %q", a)
	}
	// SHA-1 de "43260312345678000195570010000009871122334411Zm90bw==", calculado à parte.
	if a != "k5lVvaBTTE1wnBY42ZJnwKsJpMY=" {
		t.Fatalf("hash %q", a)
	}
	if cte.HashEntrega(chaveDoConhecimento, []byte("outra")) == a {
		t.Fatal("o hash não depende da imagem")
	}
}

// Cada tipo tem o seu limite de sequência: o cancelamento é um só; o comprovante vai até 99 e o insucesso até 999.
func TestSequenciaPorTipo(t *testing.T) {
	cancel := cancelamentoExemplo()
	cancel.Sequencia = 2
	if _, err := cte.NovoCancelamento(cancel); !errors.Is(err, cte.ErrDadosInvalidos) {
		t.Fatalf("um segundo cancelamento: %v", err)
	}
	comp := comprovanteExemplo()
	comp.Sequencia = 99
	if _, err := cte.NovoComprovanteEntrega(comp); err != nil {
		t.Fatalf("comprovante 99: %v", err)
	}
	comp.Sequencia = 100
	if _, err := cte.NovoComprovanteEntrega(comp); !errors.Is(err, cte.ErrDadosInvalidos) {
		t.Fatalf("comprovante 100: %v", err)
	}
	ins := insucessoExemplo()
	ins.Sequencia = 999
	e, err := cte.NovoInsucessoEntrega(ins)
	if err != nil {
		t.Fatalf("insucesso 999: %v", err)
	}
	if !strings.HasSuffix(e.InfEvento.Id, "999") {
		t.Fatalf("Id %s", e.InfEvento.Id)
	}
}

// Os dados que o leiaute recusa saem como erro na montagem, antes da SEFAZ.
func TestEntregaRecusaDadosInvalidos(t *testing.T) {
	casos := map[string]func() error{
		"insucesso outros sem justificativa": func() error {
			d := insucessoExemplo()
			d.Justificativa = "curta"
			_, err := cte.NovoInsucessoEntrega(d)
			return err
		},
		"justificativa fora do motivo outros": func() error {
			d := insucessoExemplo()
			d.Motivo = cte.MotivoEnderecoInexistente
			_, err := cte.NovoInsucessoEntrega(d)
			return err
		},
		"motivo desconhecido": func() error {
			d := insucessoExemplo()
			d.Motivo = "5"
			_, err := cte.NovoInsucessoEntrega(d)
			return err
		},
		"latitude sem longitude": func() error {
			d := comprovanteExemplo()
			d.Local.Longitude = ""
			_, err := cte.NovoComprovanteEntrega(d)
			return err
		},
		"coordenada com cinco casas": func() error {
			d := comprovanteExemplo()
			d.Local.Latitude = "-30.03464"
			_, err := cte.NovoComprovanteEntrega(d)
			return err
		},
		"hash que não é o da entrega": func() error {
			d := comprovanteExemplo()
			d.Local.Hash = "abc"
			_, err := cte.NovoComprovanteEntrega(d)
			return err
		},
		"recebedor sem nome": func() error {
			d := comprovanteExemplo()
			d.Nome = "M"
			_, err := cte.NovoComprovanteEntrega(d)
			return err
		},
		"NF-e com dígito errado": func() error {
			d := comprovanteExemplo()
			d.NFe = []string{nfeEntregue[:43] + "4"}
			_, err := cte.NovoComprovanteEntrega(d)
			return err
		},
		"cancelamento sem o protocolo do evento": func() error {
			d := cancelamentoEntregaExemplo()
			d.ProtocoloEvento = ""
			_, err := cte.NovoCancelamentoInsucessoEntrega(d)
			return err
		},
	}
	for nome, montar := range casos {
		if err := montar(); !errors.Is(err, cte.ErrDadosInvalidos) {
			t.Errorf("%s: %v", nome, err)
		}
	}
}

// Sem UF, o evento vai ao órgão da UF da chave (43, RS, no exemplo).
func TestEventoSemUFUsaADaChave(t *testing.T) {
	d := cancelamentoEntregaExemplo()
	d.UF = ""
	e, err := cte.NovoCancelamentoComprovanteEntrega(d)
	if err != nil {
		t.Fatal(err)
	}
	if e.InfEvento.COrgao != uf.RS.Codigo() {
		t.Fatalf("cOrgao = %d", e.InfEvento.COrgao)
	}
}

// NF-e de emitente com CPF (produtor rural) e de CNPJ alfanumérico (NT 2025.001) entram na entrega: o TChDFe aceita as
// duas, e o esquema confere.
func TestEntregaAceitaNFeComCPFeCNPJAlfanumerico(t *testing.T) {
	cert := certtest.MustGerar(certtest.Opcoes{CNPJ: cnpjTransportadora})
	d := comprovanteExemplo()
	d.NFe = []string{"43260300012345678901550010000001231000001230", "432603AB12CD34EF0195550010000001231000001234"}
	e, err := cte.NovoComprovanteEntrega(d)
	if err != nil {
		t.Fatal(err)
	}
	assinado, err := e.AssinarCom(cert)
	if err != nil {
		t.Fatal(err)
	}
	if err := xsd.ValidarEventoCTe(assinado); err != nil && !errors.Is(err, xsd.ErrSemXmllint) {
		t.Fatalf("não passa no esquema: %v", err)
	}
}

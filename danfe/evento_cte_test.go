package danfe_test

import (
	"bytes"
	"testing"

	"github.com/sisgt-sistemas/gonfe/cte"
	"github.com/sisgt-sistemas/gonfe/danfe"
	"github.com/sisgt-sistemas/gonfe/tipos"
	"github.com/sisgt-sistemas/gonfe/uf"
)

const chaveDoEvento = "43260312345678000195570010000009871122334411"

// procDoEvento junta o evento ao retorno da SEFAZ, como o procEventoCTe guardado.
func procDoEvento(t *testing.T, e *cte.Evento, err error) []byte {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	dados, err := e.XML()
	if err != nil {
		t.Fatal(err)
	}
	return []byte(`<procEventoCTe xmlns="http://www.portalfiscal.inf.br/cte" versao="4.00">` + string(dados) +
		`<retEventoCTe versao="4.00"><infEvento><tpAmb>2</tpAmb><cStat>135</cStat>` +
		`<xMotivo>Evento registrado e vinculado a CT-e</xMotivo><dhRegEvento>2026-11-14T15:13:00-03:00</dhRegEvento>` +
		`<nProt>143260000606593</nProt></infEvento></retEventoCTe></procEventoCTe>`)
}

// O comprovante de cada evento traz o tipo, a chave, o protocolo da SEFAZ e o detalhe que o XML registra.
func TestComprovanteDeEventoCTe(t *testing.T) {
	comum := func() (string, string, cte.Ambiente, uf.UF, tipos.DataHora) {
		return chaveDoEvento, "12345678000195", cte.Homologacao, uf.RS, tipos.DH("2026-11-14T15:12:00-03:00")
	}
	k, cnpj, amb, estado, quando := comum()
	carta, errCarta := cte.NovaCartaCorrecao(cte.DadosCartaCorrecao{Chave: k, CNPJ: cnpj, Ambiente: amb, UF: estado, DataHora: quando,
		Correcoes: []cte.Correcao{{GrupoAlterado: "compl", CampoAlterado: "xObs", ValorAlterado: "Entregar na doca 2"}}})
	cancelamento, errCanc := cte.NovoCancelamento(cte.DadosCancelamento{Chave: k, CNPJ: cnpj, Ambiente: amb, UF: estado, DataHora: quando,
		Protocolo: "143260000606592", Justificativa: "Teste de cancelamento do comprovante"})
	local := cte.LocalEntrega{Hash: cte.HashEntrega(k, []byte("foto")), DataHoraHash: quando}
	entrega, errEntrega := cte.NovoComprovanteEntrega(cte.DadosComprovanteEntrega{Chave: k, CNPJ: cnpj, Ambiente: amb, UF: estado,
		DataHora: quando, Protocolo: "143260000606592", Entrega: quando, Documento: "123456789", Nome: "Recebedor de Teste", Local: local})
	insucesso, errInsucesso := cte.NovoInsucessoEntrega(cte.DadosInsucessoEntrega{Chave: k, CNPJ: cnpj, Ambiente: amb, UF: estado,
		DataHora: quando, Protocolo: "143260000606592", Tentativa: quando, Numero: 2, Motivo: cte.MotivoRecusaDoRecebedor, Local: local})
	casos := []struct {
		nome     string
		proc     []byte
		esperado []string
	}{
		{"carta", procDoEvento(t, carta, errCarta), []string{"CORRE", "compl", "xObs", "Entregar na doca 2", "CONDI"}},
		{"cancelamento", procDoEvento(t, cancelamento, errCanc), []string{"CANCELAMENTO", "Teste de cancelamento do comprovante"}},
		{"entrega", procDoEvento(t, entrega, errEntrega), []string{"Recebedor de Teste", "123456789", local.Hash}},
		{"insucesso", procDoEvento(t, insucesso, errInsucesso), []string{"INSUCESSO NA ENTREGA", "Recusa do recebedor", "002"}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			pdf, err := danfe.GerarEventoCTe(c.proc, danfe.Opcoes{})
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.HasPrefix(pdf, []byte("%PDF")) {
				t.Fatal("não é PDF")
			}
			for _, texto := range append(c.esperado, "COMPROVANTE DE EVENTO DO CT-e", "143260000606593", "4326 0312 3456 7800 0195 5700 1000 0009 8711 2233 4411") {
				if !bytes.Contains(pdf, []byte(texto)) {
					t.Errorf("o comprovante não traz %q", texto)
				}
			}
		})
	}
}

// Sem o retorno da SEFAZ, o comprovante diz que o evento não tem protocolo, em vez de inventar um.
func TestComprovanteDeEventoSemRetorno(t *testing.T) {
	e, err := cte.NovoCancelamento(cte.DadosCancelamento{Chave: chaveDoEvento, CNPJ: "12345678000195", Ambiente: cte.Homologacao,
		UF: uf.RS, DataHora: tipos.DH("2026-11-14T15:12:00-03:00"), Protocolo: "143260000606592", Justificativa: "Teste sem retorno da SEFAZ"})
	if err != nil {
		t.Fatal(err)
	}
	dados, err := e.XML()
	if err != nil {
		t.Fatal(err)
	}
	pdf, err := danfe.GerarEventoCTe(dados, danfe.Opcoes{})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(pdf, []byte("EVENTO SEM PROTOCOLO DE REGISTRO")) {
		t.Fatal("o comprovante sem retorno não avisa")
	}
}

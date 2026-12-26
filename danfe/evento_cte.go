package danfe

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"

	"github.com/sisgt-sistemas/gonfe/chave"
	"github.com/sisgt-sistemas/gonfe/cte"
	"github.com/sisgt-sistemas/gonfe/internal/pdf"
	"github.com/sisgt-sistemas/gonfe/tipos"
)

// RetornoEventoCTe é o que o comprovante mostra do retorno da SEFAZ ao evento.
type RetornoEventoCTe struct {
	CStat       int            `xml:"infEvento>cStat"`
	XMotivo     string         `xml:"infEvento>xMotivo"`
	NProt       string         `xml:"infEvento>nProt"`
	DhRegEvento tipos.DataHora `xml:"infEvento>dhRegEvento"`
}

// GerarEventoCTe produz o comprovante de um evento do CT-e a partir do procEventoCTe (o evento com o retorno da
// SEFAZ). O manual do CT-e não define leiaute impresso para os eventos: o comprovante mostra o que o XML registra, o
// evento, o conhecimento e o protocolo, e o detalhe de cada tipo.
func GerarEventoCTe(procEvento []byte, opc Opcoes) ([]byte, error) {
	e, err := cte.LerEvento(procEvento)
	if err != nil {
		return nil, fmt.Errorf("evento: %w", err)
	}
	var ret *RetornoEventoCTe
	if inicio := strings.Index(string(procEvento), "<retEventoCTe"); inicio >= 0 {
		var r RetornoEventoCTe
		if err := xml.Unmarshal(procEvento[inicio:], &r); err != nil {
			return nil, fmt.Errorf("evento: retorno da SEFAZ: %w", err)
		}
		ret = &r
	}
	return EventoCTe(e, ret, opc)
}

// nomesDeEvento são os títulos do comprovante, com os acentos que o descEvento do XML não leva.
var nomesDeEvento = map[cte.TipoEvento]string{
	cte.EventoCartaCorrecao:                  "CARTA DE CORREÇÃO ELETRÔNICA",
	cte.EventoCancelamento:                   "CANCELAMENTO",
	cte.EventoPrestacaoDesacordo:             "PRESTAÇÃO DO SERVIÇO EM DESACORDO",
	cte.EventoComprovanteEntrega:             "COMPROVANTE DE ENTREGA",
	cte.EventoCancelamentoComprovanteEntrega: "CANCELAMENTO DO COMPROVANTE DE ENTREGA",
	cte.EventoInsucessoEntrega:               "INSUCESSO NA ENTREGA",
	cte.EventoCancelamentoInsucessoEntrega:   "CANCELAMENTO DO INSUCESSO NA ENTREGA",
}

var motivosDeInsucesso = map[cte.MotivoInsucesso]string{
	cte.MotivoRecebedorNaoEncontrado: "1 - Recebedor não encontrado",
	cte.MotivoRecusaDoRecebedor:      "2 - Recusa do recebedor",
	cte.MotivoEnderecoInexistente:    "3 - Endereço inexistente",
	cte.MotivoOutros:                 "4 - Outros",
}

// EventoCTe desenha o comprovante do evento numa folha A4 retrato.
func EventoCTe(e *cte.Evento, ret *RetornoEventoCTe, opc Opcoes) ([]byte, error) {
	if e == nil {
		return nil, fmt.Errorf("evento: ausente")
	}
	documento := pdf.Novo()
	pg := documento.NovaPaginaA4()
	m := medidasDe(pg)
	inf := &e.InfEvento
	y := m.margem

	nome := nomesDeEvento[inf.TpEvento]
	if nome == "" {
		nome = strings.ToUpper(inf.TpEvento.Descricao())
	}
	pg.Retangulo(m.margem, y, m.util, 14, 0.1)
	pg.TextoCentralizado(m.margem, m.util, y+2.5, "COMPROVANTE DE EVENTO DO CT-e", titulo)
	pg.TextoCentralizado(m.margem, m.util, y+8.5, nome, valorForte)
	y += 14
	if inf.TpAmb == cte.Homologacao || opc.Homologacao {
		y = cabecalhoDeSecao(pg, m, y, "EMITIDO EM AMBIENTE DE HOMOLOGAÇÃO – SEM VALOR FISCAL")
	}
	y += m.respiro

	// O conhecimento: a chave em código de barras, e o modelo, a série e o número que ela leva.
	y = cabecalhoDeSecao(pg, m, y, "CONHECIMENTO DE TRANSPORTE")
	if err := pg.CodigoDeBarras(m.margem+1, y+1, m.util*0.55-2, 12, inf.ChCTe); err != nil {
		return nil, fmt.Errorf("evento: código de barras da chave: %w", err)
	}
	pg.Retangulo(m.margem, y, m.util*0.55, 14, 0.1)
	caixa(pg, m.margem+m.util*0.55, y, m.util*0.45, 7, "CHAVE DE ACESSO", chave.Formatar(inf.ChCTe), valor)
	partes, _ := chave.Parse(inf.ChCTe)
	caixa(pg, m.margem+m.util*0.55, y+7, m.util*0.15, 7, "MODELO", strconv.Itoa(partes.Modelo), valor)
	caixa(pg, m.margem+m.util*0.70, y+7, m.util*0.12, 7, "SÉRIE", fmt.Sprintf("%03d", partes.Serie), valor)
	caixa(pg, m.margem+m.util*0.82, y+7, m.util*0.18, 7, "NÚMERO", fmt.Sprintf("%09d", partes.Numero), valor)
	y += 14 + m.respiro

	// O evento e o registro na SEFAZ.
	y = cabecalhoDeSecao(pg, m, y, "EVENTO")
	caixa(pg, m.margem, y, m.util*0.3, m.campo, "AUTOR (CNPJ/CPF)", formatarDocumento(inf.CNPJ, inf.CPF), valor)
	caixa(pg, m.margem+m.util*0.3, y, m.util*0.15, m.campo, "TIPO", string(inf.TpEvento), valor)
	caixa(pg, m.margem+m.util*0.45, y, m.util*0.1, m.campo, "SEQUÊNCIA", strconv.Itoa(inf.NSeqEvento), valor)
	caixa(pg, m.margem+m.util*0.55, y, m.util*0.12, m.campo, "ÓRGÃO", strconv.Itoa(inf.COrgao), valor)
	caixa(pg, m.margem+m.util*0.67, y, m.util*0.33, m.campo, "DATA E HORA DO EVENTO", dataHora(inf.DhEvento), valor)
	y += m.campo
	protocolo, registro, situacao := "EVENTO SEM PROTOCOLO DE REGISTRO", "", ""
	if ret != nil {
		if ret.NProt != "" {
			protocolo = ret.NProt
		}
		registro = dataHora(ret.DhRegEvento)
		situacao = fmt.Sprintf("%d - %s", ret.CStat, ret.XMotivo)
	}
	caixa(pg, m.margem, y, m.util*0.3, m.campo, "PROTOCOLO DE REGISTRO", protocolo, valorForte)
	caixa(pg, m.margem+m.util*0.3, y, m.util*0.25, m.campo, "REGISTRADO EM", registro, valor)
	caixa(pg, m.margem+m.util*0.55, y, m.util*0.45, m.campo, "SITUAÇÃO NA SEFAZ", situacao, valor)
	y += m.campo + m.respiro

	y = desenharDetalheDoEvento(pg, m, &inf.DetEvento, y)
	if err := cabeNaFolha(y, m); err != nil {
		return nil, fmt.Errorf("evento: %w", err)
	}
	return documento.Bytes()
}

// desenharDetalheDoEvento desenha o que o evento diz, pelo tipo.
func desenharDetalheDoEvento(pg *pdf.Pagina, m medidas, det *cte.DetEvento, y float64) float64 {
	switch {
	case det.EvCancelamento != nil:
		c := det.EvCancelamento
		y = cabecalhoDeSecao(pg, m, y, "CANCELAMENTO")
		caixa(pg, m.margem, y, m.util, m.campo, "PROTOCOLO DE AUTORIZAÇÃO DO CT-e", c.NProt, valor)
		y += m.campo
		return quadroDeTexto(pg, m.margem, y, m.util, 12, "JUSTIFICATIVA", c.XJust, 6)
	case det.EvCartaCorrecao != nil:
		c := det.EvCartaCorrecao
		y = cabecalhoDeSecao(pg, m, y, "CORREÇÕES")
		larguras := []float64{0.18, 0.18, 0.54, 0.10}
		titulos := []string{"GRUPO", "CAMPO", "VALOR CORRIGIDO", "ITEM"}
		x := m.margem
		for i, t := range titulos {
			caixa(pg, x, y, m.util*larguras[i], m.campo*0.7, "", t, rotulo)
			x += m.util * larguras[i]
		}
		y += m.campo * 0.7
		for _, correcao := range c.InfCorrecao {
			item := ""
			if correcao.NroItemAlterado > 0 {
				item = strconv.Itoa(correcao.NroItemAlterado)
			}
			x = m.margem
			for i, v := range []string{correcao.GrupoAlterado, correcao.CampoAlterado, correcao.ValorAlterado, item} {
				caixa(pg, x, y, m.util*larguras[i], m.campo*0.8, "", v, valor)
				x += m.util * larguras[i]
			}
			y += m.campo * 0.8
		}
		y += m.respiro
		return quadroDeTexto(pg, m.margem, y, m.util, 12, "CONDIÇÃO DE USO", c.XCondUso, 8)
	case det.EvComprovanteEntrega != nil:
		c := det.EvComprovanteEntrega
		y = cabecalhoDeSecao(pg, m, y, "ENTREGA")
		caixa(pg, m.margem, y, m.util*0.3, m.campo, "ENTREGUE EM", dataHora(c.DhEntrega), valor)
		caixa(pg, m.margem+m.util*0.3, y, m.util*0.5, m.campo, "RECEBIDO POR", c.XNome, valor)
		caixa(pg, m.margem+m.util*0.8, y, m.util*0.2, m.campo, "DOCUMENTO", c.NDoc, valor)
		y += m.campo
		y = desenharLocalDaEntrega(pg, m, c.Latitude, c.Longitude, c.HashEntrega, c.DhHashEntrega, y)
		return desenharNFeDaEntrega(pg, m, c.InfEntrega, y)
	case det.EvInsucessoEntrega != nil:
		c := det.EvInsucessoEntrega
		y = cabecalhoDeSecao(pg, m, y, "TENTATIVA DE ENTREGA")
		caixa(pg, m.margem, y, m.util*0.3, m.campo, "TENTATIVA EM", dataHora(c.DhTentativaEntrega), valor)
		caixa(pg, m.margem+m.util*0.3, y, m.util*0.15, m.campo, "Nº DA TENTATIVA", c.NTentativa, valor)
		caixa(pg, m.margem+m.util*0.45, y, m.util*0.55, m.campo, "MOTIVO", motivosDeInsucesso[c.TpMotivo], valor)
		y += m.campo
		if c.XJustMotivo != "" {
			y = quadroDeTexto(pg, m.margem, y, m.util, 10, "JUSTIFICATIVA DO MOTIVO", c.XJustMotivo, 5)
		}
		y = desenharLocalDaEntrega(pg, m, c.Latitude, c.Longitude, c.HashTentativaEntrega, c.DhHashTentativaEntrega, y)
		return desenharNFeDaEntrega(pg, m, c.InfEntrega, y)
	case det.EvCancelamentoComprovanteEntrega != nil:
		c := det.EvCancelamentoComprovanteEntrega
		y = cabecalhoDeSecao(pg, m, y, "EVENTO CANCELADO")
		caixa(pg, m.margem, y, m.util*0.5, m.campo, "PROTOCOLO DE AUTORIZAÇÃO DO CT-e", c.NProt, valor)
		caixa(pg, m.margem+m.util*0.5, y, m.util*0.5, m.campo, "PROTOCOLO DO COMPROVANTE CANCELADO", c.NProtCE, valor)
		return y + m.campo
	case det.EvCancelamentoInsucessoEntrega != nil:
		c := det.EvCancelamentoInsucessoEntrega
		y = cabecalhoDeSecao(pg, m, y, "EVENTO CANCELADO")
		caixa(pg, m.margem, y, m.util*0.5, m.campo, "PROTOCOLO DE AUTORIZAÇÃO DO CT-e", c.NProt, valor)
		caixa(pg, m.margem+m.util*0.5, y, m.util*0.5, m.campo, "PROTOCOLO DO INSUCESSO CANCELADO", c.NProtIE, valor)
		return y + m.campo
	case det.EvDesacordo != nil:
		y = cabecalhoDeSecao(pg, m, y, "PRESTAÇÃO EM DESACORDO")
		return quadroDeTexto(pg, m.margem, y, m.util, 12, "OBSERVAÇÕES DO TOMADOR", det.EvDesacordo.XObs, 6)
	}
	return y
}

func desenharLocalDaEntrega(pg *pdf.Pagina, m medidas, latitude, longitude, hash string, quando tipos.DataHora, y float64) float64 {
	local := ""
	if latitude != "" {
		local = latitude + ", " + longitude
	}
	caixa(pg, m.margem, y, m.util*0.3, m.campo, "LOCAL (LATITUDE, LONGITUDE)", local, valor)
	caixa(pg, m.margem+m.util*0.3, y, m.util*0.45, m.campo, "HASH DA IMAGEM (SHA-1, BASE64)", hash, valor)
	caixa(pg, m.margem+m.util*0.75, y, m.util*0.25, m.campo, "HASH GERADO EM", dataHora(quando), valor)
	return y + m.campo
}

func desenharNFeDaEntrega(pg *pdf.Pagina, m medidas, nfe []cte.EntregaNFe, y float64) float64 {
	if len(nfe) == 0 {
		return y
	}
	y += m.respiro
	y = cabecalhoDeSecao(pg, m, y, "NF-e DA ENTREGA")
	for i := 0; i < len(nfe); i += 2 {
		caixa(pg, m.margem, y, m.util*0.5, m.campo*0.8, "", chave.Formatar(nfe[i].ChNFe), valor)
		if i+1 < len(nfe) {
			caixa(pg, m.margem+m.util*0.5, y, m.util*0.5, m.campo*0.8, "", chave.Formatar(nfe[i+1].ChNFe), valor)
		}
		y += m.campo * 0.8
	}
	return y
}

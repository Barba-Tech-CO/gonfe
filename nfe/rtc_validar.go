package nfe

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/Barba-Tech-CO/gonfe/chave"
	"github.com/Barba-Tech-CO/gonfe/tipos"
)

// Os limites dos grupos da reforma tributária.
const (
	// MaxDFeReferenciado é quantos DFeReferenciado o item leva: o esquema aceita 99, mas mais de um é só da nota de débito
	// de perda em estoque (regra VC01-60), que o pacote ainda não monta.
	MaxDFeReferenciado = 1
	// MaxPagAntecipado é o maxOccurs de gRefNFe no gPagAntecipado do item.
	MaxPagAntecipado = 99
)

var (
	padraoCST        = regexp.MustCompile(`^[0-9]{3}$`)
	padraoSeis       = regexp.MustCompile(`^[0-9]{6}$`)
	padraoCredPres   = regexp.MustCompile(`^[0-9]{2}$`)
	padraoCompetApur = regexp.MustCompile(`^20(2[5-9]|[3-9][0-9])-(0[1-9]|1[0-2])$`) // TCompetApur, a partir de 2025-01
	padraoSuframa    = regexp.MustCompile(`^[0-9]{8,9}$`)
	// maxAliquotaRTC é o maior valor do TDec_0302_04RTC, e maxValorRTC, o do TDec1302RTC.
	maxAliquotaRTC = tipos.D("999.9999")
	maxValorRTC    = tipos.D("9999999999999.99")
)

// umDe confere um campo opcional contra a lista do leiaute.
func umDe[T ~string](campo string, v T, aceitos ...T) Erros {
	if v == "" {
		return nil
	}
	for _, a := range aceitos {
		if v == a {
			return nil
		}
	}
	return Erros{erro(campo, "%q fora do leiaute; use um de %q", v, aceitos)}
}

func noPadrao(campo, v string, padrao *regexp.Regexp, pede string) Erros {
	if padrao.MatchString(v) {
		return nil
	}
	return Erros{erro(campo, "%q; o leiaute pede %s", v, pede)}
}

func chaveValida(campo, ch string) Erros {
	if err := chave.Validar(ch); err != nil {
		return Erros{erro(campo, "%v", err)}
	}
	return nil
}

// validarRTC confere os grupos da reforma tributária fora dos itens: ide e emit.
func (n *NFe) validarRTC() Erros {
	var e Erros
	ide, emit := &n.InfNFe.Ide, &n.InfNFe.Emit
	if ide.CMunFGIBS != 0 && !ehCodigoMunicipio(ide.CMunFGIBS) {
		e = append(e, erro("ide.cMunFGIBS", "código de município %d inválido", ide.CMunFGIBS))
	}
	if ide.CIndOp != "" {
		e = append(e, noPadrao("ide.cIndOp", ide.CIndOp, padraoSeis, "seis dígitos")...)
	}
	if g := ide.GCompraGov; g != nil {
		if g.TpEnteGov == "" || g.TpOperGov == "" {
			e = append(e, erro("ide.gCompraGov", "tpEnteGov e tpOperGov são obrigatórios"))
		}
		e = append(e, umDe("ide.gCompraGov.tpEnteGov", g.TpEnteGov, "1", "2", "3", "4", "5", "6")...)
		e = append(e, umDe("ide.gCompraGov.tpOperGov", g.TpOperGov, "1", "2", "3", "4")...)
		e = append(e, faixa("ide.gCompraGov.pRedutor", g.PRedutor, maxAliquotaRTC)...)
		if len(g.RefDFeAnt) > 99 {
			e = append(e, erro("ide.gCompraGov.refDFeAnt", "%d documentos; o leiaute aceita até 99", len(g.RefDFeAnt)))
		}
		for i, ch := range g.RefDFeAnt {
			e = append(e, chaveValida(fmt.Sprintf("ide.gCompraGov.refDFeAnt[%d]", i), ch)...)
		}
	}
	if emit.ISUFEmit != "" {
		e = append(e, noPadrao("emit.ISUFEmit", emit.ISUFEmit, padraoSuframa, "oito ou nove dígitos")...)
	}

	const campo = "emit.tpRegimeIBSCBS"
	r := emit.TpRegimeIBSCBS
	e = append(e, umDe(campo, r, SimplesComRegimeRegular, PendenteSimples, PendenteSimplesExcesso, PendenteSimplesRegular)...)
	switch r {
	case SimplesComRegimeRegular:
		if !emit.noSimples() {
			e = append(e, erro(campo, "o regime 1 é do Simples Nacional (CRT 1 ou 2), e o CRT é %q", emit.CRT))
		}
	case PendenteSimples, PendenteSimplesExcesso, PendenteSimplesRegular:
		if emit.CRT != RegimeNormal {
			e = append(e, erro(campo, "a opção pendente pelo Simples é do regime normal (CRT 3), e o CRT é %q", emit.CRT))
		}
	}
	return e
}

func (emit *Emit) noSimples() bool {
	return emit.CRT == SimplesNacional || emit.CRT == SimplesNacionalExcesso
}

// validarItemRTC confere os grupos da reforma tributária de um item.
func (n *NFe) validarItemRTC(campo string, det *Det) Erros {
	var e Erros
	e = append(e, n.validarBemUsado(campo, det)...)
	e = append(e, validarIdentProd(campo+".prod.identProd", &det.Prod)...)
	e = append(e, umDe(campo+".prod.cAtivSN", det.Prod.CAtivSN,
		AtivSNRevenda, AtivSNDemaisBens, AtivSNIndustriaZFM, AtivSNDemaisBensZFM, AtivSNOutras)...)
	e = append(e, umDe(campo+".prod.tpCredPresIBSZFM", det.Prod.TpCredPresIBSZFM, "0", "1", "2", "3", "4")...)

	if det.VItem != nil {
		e = append(e, faixa(campo+".vItem", *det.VItem, maxValorRTC)...)
	}
	e = append(e, n.validarDFeReferenciado(campo, det)...)
	if det.GPagAntecipado != nil {
		e = append(e, n.validarPagAntecipado(campo+".gPagAntecipado", det.GPagAntecipado)...)
	}
	e = append(e, validarIS(campo+".imposto.IS", det.Imposto.IS)...)
	if det.Imposto.IBSCBS != nil {
		e = append(e, n.validarIBSCBS(campo+".imposto.IBSCBS", det.Imposto.IBSCBS)...)
	}
	e = append(e, n.validarRegimeDoItem(campo, det)...)
	return e
}

// validarDFeReferenciado confere os documentos que o item aponta (grupo VC da NT 2025.002).
func (n *NFe) validarDFeReferenciado(campo string, det *Det) Erros {
	var e Erros
	ide := &n.InfNFe.Ide
	vendaComum := ide.TpNF == Saida && ide.FinNFe != FinalidadeComplementar && ide.FinNFe != FinalidadeDevolucao
	if len(det.DFeReferenciado) > 0 && (ide.Mod == ModeloNFCe || ide.TpImp == SimplificadoTipo2) {
		e = append(e, erro(campo+".DFeReferenciado", "a NFC-e e a NF-e com DANFE Simplificado Tipo 2 não referenciam documento (rejeição 708)"))
	}
	if len(det.DFeReferenciado) > 0 && len(ide.NFref) > 0 {
		e = append(e, erro(campo+".DFeReferenciado", "a nota referencia documento no ide.NFref e no item; use um só (rejeição 1010)"))
	}
	if g := det.Imposto.IBSCBS; g != nil && g.GEstornoCred != nil && len(det.DFeReferenciado) == 0 {
		e = append(e, erro(campo+".DFeReferenciado", "o estorno de crédito referencia o documento de origem (rejeição 1038)"))
	}
	if len(det.DFeReferenciado) > MaxDFeReferenciado {
		e = append(e, erro(campo+".DFeReferenciado", "%d documentos; mais de um só na nota de débito de perda em estoque (rejeição 1326)", len(det.DFeReferenciado)))
	}
	for i, ref := range det.DFeReferenciado {
		sub := fmt.Sprintf("%s.DFeReferenciado[%d]", campo, i)
		e = append(e, chaveValida(sub+".chaveAcesso", ref.ChaveAcesso)...)
		if ref.NItem < 0 || ref.NItem > 990 {
			e = append(e, erro(sub+".nItem", "item %d; o leiaute aceita de 1 a 990", ref.NItem))
		}
		if n.ehAPropriaChave(ref.ChaveAcesso) {
			e = append(e, erro(sub+".chaveAcesso", "a chave é a da própria nota (rejeição 1328)"))
		}
		if m := modeloDaChave(ref.ChaveAcesso); vendaComum && (m == 65 || m == 59) {
			e = append(e, erro(sub+".chaveAcesso", "a saída não referencia NFC-e nem CF-e, a não ser na nota complementar e na devolução (rejeição 679)"))
		}
		if ref.IndRefPerda != "" {
			e = append(e, erro(sub+".indRefPerda", "o campo é da nota de débito de perda em estoque (rejeição 1331)"))
		}
	}
	return e
}

// validarPagAntecipado confere as notas de antecipação de pagamento do item (regras VD01-10 e VD03-05 a VD03-30).
func (n *NFe) validarPagAntecipado(campo string, p *PagAntecipado) Erros {
	var e Erros
	if n.InfNFe.Ide.Mod == ModeloNFCe {
		e = append(e, erro(campo, "não vale na NFC-e (rejeição 1146)"))
	}
	if len(p.GRefNFe) == 0 || len(p.GRefNFe) > MaxPagAntecipado {
		e = append(e, erro(campo+".gRefNFe", "%d notas; o leiaute aceita de 1 a %d", len(p.GRefNFe), MaxPagAntecipado))
	}
	vistas := map[string]bool{}
	for i, ref := range p.GRefNFe {
		sub := fmt.Sprintf("%s.gRefNFe[%d].refNFe", campo, i)
		if inv := chaveValida(sub, ref.RefNFe); inv != nil {
			e = append(e, inv...)
			continue
		}
		if modeloDaChave(ref.RefNFe) != 55 {
			e = append(e, erro(sub, "a nota de antecipação é do modelo 55 (rejeição 1341)"))
		}
		if n.ehAPropriaChave(ref.RefNFe) {
			e = append(e, erro(sub, "a chave é a da própria nota (rejeição 1342)"))
		}
		ch := chave.Limpar(ref.RefNFe)
		if vistas[ch] {
			e = append(e, erro(sub, "a chave se repete no item (rejeição 1339)"))
		}
		vistas[ch] = true
	}
	return e
}

func (n *NFe) ehAPropriaChave(ch string) bool {
	return ch != "" && chave.Limpar(ch) == strings.TrimPrefix(n.InfNFe.Id, "NFe")
}

// modeloDaChave é o modelo do documento da chave, ou zero quando a chave é inválida.
func modeloDaChave(ch string) int {
	c, err := chave.Parse(ch)
	if err != nil {
		return 0
	}
	return c.Modelo
}

// validarBemUsado confere o bem móvel usado: I17c-10, VC02-10, UB16a-10 a UB16c-10 e UB122-40 da NT 2025.002, e a
// identificação do produto que o campo LC02 exige com o crédito presumido 04.
func (n *NFe) validarBemUsado(campo string, det *Det) Erros {
	var e Erros
	ind := det.Prod.IndBemMovelUsado
	campoInd := campo + ".prod.indBemMovelUsado"
	e = append(e, umDe(campoInd, ind, BemMovelUsado, BemDeCapitalUsado, RevendaBemDeCapital)...)
	if ind != "" && n.InfNFe.Ide.Mod == ModeloNFCe {
		e = append(e, erro(campoInd, "não vale na NFC-e (rejeição 1306)"))
	}
	if ind != "" && n.InfNFe.Ide.TpNF == Saida && len(det.DFeReferenciado) == 0 {
		e = append(e, erro(campo+".DFeReferenciado", "a saída de bem móvel usado referencia a nota da compra (rejeição 1038)"))
	}

	g := det.Imposto.IBSCBS
	if g == nil {
		return e
	}
	if c := g.GCredPresOper; c != nil && c.CCredPres == CredPresBemMovelUsado {
		if ind != BemMovelUsado {
			e = append(e, erro(campoInd, "o crédito presumido 04 exige o indicador 1 (rejeição 1323)"))
		}
		if det.Prod.IdentProd == nil || det.Prod.IdentProd.TpIdentProd == "" {
			e = append(e, erro(campo+".prod.identProd.tpIdentProd", "o crédito presumido 04 exige a identificação do produto"))
		}
		if c.XDecPag == "" {
			e = append(e, erro(campo+".imposto.IBSCBS.gCredPresOper.xDecPag", "o crédito presumido 04 exige a declaração de pagamento (rejeição 1325)"))
		}
	}
	if g.GIBSCBS == nil {
		return e
	}
	campoRed := campo + ".imposto.IBSCBS.gIBSCBS.gRedBC"
	red, deCapital := g.GIBSCBS.GRedBC, ind == BemDeCapitalUsado || ind == RevendaBemDeCapital
	switch {
	case red == nil && deCapital:
		e = append(e, erro(campoRed, "o indBemMovelUsado %s exige a redução da base", ind))
	case red != nil && !deCapital:
		e = append(e, erro(campoRed, "a redução da base só vale com indBemMovelUsado 2 ou 3"))
	case red != nil && red.VRedBCIBS == nil && red.VRedBCCBS == nil:
		e = append(e, erro(campoRed, "informe ao menos um dos valores"))
	}
	if red != nil {
		e = append(e, reducaoNaBase(campoRed+".vRedBCIBS", red.VRedBCIBS, g.GIBSCBS.VBC)...)
		e = append(e, reducaoNaBase(campoRed+".vRedBCCBS", red.VRedBCCBS, g.GIBSCBS.VBC)...)
	}
	return e
}

func reducaoNaBase(campo string, v *tipos.Decimal, base tipos.Decimal) Erros {
	if v != nil && (v.Negativo() || v.Comparar(base) > 0) {
		return Erros{erro(campo, "redução de %s fora da base de %s", v, base)}
	}
	return nil
}

func validarIdentProd(campo string, prod *Prod) Erros {
	p := prod.IdentProd
	if p == nil {
		return nil
	}
	var e Erros
	e = append(e, umDe(campo+".tpIdentProd", p.TpIdentProd,
		IdentRENAVAM, "02", "03", IdentIMEI, IdentNumeroSerie, "90", IdentOutraForma, IdentSemControle)...)
	e = append(e, umDe(campo+".indAutomotor", p.IndAutomotor, "0", "1")...)
	exigeCodigo := p.TpIdentProd != "" && p.TpIdentProd != IdentOutraForma && p.TpIdentProd != IdentSemControle
	switch tam := len([]rune(p.CIdentProd)); {
	case tam == 0 && exigeCodigo:
		e = append(e, erro(campo+".cIdentProd", "o tipo %s exige o código", p.TpIdentProd))
	case tam == 1 || tam > 50:
		e = append(e, erro(campo+".cIdentProd", "código com %d caracteres; o leiaute aceita de 2 a 50", tam))
	}
	if prod.VeicProd != nil || prod.Med != nil || len(prod.Arma) > 0 || prod.Comb != nil || prod.NRECOPI != "" {
		e = append(e, erro(campo, "não convive com veicProd, med, arma, comb nem nRECOPI no mesmo item"))
	}
	return e
}

// validarRegimeDoItem confere o grupo do IBS e da CBS contra o regime do emitente (NT 2026.005, itens 2.2 a 2.4).
func (n *NFe) validarRegimeDoItem(campo string, det *Det) Erros {
	var e Erros
	emit, g := &n.InfNFe.Emit, det.Imposto.IBSCBS
	regular := emit.TpRegimeIBSCBS == SimplesComRegimeRegular || emit.TpRegimeIBSCBS == PendenteSimplesRegular
	pendente := emit.CRT == RegimeNormal && emit.TpRegimeIBSCBS != ""
	campoAtiv, campoG := campo+".prod.cAtivSN", campo+".imposto.IBSCBS"

	if det.Prod.CAtivSN != "" && (emit.CRT == MEI || emit.CRT == RegimeNormal && emit.TpRegimeIBSCBS == "") {
		e = append(e, erro(campoAtiv, "o código de atividade é do Simples Nacional ou de quem tem opção pendente por ele"))
	}
	if g == nil {
		return e
	}
	if det.Prod.CAtivSN == "" && (emit.noSimples() || pendente) {
		e = append(e, erro(campoAtiv, "o Simples Nacional e quem tem opção pendente por ele informam o código de atividade em cada item"))
	}
	if n.InfNFe.Ide.FinNFe == FinalidadeDevolucao {
		return e // o grupo é espelho da nota do fornecedor, e não do regime de quem devolve
	}
	switch {
	case emit.CRT == MEI:
		return append(e, erro(campoG, "o MEI não informa IBS e CBS"))
	case regular && g.GTribSN != nil:
		e = append(e, erro(campoG+".gTribSN", "quem optou pelo regime regular informa o gIBSCBS, não o gTribSN"))
	case emit.CRT == SimplesNacional && !regular && g.GIBSCBS != nil:
		e = append(e, erro(campoG+".gIBSCBS", "o Simples Nacional sem o regime regular informa o gTribSN, não o gIBSCBS"))
	case emit.CRT == RegimeNormal && emit.TpRegimeIBSCBS == "" && g.GTribSN != nil:
		e = append(e, erro(campoG+".gTribSN", "o grupo é do Simples Nacional, e o CRT é 3"))
	}
	return e
}

func validarIS(campo string, g *IS) Erros {
	if g == nil {
		return nil
	}
	var e Erros
	e = append(e, noPadrao(campo+".CSTIS", g.CSTIS, padraoCST, "três dígitos")...)
	e = append(e, noPadrao(campo+".cClassTribIS", g.CClassTribIS, padraoSeis, "seis dígitos")...)
	tem := g.VBCIS != nil && g.PIS != nil && g.VIS != nil
	if !tem && (g.VBCIS != nil || g.PIS != nil || g.VIS != nil || g.AdRemIS != nil || g.UTrib != "" || g.QTrib != nil) {
		e = append(e, erro(campo, "vBCIS, pIS e vIS vão juntos"))
	}
	if (g.UTrib == "") != (g.QTrib == nil) {
		e = append(e, erro(campo, "uTrib e qTrib vão juntos"))
	}
	if utf8.RuneCountInString(g.UTrib) > 6 {
		e = append(e, erro(campo+".uTrib", "%q; o leiaute aceita até seis caracteres", g.UTrib))
	}
	if g.QTrib != nil && g.QTrib.EhZero() {
		e = append(e, erro(campo+".qTrib", "a quantidade precisa ser maior que zero"))
	}
	for _, c := range []struct {
		nome   string
		v      *tipos.Decimal
		maximo tipos.Decimal
	}{{"vBCIS", g.VBCIS, maxValorRTC}, {"pIS", g.PIS, maxAliquotaRTC}, {"adRemIS", g.AdRemIS, maxAliquotaRTC},
		{"qTrib", g.QTrib, tipos.D("99999999999.9999")}, {"vIS", g.VIS, maxValorRTC}} {
		if c.v != nil {
			e = append(e, faixa(campo+"."+c.nome, *c.v, c.maximo)...)
		}
	}
	return e
}

// validarIBSCBS confere o grupo contra o esquema e a coerência dos valores: o vIBS é a soma do IBS da UF e do
// município, menos o crédito presumido que se abate.
func (n *NFe) validarIBSCBS(campo string, g *IBSCBS) Erros {
	var e Erros
	e = append(e, noPadrao(campo+".CST", g.CST, padraoCST, "três dígitos")...)
	e = append(e, noPadrao(campo+".cClassTrib", g.CClassTrib, padraoSeis, "seis dígitos")...)
	e = append(e, umDe(campo+".indDoacao", g.IndDoacao, "1")...)

	grupos := 0
	for _, tem := range []bool{g.GIBSCBS != nil, g.GTransfCred != nil, g.GAjusteCompet != nil} {
		if tem {
			grupos++
		}
	}
	if grupos > 1 {
		e = append(e, erro(campo, "informe só um entre gIBSCBS, gTransfCred e gAjusteCompet"))
	}
	if g.GCredPresOper != nil && g.GCredPresIBSZFM != nil {
		e = append(e, erro(campo, "informe só um entre gCredPresOper e gCredPresIBSZFM"))
	}
	foraDaFaixa := faixasIBSCBS(campo, g)
	e = append(e, foraDaFaixa...)

	competencia := func(nome, v string) {
		e = append(e, noPadrao(campo+"."+nome+".competApur", v, padraoCompetApur, "AAAA-MM a partir de 2025-01")...)
	}
	if t := g.GTransfCred; t != nil {
		competencia("gTransfCred", t.CompetApur)
	}
	if a := g.GAjusteCompet; a != nil {
		competencia("gAjusteCompet", a.CompetApur)
	}
	if z := g.GCredPresIBSZFM; z != nil {
		competencia("gCredPresIBSZFM", z.CompetApur)
		if z.TpCredPresIBSZFM == "" {
			e = append(e, erro(campo+".gCredPresIBSZFM.tpCredPresIBSZFM", "a classificação é obrigatória (0 a 4)"))
		}
		e = append(e, umDe(campo+".gCredPresIBSZFM.tpCredPresIBSZFM", z.TpCredPresIBSZFM, "0", "1", "2", "3", "4")...)
	}
	if c := g.GCredPresOper; c != nil {
		sub := campo + ".gCredPresOper"
		e = append(e, noPadrao(sub+".cCredPres", c.CCredPres, padraoCredPres, "dois dígitos")...)
		e = append(e, umDe(sub+".xDecPag", c.XDecPag, DeclaracaoPagamentoFornecedor)...)
		e = append(e, validarCredPres(sub+".gIBSCredPres", c.GIBSCredPres)...)
		e = append(e, validarCredPres(sub+".gCBSCredPres", c.GCBSCredPres)...)
	}
	if t := g.GIBSCBS; t != nil {
		e = append(e, codigosGIBSCBS(campo+".gIBSCBS", t)...)
		if len(foraDaFaixa) == 0 { // um valor fora da faixa não entra em conta
			e = append(e, n.calculoGIBSCBS(campo+".gIBSCBS", t, creditoAbatido(g.GCredPresOper))...)
		}
	}
	return e
}

// creditoAbatido é o crédito presumido de IBS que o vIBS do item abate (regra UB54a-10): só o dos códigos com
// indDeduzCredPres 1 na tabela do IT 2025.002.
func creditoAbatido(c *CredPresOper) tipos.Decimal {
	if c != nil && c.GIBSCredPres != nil {
		switch c.CCredPres {
		case CredPresBemMovelUsado, "07", "11":
			return valor(c.GIBSCredPres.VCredPres)
		}
	}
	return tipos.NovoDecimal(0, 2)
}

func codigosGIBSCBS(campo string, t *GIBSCBS) Erros {
	var e Erros
	e = append(e, umDe(campo+".gCBS.indTransicao408", t.GCBS.IndTransicao408, "1")...)
	if z := t.GCBS.GALCZFMCBS; z != nil {
		if z.TpALCZFMCBS == "" {
			e = append(e, erro(campo+".gCBS.gALCZFMCBS.tpALCZFMCBS", "o tipo é obrigatório (1 ou 2)"))
		}
		e = append(e, umDe(campo+".gCBS.gALCZFMCBS.tpALCZFMCBS", z.TpALCZFMCBS, "1", "2")...)
		if t := len(z.NProcSuframa); t != 0 && (t < 8 || t > 12) {
			e = append(e, erro(campo+".gCBS.gALCZFMCBS.nProcSuframa", "processo com %d caracteres; o leiaute aceita de 8 a 12", t))
		}
	}
	if r := t.GTribRegular; r != nil {
		e = append(e, noPadrao(campo+".gTribRegular.CSTReg", r.CSTReg, padraoCST, "três dígitos")...)
		e = append(e, noPadrao(campo+".gTribRegular.cClassTribReg", r.CClassTribReg, padraoSeis, "seis dígitos")...)
	}
	return e
}

// tributo é uma das três parcelas do gIBSCBS, na forma que as regras de cálculo da NT 2025.002 têm em comum.
type tributo struct {
	campo, nomeValor, nomeAliquota string
	aliquota, valor                tipos.Decimal
	reducaoBase                    *tipos.Decimal
	dif                            *Diferimento
	dev                            *DevTributo
	red                            *Reducao
}

// calculoGIBSCBS refaz a conta do IBS da UF, do IBS do município e da CBS com os valores que o chamador informou.
// Os valores já passaram pela faixa do leiaute, e a conta é feita com as casas que o XML leva.
func (n *NFe) calculoGIBSCBS(campo string, t *GIBSCBS, credito tipos.Decimal) Erros {
	var e Erros
	vIBS := t.GIBSUF.VIBSUF.ComCasas(2).Somar(t.GIBSMun.VIBSMun.ComCasas(2)).Subtrair(credito.ComCasas(2))
	if vIBS.Subtrair(t.VIBS.ComCasas(2)).Abs().Comparar(ToleranciaCentavos) > 0 {
		e = append(e, erro(campo+".vIBS", "o vIBS é %s, mas o IBS da UF e do município, menos o crédito presumido que se abate, dá %s", t.VIBS, vIBS))
	}
	redBC := t.GRedBC
	if redBC == nil {
		redBC = &RedBC{}
	}
	uf, mun, cbs := &t.GIBSUF, &t.GIBSMun, &t.GCBS
	for _, p := range []tributo{
		{campo + ".gIBSUF", "vIBSUF", "pIBSUF", uf.PIBSUF, uf.VIBSUF, redBC.VRedBCIBS, uf.GDif, uf.GDevTrib, uf.GRed},
		{campo + ".gIBSMun", "vIBSMun", "pIBSMun", mun.PIBSMun, mun.VIBSMun, redBC.VRedBCIBS, mun.GDif, mun.GDevTrib, mun.GRed},
		{campo + ".gCBS", "vCBS", "pCBS", cbs.PCBS, cbs.VCBS, redBC.VRedBCCBS, cbs.GDif, cbs.GDevTrib, cbs.GRed},
	} {
		e = append(e, n.calculoDoTributo(t.VBC, p)...)
	}
	if uf.GDevTrib != nil {
		e = append(e, erro(campo+".gIBSUF.gDevTrib", "o IBS da UF não tem devolução (rejeição 1111)"))
	}
	if mun.GDevTrib != nil {
		e = append(e, erro(campo+".gIBSMun.gDevTrib", "o IBS do município não tem devolução (rejeição 1112)"))
	}
	if cbs.GDevTrib != nil && n.InfNFe.Ide.Mod == ModeloNFCe {
		e = append(e, erro(campo+".gCBS.gDevTrib", "a devolução da CBS não vale na NFC-e (rejeição 1187)"))
	} else if cbs.GDevTrib != nil && cbs.GDevTrib.PDevTrib == nil {
		e = append(e, erro(campo+".gCBS.gDevTrib.pDevTrib", "o percentual é obrigatório (rejeição 1188)"))
	}
	return e
}

// calculoDoTributo confere a alíquota efetiva (UB28-10, UB47-10 e UB66-10), o diferimento (UB23-10, UB42-10 e UB61-10),
// a devolução (UB63-10) e o valor (UB35-10, UB54-10 e UB67-10). O diferimento e a devolução incidem sobre a base cheia.
func (n *NFe) calculoDoTributo(vBC tipos.Decimal, p tributo) Erros {
	var e Erros
	conferir := func(nome string, informado, calculado tipos.Decimal) {
		if informado.ComCasas(2).Subtrair(calculado).Abs().Comparar(ToleranciaCentavos) > 0 {
			e = append(e, erro(p.campo+"."+nome, "valor informado %s; a base e a alíquota do item dão %s", informado, calculado))
		}
	}
	cem := tipos.D("100")
	aliquota := p.aliquota
	if p.red != nil {
		fator := cem.Subtrair(p.red.PRedAliq.ComCasas(4)) // o que sobra da alíquota, em %
		if g := n.InfNFe.Ide.GCompraGov; g != nil && faixa("", g.PRedutor, maxAliquotaRTC) == nil {
			fator = fator.Multiplicar(cem.Subtrair(g.PRedutor.ComCasas(4))) // oito casas, em % de %
		} else {
			fator = fator.Multiplicar(cem)
		}
		// A alíquota dividida por 10000 desfaz os dois percentuais, e a única conta que arredonda é a última.
		aliquota = tipos.NovoDecimal(aliquota.ComCasas(4).NaoEscalado(), 8).MultiplicarCom(fator, 4)
		if !p.red.PAliqEfet.Igual(aliquota) {
			e = append(e, erro(p.campo+".gRed.pAliqEfet", "alíquota efetiva %s; a %s com as reduções dá %s", p.red.PAliqEfet, p.nomeAliquota, aliquota))
		}
		aliquota = p.red.PAliqEfet
	}
	vBC = vBC.ComCasas(2)
	esperado := vBC.Subtrair(valor(p.reducaoBase).ComCasas(2)).Percentual(aliquota, 2)
	cheio := vBC.Percentual(aliquota, 4)
	if p.dif != nil {
		conferir("gDif.vDif", p.dif.VDif, cheio.Percentual(p.dif.PDif, 2))
		esperado = esperado.Subtrair(p.dif.VDif.ComCasas(2))
	}
	if p.dev != nil {
		if p.dev.PDevTrib != nil {
			conferir("gDevTrib.vDevTrib", p.dev.VDevTrib, cheio.Percentual(*p.dev.PDevTrib, 2))
		}
		esperado = esperado.Subtrair(p.dev.VDevTrib.ComCasas(2))
	}
	if esperado.Negativo() { // diferimento da base cheia sobre a base reduzida; o leiaute não tem valor negativo
		esperado = tipos.NovoDecimal(0, 2)
	}
	conferir(p.nomeValor, p.valor, esperado)
	return e
}

func validarCredPres(campo string, c *CredPres) Erros {
	if c != nil && (c.VCredPres == nil) == (c.VCredPresCondSus == nil) {
		return Erros{erro(campo, "informe exatamente um entre vCredPres e vCredPresCondSus")}
	}
	return nil
}

// faixa confere um decimal da reforma: sem sinal (os tipos RTC não aceitam negativo) e até o máximo do tipo.
func faixa(campo string, v, maximo tipos.Decimal) Erros {
	if v.Negativo() || v.Comparar(maximo) > 0 {
		return Erros{erro(campo, "%s fora do leiaute (de 0 a %s)", v, maximo)}
	}
	return nil
}

// faixasIBSCBS confere a faixa de cada alíquota (TDec_0302_04RTC) e de cada valor (TDec1302RTC) do grupo.
func faixasIBSCBS(campo string, g *IBSCBS) Erros {
	var e Erros
	al := func(nome string, v tipos.Decimal) { e = append(e, faixa(campo+"."+nome, v, maxAliquotaRTC)...) }
	vl := func(nome string, v tipos.Decimal) { e = append(e, faixa(campo+"."+nome, v, maxValorRTC)...) }
	subgrupos := func(prefixo string, dif *Diferimento, dev *DevTributo, red *Reducao) {
		if dif != nil {
			al(prefixo+".gDif.pDif", dif.PDif)
			vl(prefixo+".gDif.vDif", dif.VDif)
		}
		if dev != nil {
			al(prefixo+".gDevTrib.pDevTrib", valor(dev.PDevTrib))
			vl(prefixo+".gDevTrib.vDevTrib", dev.VDevTrib)
		}
		if red != nil {
			al(prefixo+".gRed.pRedAliq", red.PRedAliq)
			al(prefixo+".gRed.pAliqEfet", red.PAliqEfet)
		}
	}
	if t := g.GIBSCBS; t != nil {
		vl("gIBSCBS.vBC", t.VBC)
		if r := t.GRedBC; r != nil {
			vl("gIBSCBS.gRedBC.vRedBCIBS", valor(r.VRedBCIBS))
			vl("gIBSCBS.gRedBC.vRedBCCBS", valor(r.VRedBCCBS))
		}
		al("gIBSCBS.gIBSUF.pIBSUF", t.GIBSUF.PIBSUF)
		subgrupos("gIBSCBS.gIBSUF", t.GIBSUF.GDif, t.GIBSUF.GDevTrib, t.GIBSUF.GRed)
		vl("gIBSCBS.gIBSUF.vIBSUF", t.GIBSUF.VIBSUF)
		al("gIBSCBS.gIBSMun.pIBSMun", t.GIBSMun.PIBSMun)
		subgrupos("gIBSCBS.gIBSMun", t.GIBSMun.GDif, t.GIBSMun.GDevTrib, t.GIBSMun.GRed)
		vl("gIBSCBS.gIBSMun.vIBSMun", t.GIBSMun.VIBSMun)
		vl("gIBSCBS.vIBS", t.VIBS)
		al("gIBSCBS.gCBS.pCBS", t.GCBS.PCBS)
		subgrupos("gIBSCBS.gCBS", t.GCBS.GDif, t.GCBS.GDevTrib, t.GCBS.GRed)
		if z := t.GCBS.GALCZFMCBS; z != nil {
			al("gIBSCBS.gCBS.gALCZFMCBS.pAliqEfetRegCBS", z.PAliqEfetRegCBS)
			vl("gIBSCBS.gCBS.gALCZFMCBS.vTribRegCBS", z.VTribRegCBS)
		}
		vl("gIBSCBS.gCBS.vCBS", t.GCBS.VCBS)
		if r := t.GTribRegular; r != nil {
			al("gIBSCBS.gTribRegular.pAliqEfetRegIBSUF", r.PAliqEfetRegIBSUF)
			vl("gIBSCBS.gTribRegular.vTribRegIBSUF", r.VTribRegIBSUF)
			al("gIBSCBS.gTribRegular.pAliqEfetRegIBSMun", r.PAliqEfetRegIBSMun)
			vl("gIBSCBS.gTribRegular.vTribRegIBSMun", r.VTribRegIBSMun)
			al("gIBSCBS.gTribRegular.pAliqEfetRegCBS", r.PAliqEfetRegCBS)
			vl("gIBSCBS.gTribRegular.vTribRegCBS", r.VTribRegCBS)
		}
		if c := t.GTribCompraGov; c != nil {
			al("gIBSCBS.gTribCompraGov.pAliqIBSUF", c.PAliqIBSUF)
			vl("gIBSCBS.gTribCompraGov.vTribIBSUF", c.VTribIBSUF)
			al("gIBSCBS.gTribCompraGov.pAliqIBSMun", c.PAliqIBSMun)
			vl("gIBSCBS.gTribCompraGov.vTribIBSMun", c.VTribIBSMun)
			al("gIBSCBS.gTribCompraGov.pAliqCBS", c.PAliqCBS)
			vl("gIBSCBS.gTribCompraGov.vTribCBS", c.VTribCBS)
		}
	}
	if est := g.GEstornoCred; est != nil {
		vl("gEstornoCred.vIBSEstCred", est.VIBSEstCred)
		vl("gEstornoCred.vCBSEstCred", est.VCBSEstCred)
	}
	if t := g.GTransfCred; t != nil {
		vl("gTransfCred.vIBS", t.VIBS)
		vl("gTransfCred.vCBS", t.VCBS)
	}
	if a := g.GAjusteCompet; a != nil {
		vl("gAjusteCompet.vIBS", a.VIBS)
		vl("gAjusteCompet.vCBS", a.VCBS)
	}
	if s := g.GTribSN; s != nil {
		if s.GIBSSN != nil {
			al("gTribSN.gIBSSN.pIBSSN", s.GIBSSN.PIBSSN)
			vl("gTribSN.gIBSSN.vIBSSN", s.GIBSSN.VIBSSN)
		}
		al("gTribSN.gCBSSN.pCBSSN", s.GCBSSN.PCBSSN)
		vl("gTribSN.gCBSSN.vCBSSN", s.GCBSSN.VCBSSN)
	}
	if c := g.GCredPresOper; c != nil {
		vl("gCredPresOper.vBCCredPres", c.VBCCredPres)
		credito := func(prefixo string, p *CredPres) {
			if p != nil {
				al(prefixo+".pCredPres", p.PCredPres)
				vl(prefixo+".vCredPres", valor(p.VCredPres))
				vl(prefixo+".vCredPresCondSus", valor(p.VCredPresCondSus))
			}
		}
		credito("gCredPresOper.gIBSCredPres", c.GIBSCredPres)
		credito("gCredPresOper.gCBSCredPres", c.GCBSCredPres)
	}
	if z := g.GCredPresIBSZFM; z != nil {
		vl("gCredPresIBSZFM.vCredPresIBSZFM", z.VCredPresIBSZFM)
	}
	return e
}

// validarTotaisRTC compara os totais da reforma com os calculados a partir dos itens. A presença também conta: o grupo
// que os itens pedem não pode faltar, e o que não pedem não pode sobrar.
func validarTotaisRTC(informado, calculado *Total) Erros {
	var e Erros
	presente := func(campo string, tem, deve bool) bool {
		switch {
		case deve && !tem:
			e = append(e, erro(campo, "os itens exigem o grupo; chame CalcularTotais"))
		case tem && !deve:
			e = append(e, erro(campo, "nenhum item pede o grupo"))
		}
		return tem && deve
	}
	conferir := func(campo string, a, b tipos.Decimal) {
		if a.Subtrair(b).Abs().Comparar(ToleranciaCentavos) > 0 {
			e = append(e, erro(campo, "valor informado %s difere do calculado a partir dos itens, %s", a, b))
		}
	}

	if presente("total.ISTot", informado.ISTot != nil, calculado.ISTot != nil) {
		conferir("total.ISTot.vIS", informado.ISTot.VIS, calculado.ISTot.VIS)
	}
	if informado.VNFTot != nil && calculado.VNFTot == nil {
		e = append(e, erro("total.vNFTot", "o total é a soma do vItem, e nem todo item o tem (rejeição 1094)"))
	} else if informado.VNFTot != nil {
		conferir("total.vNFTot", *informado.VNFTot, *calculado.VNFTot)
	}

	const base = "total.IBSCBSTot"
	a, b := informado.IBSCBSTot, calculado.IBSCBSTot
	if !presente(base, a != nil, b != nil) {
		return e
	}
	conferir(base+".vBCIBSCBS", a.VBCIBSCBS, b.VBCIBSCBS)
	if presente(base+".gIBS", a.GIBS != nil, b.GIBS != nil) {
		conferir(base+".gIBS.gIBSUF.vDif", a.GIBS.GIBSUF.VDif, b.GIBS.GIBSUF.VDif)
		conferir(base+".gIBS.gIBSUF.vDevTrib", a.GIBS.GIBSUF.VDevTrib, b.GIBS.GIBSUF.VDevTrib)
		conferir(base+".gIBS.gIBSUF.vIBSUF", a.GIBS.GIBSUF.VIBSUF, b.GIBS.GIBSUF.VIBSUF)
		conferir(base+".gIBS.gIBSMun.vDif", a.GIBS.GIBSMun.VDif, b.GIBS.GIBSMun.VDif)
		conferir(base+".gIBS.gIBSMun.vDevTrib", a.GIBS.GIBSMun.VDevTrib, b.GIBS.GIBSMun.VDevTrib)
		conferir(base+".gIBS.gIBSMun.vIBSMun", a.GIBS.GIBSMun.VIBSMun, b.GIBS.GIBSMun.VIBSMun)
		conferir(base+".gIBS.vIBS", a.GIBS.VIBS, b.GIBS.VIBS)
		conferir(base+".gIBS.vCredPres", a.GIBS.VCredPres, b.GIBS.VCredPres)
		conferir(base+".gIBS.vCredPresCondSus", a.GIBS.VCredPresCondSus, b.GIBS.VCredPresCondSus)
	}
	if presente(base+".gCBS", a.GCBS != nil, b.GCBS != nil) {
		conferir(base+".gCBS.vDif", a.GCBS.VDif, b.GCBS.VDif)
		conferir(base+".gCBS.vDevTrib", a.GCBS.VDevTrib, b.GCBS.VDevTrib)
		conferir(base+".gCBS.vCBS", a.GCBS.VCBS, b.GCBS.VCBS)
		conferir(base+".gCBS.vCredPres", a.GCBS.VCredPres, b.GCBS.VCredPres)
		conferir(base+".gCBS.vCredPresCondSus", a.GCBS.VCredPresCondSus, b.GCBS.VCredPresCondSus)
	}
	if presente(base+".gEstornoCred", a.GEstornoCred != nil, b.GEstornoCred != nil) {
		conferir(base+".gEstornoCred.vIBSEstCred", a.GEstornoCred.VIBSEstCred, b.GEstornoCred.VIBSEstCred)
		conferir(base+".gEstornoCred.vCBSEstCred", a.GEstornoCred.VCBSEstCred, b.GEstornoCred.VCBSEstCred)
	}
	if presente(base+".gTribSN", a.GTribSN != nil, b.GTribSN != nil) {
		conferir(base+".gTribSN.vIBSSN", a.GTribSN.VIBSSN, b.GTribSN.VIBSSN)
		conferir(base+".gTribSN.vCBSSN", a.GTribSN.VCBSSN, b.GTribSN.VCBSSN)
	}
	return e
}

package nfe_test

import (
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/Barba-Tech-CO/gonfe/chave"
	"github.com/Barba-Tech-CO/gonfe/internal/certtest"
	"github.com/Barba-Tech-CO/gonfe/nfe"
	"github.com/Barba-Tech-CO/gonfe/tipos"
	"github.com/Barba-Tech-CO/gonfe/xsd"
)

// O CST e o cClassTrib do carro usado vêm da tabela oficial (IT 2025.002 v1.80). Os CFOP, o ICMS e as alíquotas dos
// exemplos provam o leiaute; nada aqui é orientação fiscal.

const chaveDaCompra = "43260312345678000195550010000000571102030403"

// chaveDeNFCe é uma chave do modelo 65, que nem a venda nem a antecipação podem referenciar.
var chaveDeNFCe = func() string {
	base := strings.Replace(chaveDaCompra[:43], "000195550", "000195650", 1)
	return base + strconv.Itoa(chave.DigitoVerificador(base))
}()

// ibscbs é o grupo com IBS da UF de 0,1% e CBS de 0,9% (as alíquotas de teste de 2026) sobre a base.
func ibscbs(base string) *nfe.IBSCBS {
	bc := tipos.D(base)
	vIBS, vCBS := bc.Percentual(tipos.D("0.10"), 2), bc.Percentual(tipos.D("0.90"), 2)
	return &nfe.IBSCBS{CST: "000", CClassTrib: "000001", GIBSCBS: &nfe.GIBSCBS{
		VBC:     bc,
		GIBSUF:  nfe.IBSUF{PIBSUF: tipos.D("0.10"), VIBSUF: vIBS},
		GIBSMun: nfe.IBSMun{PIBSMun: tipos.D("0"), VIBSMun: tipos.D("0")},
		VIBS:    vIBS,
		GCBS:    nfe.CBS{PCBS: tipos.D("0.90"), VCBS: vCBS},
	}}
}

// carroUsado é a nota de um item: um carro usado de 50 mil reais.
func carroUsado() *nfe.NFe {
	n := notaExemplo()
	valor := tipos.D("50000.00")
	det := itemComICMS("CAR-1", "AUTOMOVEL USADO", "87032310", "5102", tipos.D("1"), valor, valor, tipos.D("0"))
	det.Prod.IndBemMovelUsado = nfe.BemMovelUsado
	det.VItem = tipos.Ptr(valor)
	n.InfNFe.Det = []nfe.Det{det}
	n.InfNFe.Pag.DetPag[0].VPag = valor
	return n
}

// renavam identifica o carro, que o crédito presumido 04 exige.
func renavam() *nfe.IdentProd {
	return &nfe.IdentProd{TpIdentProd: nfe.IdentRENAVAM, CIdentProd: "12345678900", IndAutomotor: "1"}
}

// compraDeUsado é a entrada, por loja do regime regular, do carro comprado de pessoa física: CST 410, cClassTrib 410017
// (tabela do IT 2025.002 v1.80), sem gIBSCBS, com o crédito presumido 04 em condição suspensiva. Antes de 2033 a
// condição suspensiva só vale para a CBS (regra UB126-10), e o gIBSCredPres é obrigatório (UB123-20); a NT não diz que
// valor ele leva na compra, e o zero daqui só prova o leiaute.
func compraDeUsado() *nfe.NFe {
	n := carroUsado()
	n.InfNFe.Ide.TpNF = nfe.Entrada
	n.InfNFe.Ide.NatOp = "COMPRA PARA REVENDA"
	n.InfNFe.Dest.CNPJ, n.InfNFe.Dest.CPF = "", "52998224725"
	det := &n.InfNFe.Det[0]
	det.Prod.CFOP = "1102"
	det.Prod.IdentProd = renavam()
	det.Imposto.IBSCBS = &nfe.IBSCBS{CST: "410", CClassTrib: "410017", GCredPresOper: &nfe.CredPresOper{
		VBCCredPres: tipos.D("50000.00"), CCredPres: nfe.CredPresBemMovelUsado, XDecPag: nfe.DeclaracaoPagamentoFornecedor,
		GIBSCredPres: &nfe.CredPres{PCredPres: tipos.D("0"), VCredPres: tipos.Ptr(tipos.D("0"))},
		GCBSCredPres: &nfe.CredPres{PCredPres: tipos.D("0.90"), VCredPresCondSus: tipos.Ptr(tipos.D("450.00"))},
	}}
	return n
}

// revendaNoRegimeRegular é a saída, por 50 mil, do carro comprado por 40 mil: tributação integral (000 e 000001) com o
// crédito presumido 04 sobre o valor da compra, que o vIBS abate (regra UB54a-10).
func revendaNoRegimeRegular() *nfe.NFe {
	n := carroUsado()
	det := &n.InfNFe.Det[0]
	det.Prod.IdentProd = renavam()
	det.DFeReferenciado = []nfe.DFeReferenciado{{ChaveAcesso: chaveDaCompra, NItem: 1}}
	det.Imposto.IBSCBS = ibscbs("50000.00")
	det.Imposto.IBSCBS.GIBSCBS.VIBS = tipos.D("10.00")
	det.Imposto.IBSCBS.GCredPresOper = &nfe.CredPresOper{
		VBCCredPres: tipos.D("40000.00"), CCredPres: nfe.CredPresBemMovelUsado, XDecPag: nfe.DeclaracaoPagamentoFornecedor,
		GIBSCredPres: &nfe.CredPres{PCredPres: tipos.D("0.10"), VCredPres: tipos.Ptr(tipos.D("40.00"))},
		GCBSCredPres: &nfe.CredPres{PCredPres: tipos.D("0.90"), VCredPres: tipos.Ptr(tipos.D("360.00"))},
	}
	return n
}

// vendaDeUsado é a saída do carro por loja do Simples Nacional sem o regime regular do IBS e da CBS (NT 2026.005,
// item 2.3): sem gIBSCBS, com gTribSN e com a nota de compra referenciada no item.
func vendaDeUsado() *nfe.NFe {
	n := carroUsado()
	n.InfNFe.Emit.CRT = nfe.SimplesNacional
	det := &n.InfNFe.Det[0]
	det.Prod.CAtivSN = nfe.AtivSNRevenda
	det.DFeReferenciado = []nfe.DFeReferenciado{{ChaveAcesso: chaveDaCompra, NItem: 1}}
	det.Imposto.ICMS = &nfe.ICMS{ICMSSN102: &nfe.ICMSSN102{Orig: nfe.OrigemNacional, CSOSN: "102"}}
	det.Imposto.IBSCBS = &nfe.IBSCBS{CST: "000", CClassTrib: "000001", GTribSN: &nfe.TribSN{
		GIBSSN: &nfe.IBSSN{PIBSSN: tipos.D("0.10"), VIBSSN: tipos.D("50.00")},
		GCBSSN: nfe.CBSSN{PCBSSN: tipos.D("0.90"), VCBSSN: tipos.D("450.00")},
	}}
	return n
}

// notaCompleta preenche os grupos opcionais da reforma, para o esquema conferir a ordem e as casas de cada um.
func notaCompleta() *nfe.NFe {
	n := notaExemplo()
	n.InfNFe.Ide.DPrevEntrega = tipos.Ptr(tipos.DeTempo(tipos.DH("2026-03-10T10:00:00-03:00").Time))
	n.InfNFe.Ide.CMunFGIBS = 4314902
	n.InfNFe.Ide.CIndOp = "010101"
	n.InfNFe.Ide.GCompraGov = &nfe.CompraGov{TpEnteGov: "2", PRedutor: tipos.D("0"), TpOperGov: "2", RefDFeAnt: []string{chaveDaCompra}}
	n.InfNFe.Emit.ISUFEmit = "123456789"

	g := ibscbs("25.00")
	g.IndDoacao = "1"
	// Alíquotas altas, para que cada parcela apareça nos centavos: base de 24,00 no IBS e de 23,00 na CBS.
	dif := func(v string) *nfe.Diferimento { return &nfe.Diferimento{PDif: tipos.D("10"), VDif: tipos.D(v)} }
	red := func(efetiva string) *nfe.Reducao {
		return &nfe.Reducao{PRedAliq: tipos.D("50"), PAliqEfet: tipos.D(efetiva)}
	}
	t := g.GIBSCBS
	t.GRedBC = &nfe.RedBC{VRedBCIBS: tipos.Ptr(tipos.D("1.00")), VRedBCCBS: tipos.Ptr(tipos.D("2.00"))}
	t.GIBSUF = nfe.IBSUF{PIBSUF: tipos.D("20"), GDif: dif("0.25"), GRed: red("10"), VIBSUF: tipos.D("2.15")}
	t.GIBSMun = nfe.IBSMun{PIBSMun: tipos.D("16"), GDif: dif("0.20"), GRed: red("8"), VIBSMun: tipos.D("1.72")}
	t.VIBS = tipos.D("3.87")
	t.GCBS = nfe.CBS{PCBS: tipos.D("40"), IndTransicao408: "1", GDif: dif("0.50"), GRed: red("20"), VCBS: tipos.D("3.85"),
		GDevTrib: &nfe.DevTributo{PDevTrib: tipos.Ptr(tipos.D("5")), VDevTrib: tipos.D("0.25")}}
	t.GCBS.GALCZFMCBS = &nfe.ALCZFMCBS{TpALCZFMCBS: "1", NProcSuframa: "12345678", PAliqEfetRegCBS: tipos.D("0.9"), VTribRegCBS: tipos.D("0.23")}
	t.GTribRegular = &nfe.TribRegular{CSTReg: "000", CClassTribReg: "000001"}
	t.GTribCompraGov = &nfe.TribCompraGov{PAliqCBS: tipos.D("0.9"), VTribCBS: tipos.D("0.23")}
	g.GEstornoCred = &nfe.EstornoCred{VIBSEstCred: tipos.D("0.03"), VCBSEstCred: tipos.D("0.04"),
		DPerda: tipos.Ptr(tipos.DeTempo(tipos.DH("2026-03-01T10:00:00-03:00").Time))}
	g.GCredPresIBSZFM = &nfe.CredPresIBSZFM{CompetApur: "2026-03", TpCredPresIBSZFM: "1", VCredPresIBSZFM: tipos.D("0.05")}

	a, b := &n.InfNFe.Det[0], &n.InfNFe.Det[1]
	a.Imposto.IBSCBS = g
	a.Imposto.IS = &nfe.IS{CSTIS: "000", CClassTribIS: "000001", VBCIS: tipos.Ptr(tipos.D("25.00")), PIS: tipos.Ptr(tipos.D("1")),
		AdRemIS: tipos.Ptr(tipos.D("0")), UTrib: "UN", QTrib: tipos.Ptr(tipos.D("10")), VIS: tipos.Ptr(tipos.D("0.25"))}
	a.Prod.IndBemMovelUsado = nfe.BemDeCapitalUsado
	a.Prod.TpCredPresIBSZFM = "1"
	a.VItem = tipos.Ptr(tipos.D("25.00"))
	a.DFeReferenciado = []nfe.DFeReferenciado{{ChaveAcesso: chaveDaCompra, NItem: 2}}
	a.GPagAntecipado = &nfe.PagAntecipado{GRefNFe: []nfe.RefPagAntecipado{{RefNFe: chaveDaCompra}}}
	b.Imposto.IBSCBS = ibscbs("74.70")
	b.VItem = tipos.Ptr(tipos.D("74.70"))
	return n
}

// Cada exemplo, assinado, passa no esquema oficial (010i, NT 2025.002 v1.60) e no Validar.
func TestReformaPassaNoEsquema(t *testing.T) {
	transferencia := notaExemplo()
	transferencia.InfNFe.Det[0].Imposto.IBSCBS = &nfe.IBSCBS{CST: "800", CClassTrib: "800001",
		GTransfCred: &nfe.TransfCred{CompetApur: "2026-03", VIBS: tipos.D("1.00"), VCBS: tipos.D("2.00")}}
	transferencia.InfNFe.Det[1].Imposto.IBSCBS = &nfe.IBSCBS{CST: "811", CClassTrib: "811001",
		GAjusteCompet: &nfe.AjusteCompet{CompetApur: "2026-03", VIBS: tipos.D("1.00"), VCBS: tipos.D("2.00")}}

	for nome, n := range map[string]*nfe.NFe{
		"sem a reforma": notaExemplo(), "compra de usado": compraDeUsado(), "revenda no regime regular": revendaNoRegimeRegular(),
		"venda de usado":  vendaDeUsado(),
		"todos os grupos": notaCompleta(), "transferência e ajuste": transferencia,
	} {
		t.Run(nome, func(t *testing.T) {
			assinado, err := n.AssinarCom(certtest.MustGerar(certtest.Opcoes{CNPJ: n.InfNFe.Emit.CNPJ}))
			if err != nil {
				t.Fatal(err)
			}
			if err := n.Validar(); err != nil {
				t.Errorf("Validar recusou: %v", err)
			}
			err = xsd.Validar(assinado, xsd.NFe)
			if errors.Is(err, xsd.ErrSemXmllint) {
				t.Skip(err)
			}
			if err != nil {
				t.Errorf("o esquema recusou: %v", err)
			}
			lida, err := nfe.Ler(assinado)
			if err != nil {
				t.Fatal(err)
			}
			antes, _ := n.XML()
			depois, err := lida.XML()
			if err != nil || string(antes) != string(depois) {
				t.Errorf("ler e escrever de novo mudou a nota: %v\n%s\n%s", err, antes, depois)
			}
		})
	}
}

// Os totais são a soma dos itens (regras W33 a W60 da NT 2025.002 e W59i e W59j da NT 2026.005).
func TestCalcularTotaisDaReforma(t *testing.T) {
	casos := []struct {
		nome        string
		nota        *nfe.NFe
		tem, naoTem []string
	}{
		{"sem a reforma", notaExemplo(), nil, []string{"<IBSCBSTot>", "<ISTot>", "<vNFTot>"}},
		{"compra de usado", compraDeUsado(), []string{
			"<vBCIBSCBS>0.00</vBCIBSCBS>",
			"<vIBS>0.00</vIBS><vCredPres>0.00</vCredPres><vCredPresCondSus>0.00</vCredPresCondSus></gIBS>",
			"<vCBS>0.00</vCBS><vCredPres>0.00</vCredPres><vCredPresCondSus>450.00</vCredPresCondSus>",
			"<vNFTot>50000.00</vNFTot>",
		}, []string{"<gEstornoCred>", "<gTribSN>"}},
		{"revenda no regime regular", revendaNoRegimeRegular(), []string{
			"<vBCIBSCBS>50000.00</vBCIBSCBS>",
			"<vIBSUF>50.00</vIBSUF></gIBSUF><gIBSMun><vDif>0.00</vDif><vDevTrib>0.00</vDevTrib><vIBSMun>0.00</vIBSMun></gIBSMun>" +
				"<vIBS>10.00</vIBS><vCredPres>40.00</vCredPres><vCredPresCondSus>0.00</vCredPresCondSus></gIBS>",
			"<vCBS>450.00</vCBS><vCredPres>360.00</vCredPres>", "<vNFTot>50000.00</vNFTot>",
		}, []string{"<gEstornoCred>", "<gTribSN>"}},
		{"venda de usado no Simples", vendaDeUsado(), []string{
			"<IBSCBSTot><vBCIBSCBS>0.00</vBCIBSCBS><gTribSN><vIBSSN>50.00</vIBSSN><vCBSSN>450.00</vCBSSN></gTribSN></IBSCBSTot>",
		}, []string{"<gIBS>"}},
		{"todos os grupos", notaCompleta(), []string{
			"<ISTot><vIS>0.25</vIS></ISTot>", "<vBCIBSCBS>99.70</vBCIBSCBS>",
			"<gIBSUF><vDif>0.25</vDif><vDevTrib>0.00</vDevTrib><vIBSUF>2.22</vIBSUF></gIBSUF>",
			"<gCBS><vDif>0.50</vDif><vDevTrib>0.25</vDevTrib><vCBS>4.52</vCBS>",
			"<gEstornoCred><vIBSEstCred>0.03</vIBSEstCred><vCBSEstCred>0.04</vCBSEstCred></gEstornoCred>",
			"<vNFTot>99.70</vNFTot>",
		}, nil},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			// Duas vezes: o segundo cálculo não soma sobre o primeiro.
			c.nota.CalcularTotais()
			if err := c.nota.Preparar(); err != nil {
				t.Fatal(err)
			}
			doc, err := c.nota.XML()
			if err != nil {
				t.Fatal(err)
			}
			total := string(doc)[strings.Index(string(doc), "<total>"):]
			for _, trecho := range c.tem {
				if !strings.Contains(total, trecho) {
					t.Errorf("falta %s em %s", trecho, total)
				}
			}
			for _, trecho := range c.naoTem {
				if strings.Contains(total, trecho) {
					t.Errorf("sobra %s em %s", trecho, total)
				}
			}
		})
	}
}

// Notas que o Validar aceita nas pontas da conta do IBS e da CBS.
func TestValidarContaNoLimite(t *testing.T) {
	for nome, muda := range map[string]func(n *nfe.NFe, g *nfe.GIBSCBS){
		"base com seis casas": func(_ *nfe.NFe, g *nfe.GIBSCBS) { g.VBC = tipos.D("25.000000") },
		// 732,1125 x (1 - 0,403318) x (1 - 0,790429) dá 91,54864...: só uma conta sem arredondar no meio chega a 91,5486.
		"duas reduções na alíquota": func(n *nfe.NFe, g *nfe.GIBSCBS) {
			n.InfNFe.Ide.GCompraGov.PRedutor = tipos.D("79.0429")
			g.GIBSUF = nfe.IBSUF{PIBSUF: tipos.D("732.1125"), VIBSUF: tipos.D("21.97"),
				GRed: &nfe.Reducao{PRedAliq: tipos.D("40.3318"), PAliqEfet: tipos.D("91.5486")}}
			g.GIBSMun, g.GCBS = nfe.IBSMun{}, nfe.CBS{}
			g.VIBS = tipos.D("21.97")
		},
		// O diferimento incide sobre a base cheia (UB23-10), e o valor não desce de zero.
		"diferimento total com a base reduzida": func(_ *nfe.NFe, g *nfe.GIBSCBS) {
			g.GIBSUF.GDif = &nfe.Diferimento{PDif: tipos.D("100"), VDif: tipos.D("2.50")}
			g.GIBSUF.VIBSUF, g.VIBS = tipos.D("0"), g.GIBSMun.VIBSMun
		},
	} {
		t.Run(nome, func(t *testing.T) {
			n := notaCompleta()
			if err := n.Preparar(); err != nil {
				t.Fatal(err)
			}
			muda(n, n.InfNFe.Det[0].Imposto.IBSCBS.GIBSCBS)
			n.CalcularTotais()
			if err := n.Validar(); err != nil {
				t.Errorf("Validar recusou: %v", err)
			}
		})
	}
}

// O vNFTot é a soma do vItem (regra W60-10): sem o vItem em todos os itens não há total, nem o de um cálculo anterior.
func TestCalcularTotaisSemVItemEmTodosOsItens(t *testing.T) {
	n := notaCompleta()
	n.CalcularTotais()
	if v := n.InfNFe.Total.VNFTot; v == nil || v.String() != "99.70" {
		t.Fatalf("vNFTot %v; queria 99.70", v)
	}
	n.InfNFe.Det[1].VItem = nil
	n.CalcularTotais()
	if v := n.InfNFe.Total.VNFTot; v != nil {
		t.Errorf("vNFTot %s com um item sem vItem", v)
	}
}

// Na devolução, o grupo do item é espelho da nota do fornecedor (NT 2026.005, item 2.4): o regime de quem devolve não
// escolhe o grupo.
func TestValidarDevolucaoEspelhaANotaDoFornecedor(t *testing.T) {
	devolucao := func(muda func(n *nfe.NFe, d *nfe.Det)) *nfe.NFe {
		n := notaExemplo()
		n.InfNFe.Ide.FinNFe = nfe.FinalidadeDevolucao
		for i := range n.InfNFe.Det {
			d := &n.InfNFe.Det[i]
			d.DFeReferenciado = []nfe.DFeReferenciado{{ChaveAcesso: chaveDaCompra, NItem: i + 1}}
			d.Imposto.IBSCBS = ibscbs("10.00")
			muda(n, d)
		}
		return n
	}
	gTribSN := func(d *nfe.Det) {
		d.Imposto.IBSCBS = &nfe.IBSCBS{CST: "000", CClassTrib: "000001", GTribSN: &nfe.TribSN{
			GCBSSN: nfe.CBSSN{PCBSSN: tipos.D("0.90"), VCBSSN: tipos.D("0.09")}}}
	}
	for nome, n := range map[string]*nfe.NFe{
		"Simples devolve ao regime normal": devolucao(func(n *nfe.NFe, d *nfe.Det) {
			n.InfNFe.Emit.CRT, d.Prod.CAtivSN = nfe.SimplesNacional, nfe.AtivSNRevenda
		}),
		"MEI devolve ao regime normal":     devolucao(func(n *nfe.NFe, _ *nfe.Det) { n.InfNFe.Emit.CRT = nfe.MEI }),
		"regime normal devolve ao Simples": devolucao(func(_ *nfe.NFe, d *nfe.Det) { gTribSN(d) }),
	} {
		t.Run(nome, func(t *testing.T) {
			if err := n.Preparar(); err != nil {
				t.Fatal(err)
			}
			for campo := range camposComErro(t, n.Validar()) {
				if strings.Contains(campo, "IBSCBS") || strings.Contains(campo, "cAtivSN") {
					t.Errorf("Validar recusou o espelho em %s", campo)
				}
			}
		})
	}
}

// O indRefPerda é da nota de débito de perda em estoque, que o Validar recusa; o XML ainda o leva, na ordem do esquema.
func TestIndRefPerdaNoXML(t *testing.T) {
	n := notaExemplo()
	n.InfNFe.Det[0].DFeReferenciado = []nfe.DFeReferenciado{{ChaveAcesso: chaveDaCompra, NItem: 2, IndRefPerda: "1"}}
	x, err := n.XML()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(x), "<nItem>2</nItem><indRefPerda>1</indRefPerda>") {
		t.Errorf("indRefPerda fora do lugar: %s", x)
	}
}

// Com o vNFTot informado, é ele que os pagamentos cobrem (regras YA03-10 e YA03-20 da NT 2025.002).
func TestValidarPagamentoPeloVNFTot(t *testing.T) {
	n := revendaNoRegimeRegular()
	n.InfNFe.Det[0].VItem = tipos.Ptr(tipos.D("50500.00"))
	n.InfNFe.Pag.DetPag[0].VPag = tipos.D("50500.00")
	if err := n.Preparar(); err != nil {
		t.Fatal(err)
	}
	if err := n.Validar(); err != nil {
		t.Errorf("Validar recusou o pagamento igual ao vNFTot: %v", err)
	}
	n.InfNFe.Pag.DetPag[0].VPag = tipos.D("50000.00")
	if _, ok := camposComErro(t, n.Validar())["pag"]; !ok {
		t.Error("Validar aceitou pagamento menor que o vNFTot")
	}
}

func TestValidarReforma(t *testing.T) {
	casos := []struct {
		nome   string
		nota   func() *nfe.NFe
		quebra func(n *nfe.NFe, d *nfe.Det)
		campo  string
	}{
		{"CST curto", revendaNoRegimeRegular, func(_ *nfe.NFe, d *nfe.Det) { d.Imposto.IBSCBS.CST = "00" }, "det[1].imposto.IBSCBS.CST"},
		{"classificação curta", revendaNoRegimeRegular, func(_ *nfe.NFe, d *nfe.Det) { d.Imposto.IBSCBS.CClassTrib = "1" }, "det[1].imposto.IBSCBS.cClassTrib"},
		{"vIBS diferente da soma", revendaNoRegimeRegular, func(_ *nfe.NFe, d *nfe.Det) { d.Imposto.IBSCBS.GIBSCBS.VIBS = tipos.D("9") }, "det[1].imposto.IBSCBS.gIBSCBS.vIBS"},
		{"base negativa", revendaNoRegimeRegular, func(_ *nfe.NFe, d *nfe.Det) { d.Imposto.IBSCBS.GIBSCBS.VBC = tipos.D("-1") }, "det[1].imposto.IBSCBS.gIBSCBS.vBC"},
		{"alíquota de mil", revendaNoRegimeRegular, func(_ *nfe.NFe, d *nfe.Det) { d.Imposto.IBSCBS.GIBSCBS.GCBS.PCBS = tipos.D("1000") }, "det[1].imposto.IBSCBS.gIBSCBS.gCBS.pCBS"},
		{"vCBS fora da conta", revendaNoRegimeRegular, func(_ *nfe.NFe, d *nfe.Det) { d.Imposto.IBSCBS.GIBSCBS.GCBS.VCBS = tipos.D("70.00") }, "det[1].imposto.IBSCBS.gIBSCBS.gCBS.vCBS"},
		{"vIBSUF fora da conta", revendaNoRegimeRegular, func(_ *nfe.NFe, d *nfe.Det) { d.Imposto.IBSCBS.GIBSCBS.GIBSUF.VIBSUF = tipos.D("70.00") }, "det[1].imposto.IBSCBS.gIBSCBS.gIBSUF.vIBSUF"},
		{"vIBSMun fora da conta", revendaNoRegimeRegular, func(_ *nfe.NFe, d *nfe.Det) { d.Imposto.IBSCBS.GIBSCBS.GIBSMun.VIBSMun = tipos.D("70.00") }, "det[1].imposto.IBSCBS.gIBSCBS.gIBSMun.vIBSMun"},
		{"base sem a redução", notaCompleta, func(_ *nfe.NFe, d *nfe.Det) { d.Imposto.IBSCBS.GIBSCBS.GCBS.VCBS = tipos.D("4.25") }, "det[1].imposto.IBSCBS.gIBSCBS.gCBS.vCBS"},
		{"diferimento fora da conta", notaCompleta, func(_ *nfe.NFe, d *nfe.Det) { d.Imposto.IBSCBS.GIBSCBS.GIBSUF.GDif.VDif = tipos.D("0.50") }, "det[1].imposto.IBSCBS.gIBSCBS.gIBSUF.gDif.vDif"},
		{"alíquota efetiva fora da conta", notaCompleta, func(_ *nfe.NFe, d *nfe.Det) { d.Imposto.IBSCBS.GIBSCBS.GIBSMun.GRed.PAliqEfet = tipos.D("9") }, "det[1].imposto.IBSCBS.gIBSCBS.gIBSMun.gRed.pAliqEfet"},
		{"alíquota efetiva sem o redutor da compra governamental", notaCompleta, func(n *nfe.NFe, _ *nfe.Det) { n.InfNFe.Ide.GCompraGov.PRedutor = tipos.D("5") }, "det[1].imposto.IBSCBS.gIBSCBS.gCBS.gRed.pAliqEfet"},
		{"CBS devolvida fora da conta", notaCompleta, func(_ *nfe.NFe, d *nfe.Det) { d.Imposto.IBSCBS.GIBSCBS.GCBS.GDevTrib.VDevTrib = tipos.D("1") }, "det[1].imposto.IBSCBS.gIBSCBS.gCBS.gDevTrib.vDevTrib"},
		{"CBS devolvida sem percentual", notaCompleta, func(_ *nfe.NFe, d *nfe.Det) { d.Imposto.IBSCBS.GIBSCBS.GCBS.GDevTrib.PDevTrib = nil }, "det[1].imposto.IBSCBS.gIBSCBS.gCBS.gDevTrib.pDevTrib"},
		{"CBS devolvida na NFC-e", notaCompleta, func(n *nfe.NFe, _ *nfe.Det) { n.InfNFe.Ide.Mod = nfe.ModeloNFCe }, "det[1].imposto.IBSCBS.gIBSCBS.gCBS.gDevTrib"},
		{"IBS da UF devolvido", notaCompleta, func(_ *nfe.NFe, d *nfe.Det) { d.Imposto.IBSCBS.GIBSCBS.GIBSUF.GDevTrib = &nfe.DevTributo{} }, "det[1].imposto.IBSCBS.gIBSCBS.gIBSUF.gDevTrib"},
		{"IBS do município devolvido", notaCompleta, func(_ *nfe.NFe, d *nfe.Det) { d.Imposto.IBSCBS.GIBSCBS.GIBSMun.GDevTrib = &nfe.DevTributo{} }, "det[1].imposto.IBSCBS.gIBSCBS.gIBSMun.gDevTrib"},
		{"dois grupos de tributação", revendaNoRegimeRegular, func(_ *nfe.NFe, d *nfe.Det) { d.Imposto.IBSCBS.GTransfCred = &nfe.TransfCred{} }, "det[1].imposto.IBSCBS"},
		{"crédito presumido sem valor", revendaNoRegimeRegular, func(_ *nfe.NFe, d *nfe.Det) { d.Imposto.IBSCBS.GCredPresOper.GIBSCredPres.VCredPres = nil }, "det[1].imposto.IBSCBS.gCredPresOper.gIBSCredPres"},
		{"crédito 04 sem bem usado", revendaNoRegimeRegular, func(_ *nfe.NFe, d *nfe.Det) { d.Prod.IndBemMovelUsado = "" }, "det[1].prod.indBemMovelUsado"},
		{"crédito 04 sem declaração de pagamento", revendaNoRegimeRegular, func(_ *nfe.NFe, d *nfe.Det) { d.Imposto.IBSCBS.GCredPresOper.XDecPag = "" }, "det[1].imposto.IBSCBS.gCredPresOper.xDecPag"},
		{"vIBS sem abater o crédito 04", revendaNoRegimeRegular, func(_ *nfe.NFe, d *nfe.Det) { d.Imposto.IBSCBS.GIBSCBS.VIBS = tipos.D("50.00") }, "det[1].imposto.IBSCBS.gIBSCBS.vIBS"},
		{"crédito 04 sem identificação", revendaNoRegimeRegular, func(_ *nfe.NFe, d *nfe.Det) { d.Prod.IdentProd = nil }, "det[1].prod.identProd.tpIdentProd"},
		{"RENAVAM sem número", revendaNoRegimeRegular, func(_ *nfe.NFe, d *nfe.Det) { d.Prod.IdentProd.CIdentProd = "" }, "det[1].prod.identProd.cIdentProd"},
		{"identificação junto com veículo novo", revendaNoRegimeRegular, func(_ *nfe.NFe, d *nfe.Det) { d.Prod.VeicProd = &nfe.VeicProd{} }, "det[1].prod.identProd"},
		{"bem usado 4", revendaNoRegimeRegular, func(_ *nfe.NFe, d *nfe.Det) { d.Prod.IndBemMovelUsado = "4" }, "det[1].prod.indBemMovelUsado"},
		{"redução em bem que não é de capital", revendaNoRegimeRegular, func(_ *nfe.NFe, d *nfe.Det) {
			d.Imposto.IBSCBS.GIBSCBS.GRedBC = &nfe.RedBC{VRedBCIBS: tipos.Ptr(tipos.D("1"))}
		}, "det[1].imposto.IBSCBS.gIBSCBS.gRedBC"},
		{"bem de capital sem redução", notaCompleta, func(_ *nfe.NFe, d *nfe.Det) { d.Imposto.IBSCBS.GIBSCBS.GRedBC = nil }, "det[1].imposto.IBSCBS.gIBSCBS.gRedBC"},
		{"redução maior que a base", notaCompleta, func(_ *nfe.NFe, d *nfe.Det) {
			d.Imposto.IBSCBS.GIBSCBS.GRedBC.VRedBCCBS = tipos.Ptr(tipos.D("25.01"))
		}, "det[1].imposto.IBSCBS.gIBSCBS.gRedBC.vRedBCCBS"},
		{"venda de usado sem a nota de compra", vendaDeUsado, func(_ *nfe.NFe, d *nfe.Det) { d.DFeReferenciado = nil }, "det[1].DFeReferenciado"},
		{"referência na nota e no item", vendaDeUsado, func(n *nfe.NFe, _ *nfe.Det) { n.InfNFe.Ide.NFref = []nfe.NFref{{RefNFe: chaveDaCompra}} }, "det[1].DFeReferenciado"},
		{"estorno sem referência", compraDeUsado, func(_ *nfe.NFe, d *nfe.Det) { d.Imposto.IBSCBS.GEstornoCred = &nfe.EstornoCred{} }, "det[1].DFeReferenciado"},
		{"chave referenciada curta", vendaDeUsado, func(_ *nfe.NFe, d *nfe.Det) { d.DFeReferenciado[0].ChaveAcesso = "123" }, "det[1].DFeReferenciado[0].chaveAcesso"},
		{"Simples sem o código de atividade", vendaDeUsado, func(_ *nfe.NFe, d *nfe.Det) { d.Prod.CAtivSN = "" }, "det[1].prod.cAtivSN"},
		{"Simples no regime regular sem o código de atividade", revendaNoRegimeRegular, func(n *nfe.NFe, _ *nfe.Det) {
			n.InfNFe.Emit.CRT, n.InfNFe.Emit.TpRegimeIBSCBS = nfe.SimplesNacional, nfe.SimplesComRegimeRegular
		}, "det[1].prod.cAtivSN"},
		{"opção pendente sem o código de atividade", revendaNoRegimeRegular, func(n *nfe.NFe, _ *nfe.Det) { n.InfNFe.Emit.TpRegimeIBSCBS = nfe.PendenteSimples }, "det[1].prod.cAtivSN"},
		{"dois documentos no item", vendaDeUsado, func(_ *nfe.NFe, d *nfe.Det) {
			d.DFeReferenciado = append(d.DFeReferenciado, nfe.DFeReferenciado{ChaveAcesso: chaveDaCompra, NItem: 2})
		}, "det[1].DFeReferenciado"},
		{"referência na NFC-e", vendaDeUsado, func(n *nfe.NFe, _ *nfe.Det) { n.InfNFe.Ide.Mod = nfe.ModeloNFCe }, "det[1].DFeReferenciado"},
		{"referência com DANFE simplificado tipo 2", vendaDeUsado, func(n *nfe.NFe, _ *nfe.Det) { n.InfNFe.Ide.TpImp = nfe.SimplificadoTipo2 }, "det[1].DFeReferenciado"},
		{"referência à própria nota", vendaDeUsado, func(n *nfe.NFe, d *nfe.Det) {
			d.DFeReferenciado[0].ChaveAcesso = strings.TrimPrefix(n.InfNFe.Id, "NFe")
		}, "det[1].DFeReferenciado[0].chaveAcesso"},
		{"perda em estoque fora da nota de débito", vendaDeUsado, func(_ *nfe.NFe, d *nfe.Det) { d.DFeReferenciado[0].IndRefPerda = "1" }, "det[1].DFeReferenciado[0].indRefPerda"},
		{"regime normal com código de atividade", revendaNoRegimeRegular, func(_ *nfe.NFe, d *nfe.Det) { d.Prod.CAtivSN = nfe.AtivSNRevenda }, "det[1].prod.cAtivSN"},
		{"Simples com gIBSCBS", vendaDeUsado, func(_ *nfe.NFe, d *nfe.Det) { d.Imposto.IBSCBS.GIBSCBS = ibscbs("50000").GIBSCBS }, "det[1].imposto.IBSCBS.gIBSCBS"},
		{"regime regular com gTribSN", vendaDeUsado, func(n *nfe.NFe, _ *nfe.Det) { n.InfNFe.Emit.TpRegimeIBSCBS = nfe.SimplesComRegimeRegular }, "det[1].imposto.IBSCBS.gTribSN"},
		{"opção pendente pelo regime regular com gTribSN", vendaDeUsado, func(n *nfe.NFe, _ *nfe.Det) {
			n.InfNFe.Emit.CRT, n.InfNFe.Emit.TpRegimeIBSCBS = nfe.RegimeNormal, nfe.PendenteSimplesRegular
		}, "det[1].imposto.IBSCBS.gTribSN"},
		{"MEI com IBSCBS", vendaDeUsado, func(n *nfe.NFe, _ *nfe.Det) { n.InfNFe.Emit.CRT = nfe.MEI }, "det[1].imposto.IBSCBS"},
		{"regime 5", vendaDeUsado, func(n *nfe.NFe, _ *nfe.Det) { n.InfNFe.Emit.TpRegimeIBSCBS = "5" }, "emit.tpRegimeIBSCBS"},
		{"regime do Simples no regime normal", revendaNoRegimeRegular, func(n *nfe.NFe, _ *nfe.Det) { n.InfNFe.Emit.TpRegimeIBSCBS = nfe.SimplesComRegimeRegular }, "emit.tpRegimeIBSCBS"},
		{"processo da SUFRAMA curto", notaCompleta, func(_ *nfe.NFe, d *nfe.Det) { d.Imposto.IBSCBS.GIBSCBS.GCBS.GALCZFMCBS.NProcSuframa = "123" }, "det[1].imposto.IBSCBS.gIBSCBS.gCBS.gALCZFMCBS.nProcSuframa"},
		{"bem usado na NFC-e", vendaDeUsado, func(n *nfe.NFe, _ *nfe.Det) { n.InfNFe.Ide.Mod = nfe.ModeloNFCe }, "det[1].prod.indBemMovelUsado"},
		{"competência sem o traço", notaCompleta, func(_ *nfe.NFe, d *nfe.Det) { d.Imposto.IBSCBS.GCredPresIBSZFM.CompetApur = "202603" }, "det[1].imposto.IBSCBS.gCredPresIBSZFM.competApur"},
		{"IS sem valor", notaCompleta, func(_ *nfe.NFe, d *nfe.Det) { d.Imposto.IS.VIS = nil }, "det[1].imposto.IS"},
		{"declaração com outro texto", revendaNoRegimeRegular, func(_ *nfe.NFe, d *nfe.Det) { d.Imposto.IBSCBS.GCredPresOper.XDecPag = "pago" }, "det[1].imposto.IBSCBS.gCredPresOper.xDecPag"},
		{"local da operação curto", revendaNoRegimeRegular, func(n *nfe.NFe, _ *nfe.Det) { n.InfNFe.Ide.CIndOp = "1" }, "ide.cIndOp"},
		{"ente governamental 9", notaCompleta, func(n *nfe.NFe, _ *nfe.Det) { n.InfNFe.Ide.GCompraGov.TpEnteGov = "9" }, "ide.gCompraGov.tpEnteGov"},
		{"redutor que estoura a conta", notaCompleta, func(n *nfe.NFe, _ *nfe.Det) { n.InfNFe.Ide.GCompraGov.PRedutor = tipos.D("9999999999999") }, "ide.gCompraGov.pRedutor"},
		{"valores no limite do leiaute", notaCompleta, func(_ *nfe.NFe, d *nfe.Det) {
			d.Imposto.IBSCBS.GIBSCBS.VBC = tipos.D("9999999999999.99")
			d.Imposto.IBSCBS.GIBSCBS.GCBS.GRed.PAliqEfet, d.Imposto.IBSCBS.GIBSCBS.GCBS.GDif.PDif = tipos.D("999.9999"), tipos.D("999.9999")
		}, "det[1].imposto.IBSCBS.gIBSCBS.gCBS.vCBS"},
		{"base que estoura a conta", revendaNoRegimeRegular, func(_ *nfe.NFe, d *nfe.Det) { d.Imposto.IBSCBS.GIBSCBS.VBC = tipos.D("92233720368547758.07") }, "det[1].imposto.IBSCBS.gIBSCBS.vBC"},
		{"redução negativa que estoura a conta", notaCompleta, func(_ *nfe.NFe, d *nfe.Det) {
			d.Imposto.IBSCBS.GIBSCBS.GRedBC.VRedBCIBS = tipos.Ptr(tipos.D("-9223372036854775807"))
		}, "det[1].imposto.IBSCBS.gIBSCBS.gRedBC.vRedBCIBS"},
		{"redução que estoura a conta", notaCompleta, func(_ *nfe.NFe, d *nfe.Det) {
			d.Imposto.IBSCBS.GIBSCBS.GRedBC.VRedBCCBS = tipos.Ptr(tipos.D("9223372036854775807"))
		}, "det[1].imposto.IBSCBS.gIBSCBS.gRedBC.vRedBCCBS"},
		{"antecipação com chave curta", notaCompleta, func(_ *nfe.NFe, d *nfe.Det) { d.GPagAntecipado.GRefNFe[0].RefNFe = "1" }, "det[1].gPagAntecipado.gRefNFe[0].refNFe"},
		{"antecipação de NFC-e", notaCompleta, func(_ *nfe.NFe, d *nfe.Det) { d.GPagAntecipado.GRefNFe[0].RefNFe = chaveDeNFCe }, "det[1].gPagAntecipado.gRefNFe[0].refNFe"},
		{"antecipação da própria nota", notaCompleta, func(n *nfe.NFe, d *nfe.Det) {
			d.GPagAntecipado.GRefNFe[0].RefNFe = strings.TrimPrefix(n.InfNFe.Id, "NFe")
		}, "det[1].gPagAntecipado.gRefNFe[0].refNFe"},
		{"antecipação repetida", notaCompleta, func(_ *nfe.NFe, d *nfe.Det) {
			d.GPagAntecipado.GRefNFe = append(d.GPagAntecipado.GRefNFe, d.GPagAntecipado.GRefNFe[0])
		}, "det[1].gPagAntecipado.gRefNFe[1].refNFe"},
		{"antecipação na NFC-e", notaCompleta, func(n *nfe.NFe, _ *nfe.Det) { n.InfNFe.Ide.Mod = nfe.ModeloNFCe }, "det[1].gPagAntecipado"},
		{"venda que referencia NFC-e", vendaDeUsado, func(_ *nfe.NFe, d *nfe.Det) { d.DFeReferenciado[0].ChaveAcesso = chaveDeNFCe }, "det[1].DFeReferenciado[0].chaveAcesso"},
		{"unidade do IS com sete letras", notaCompleta, func(_ *nfe.NFe, d *nfe.Det) { d.Imposto.IS.UTrib = "ABCDEFG" }, "det[1].imposto.IS.uTrib"},
		{"quantidade do IS zero", notaCompleta, func(_ *nfe.NFe, d *nfe.Det) { d.Imposto.IS.QTrib = tipos.Ptr(tipos.D("0")) }, "det[1].imposto.IS.qTrib"},
		{"classificação da ZFM 9", notaCompleta, func(_ *nfe.NFe, d *nfe.Det) { d.Prod.TpCredPresIBSZFM = "9" }, "det[1].prod.tpCredPresIBSZFM"},
		{"vNFTot com item sem vItem", notaCompleta, func(_ *nfe.NFe, d *nfe.Det) { d.VItem = nil }, "total.vNFTot"},
		{"total do IBS adulterado", revendaNoRegimeRegular, func(n *nfe.NFe, _ *nfe.Det) { n.InfNFe.Total.IBSCBSTot.GIBS.VIBS = tipos.D("1") }, "total.IBSCBSTot.gIBS.vIBS"},
		{"total do Simples ausente", vendaDeUsado, func(n *nfe.NFe, _ *nfe.Det) { n.InfNFe.Total.IBSCBSTot = nil }, "total.IBSCBSTot"},
		{"total do IS ausente", notaCompleta, func(n *nfe.NFe, _ *nfe.Det) { n.InfNFe.Total.ISTot = nil }, "total.ISTot"},
		{"vNFTot adulterado", revendaNoRegimeRegular, func(n *nfe.NFe, _ *nfe.Det) { n.InfNFe.Total.VNFTot = tipos.Ptr(tipos.D("1")) }, "total.vNFTot"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			n := c.nota()
			if err := n.Preparar(); err != nil {
				t.Fatal(err)
			}
			c.quebra(n, &n.InfNFe.Det[0])
			campos := camposComErro(t, n.Validar())
			if _, ok := campos[c.campo]; !ok {
				t.Errorf("queria erro em %s; veio %v", c.campo, campos)
			}
		})
	}
}

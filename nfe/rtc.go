package nfe

import "github.com/Barba-Tech-CO/gonfe/tipos"

// Grupos da reforma tributária do consumo (RTC) no leiaute 4.00: IBS, CBS e Imposto Seletivo, pelo esquema do pacote
// 010i v1.02 (NT 2025.002 v1.60) e, no Simples Nacional, pela NT 2026.005. A biblioteca carrega os valores que quem
// emite calcula, soma os totais ([NFe.CalcularTotais]) e confere a coerência ([NFe.Validar]); não calcula imposto nem
// escolhe a classificação tributária.
//
// As alíquotas (TDec_0302_04RTC) aceitam de duas a quatro casas e saem com quatro; os valores (TDec1302RTC), com
// duas.

// RegimeIBSCBS é o regime de apuração do IBS e da CBS do emitente (tpRegimeIBSCBS). Vazio é a regra: o Simples
// Nacional recolhe pelo próprio Simples, e o regime normal, pelo regular.
type RegimeIBSCBS string

const (
	// SimplesComRegimeRegular é o Simples Nacional (CRT 1 ou 2) que optou pelo regime regular do IBS e da CBS.
	SimplesComRegimeRegular RegimeIBSCBS = "1"
	// PendenteSimples é o regime normal (CRT 3) com opção pendente pelo Simples Nacional, sem o regime regular.
	PendenteSimples RegimeIBSCBS = "2"
	// PendenteSimplesExcesso é o regime normal com opção pendente pelo Simples com excesso de sublimite, sem o regime
	// regular.
	PendenteSimplesExcesso RegimeIBSCBS = "3"
	// PendenteSimplesRegular é o regime normal com opção pendente pelo Simples e pelo regime regular.
	PendenteSimplesRegular RegimeIBSCBS = "4"
)

// AtividadeSN é o código de atividade do Simples Nacional do item (cAtivSN).
type AtividadeSN string

const (
	// AtivSNRevenda é a revenda de mercadorias e a venda de mercadorias que o contribuinte industrializou (Anexo I).
	AtivSNRevenda AtividadeSN = "01"
	// AtivSNDemaisBens são as operações com os demais bens materiais, sem ICMS (Anexo I).
	AtivSNDemaisBens AtividadeSN = "02"
	// AtivSNIndustriaZFM é a venda do que o contribuinte industrializou com incentivo na Zona Franca (Anexo II).
	AtivSNIndustriaZFM AtividadeSN = "03"
	// AtivSNDemaisBensZFM são os demais bens com industrialização incentivada na Zona Franca, sem ICMS (Anexo II).
	AtivSNDemaisBensZFM AtividadeSN = "04"
	// AtivSNOutras são as demais operações do leiaute.
	AtivSNOutras AtividadeSN = "90"
)

// BemUsado indica o fornecimento de bem móvel usado (indBemMovelUsado). Não vale na NFC-e.
type BemUsado string

const (
	// BemMovelUsado é a aquisição ou a revenda de bem móvel usado comprado de pessoa física não contribuinte ou de MEI
	// (art. 171 da LC 214/2025).
	BemMovelUsado BemUsado = "1"
	// BemDeCapitalUsado é a venda de bens de capital usados (art. 406 da LC 214/2025).
	BemDeCapitalUsado BemUsado = "2"
	// RevendaBemDeCapital é a revenda de bens de capital usados (art. 407 da LC 214/2025).
	RevendaBemDeCapital BemUsado = "3"
)

// Os tipos de identificação do produto (tpIdentProd) mais usados; os outros estão na NT 2025.002, campo LC02.
const (
	IdentRENAVAM     = "01"
	IdentIMEI        = "04"
	IdentNumeroSerie = "05"
	// IdentOutraForma é outra forma de comprovação, sem número.
	IdentOutraForma = "91"
	// IdentSemControle é o produto sem controle de identificação.
	IdentSemControle = "99"
)

// CredPresBemMovelUsado é o crédito presumido (cCredPres) da aquisição de bem móvel usado para revenda.
const CredPresBemMovelUsado = "04"

// DeclaracaoPagamentoFornecedor é o único texto que o esquema aceita em [CredPresOper].XDecPag. Informá-lo é uma
// declaração do emitente ao fisco: a biblioteca nunca o preenche.
const DeclaracaoPagamentoFornecedor = "Declaro, para fins de apropriação do crédito presumido solicitado, relativo à operação registrada no documento fiscal eletrônico: I - já ter efetuado o pagamento integral do valor da operação ao fornecedor, nos termos do art. 126, § 5º, II, da Lei Complementar nº 214, de 16 de janeiro de 2025; II - estar ciente de que a prestação de declaração falsa sujeita-me às penalidades administrativas e sanções penais previstas na legislação, sem prejuízo do estorno do crédito indevidamente apropriado com os acréscimos legais."

// IdentProd identifica o produto (identProd). O crédito presumido 04 o exige. Não convive com veículo novo, medicamento,
// arma, combustível nem RECOPI no mesmo item.
type IdentProd struct {
	// TpIdentProd é o tipo da identificação: 01 (RENAVAM), 02, 03, 04, 05, 90, 91 ou 99.
	TpIdentProd string `xml:"tpIdentProd,omitempty"`
	// CIdentProd é o código, de 2 a 50 caracteres; dispensado nos tipos 91 e 99. A NT 2025.002 fala em até 500
	// ocorrências, mas o esquema 010i v1.02 só aceita uma.
	CIdentProd string `xml:"cIdentProd,omitempty"`
	// IndAutomotor é "1" para veículo automotor e "0" para o que não é.
	IndAutomotor string `xml:"indAutomotor,omitempty"`
}

// DFeReferenciado aponta o documento, e o item dele, que o item desta nota referencia. A venda de bem móvel usado
// referencia a nota da compra.
type DFeReferenciado struct {
	ChaveAcesso string `xml:"chaveAcesso" norm:"alnum"`
	// NItem é o número do item no documento referenciado; zero não informa.
	NItem int `xml:"nItem,omitempty"`
	// IndRefPerda é o tributo a estornar na perda em estoque: 1 (IBS e CBS), 2 (ICMS) ou 3 (os três).
	IndRefPerda string `xml:"indRefPerda,omitempty"`
}

// PagAntecipado lista as notas de antecipação de pagamento que o item abate (gPagAntecipado).
type PagAntecipado struct {
	GRefNFe []RefPagAntecipado `xml:"gRefNFe"`
}

// RefPagAntecipado é uma nota de antecipação de pagamento.
type RefPagAntecipado struct {
	RefNFe string `xml:"refNFe" norm:"alnum"`
}

// IS é o Imposto Seletivo do item (TIS). O VBCIS, o PIS e o VIS andam juntos.
type IS struct {
	CSTIS        string         `xml:"CSTIS" norm:"num"`
	CClassTribIS string         `xml:"cClassTribIS" norm:"num"`
	VBCIS        *tipos.Decimal `xml:"vBCIS,omitempty" dec:"2"`
	PIS          *tipos.Decimal `xml:"pIS,omitempty" dec:"4"`
	// AdRemIS é a alíquota por unidade de medida.
	AdRemIS *tipos.Decimal `xml:"adRemIS,omitempty" dec:"4"`
	UTrib   string         `xml:"uTrib,omitempty"`
	QTrib   *tipos.Decimal `xml:"qTrib,omitempty" dec:"4"`
	VIS     *tipos.Decimal `xml:"vIS,omitempty" dec:"2"`
}

// IBSCBS é o grupo do IBS e da CBS do item (TTribNFe). Entre GIBSCBS, GTransfCred e GAjusteCompet vai no máximo um,
// e entre GCredPresOper e GCredPresIBSZFM também.
type IBSCBS struct {
	// CST é o código de situação tributária do IBS e da CBS, três dígitos.
	CST string `xml:"CST" norm:"num"`
	// CClassTrib é o código de classificação tributária, seis dígitos.
	CClassTrib string `xml:"cClassTrib" norm:"num"`
	// IndDoacao é "1" quando a operação é doação.
	IndDoacao string `xml:"indDoacao,omitempty"`
	// GIBSCBS traz bases, alíquotas e valores do regime regular.
	GIBSCBS *GIBSCBS `xml:"gIBSCBS,omitempty"`
	// GTransfCred é a transferência de crédito.
	GTransfCred *TransfCred `xml:"gTransfCred,omitempty"`
	// GAjusteCompet é o ajuste de competência.
	GAjusteCompet *AjusteCompet `xml:"gAjusteCompet,omitempty"`
	// GTribSN são o IBS e a CBS recolhidos dentro do Simples Nacional.
	GTribSN *TribSN `xml:"gTribSN,omitempty"`
	// GEstornoCred é o estorno de crédito.
	GEstornoCred *EstornoCred `xml:"gEstornoCred,omitempty"`
	// GCredPresOper é o crédito presumido da operação.
	GCredPresOper *CredPresOper `xml:"gCredPresOper,omitempty"`
	// GCredPresIBSZFM é o crédito presumido de IBS na Zona Franca de Manaus.
	GCredPresIBSZFM *CredPresIBSZFM `xml:"gCredPresIBSZFM,omitempty"`
}

// GIBSCBS são a base, o IBS da UF e do município e a CBS (TCIBS_NFe).
type GIBSCBS struct {
	VBC tipos.Decimal `xml:"vBC" dec:"2"`
	// GRedBC é a redução da base, só para bens de capital usados ([BemDeCapitalUsado] e [RevendaBemDeCapital]).
	GRedBC  *RedBC `xml:"gRedBC,omitempty"`
	GIBSUF  IBSUF  `xml:"gIBSUF"`
	GIBSMun IBSMun `xml:"gIBSMun"`
	// VIBS é a soma do IBS da UF e do município, menos o crédito presumido que se abate (códigos 04, 07 e 11).
	VIBS tipos.Decimal `xml:"vIBS" dec:"2"`
	GCBS CBS           `xml:"gCBS"`
	// GTribRegular é a tributação regular, quando a operação tem tratamento diferenciado.
	GTribRegular *TribRegular `xml:"gTribRegular,omitempty"`
	// GTribCompraGov é a tributação na compra governamental.
	GTribCompraGov *TribCompraGov `xml:"gTribCompraGov,omitempty"`
}

// RedBC é a redução da base de cálculo (gRedBC). Informe ao menos um dos valores.
type RedBC struct {
	VRedBCIBS *tipos.Decimal `xml:"vRedBCIBS,omitempty" dec:"2"`
	VRedBCCBS *tipos.Decimal `xml:"vRedBCCBS,omitempty" dec:"2"`
}

// IBSUF é o IBS da unidade da federação.
type IBSUF struct {
	PIBSUF   tipos.Decimal `xml:"pIBSUF" dec:"4"`
	GDif     *Diferimento  `xml:"gDif,omitempty"`
	GDevTrib *DevTributo   `xml:"gDevTrib,omitempty"`
	GRed     *Reducao      `xml:"gRed,omitempty"`
	VIBSUF   tipos.Decimal `xml:"vIBSUF" dec:"2"`
}

// IBSMun é o IBS do município.
type IBSMun struct {
	PIBSMun  tipos.Decimal `xml:"pIBSMun" dec:"4"`
	GDif     *Diferimento  `xml:"gDif,omitempty"`
	GDevTrib *DevTributo   `xml:"gDevTrib,omitempty"`
	GRed     *Reducao      `xml:"gRed,omitempty"`
	VIBSMun  tipos.Decimal `xml:"vIBSMun" dec:"2"`
}

// CBS é a contribuição sobre bens e serviços.
type CBS struct {
	PCBS tipos.Decimal `xml:"pCBS" dec:"4"`
	// IndTransicao408 é "1" no fornecimento tributado pelo PIS e pela COFINS (art. 408 da LC 214/2025).
	IndTransicao408 string       `xml:"indTransicao408,omitempty"`
	GDif            *Diferimento `xml:"gDif,omitempty"`
	GDevTrib        *DevTributo  `xml:"gDevTrib,omitempty"`
	GRed            *Reducao     `xml:"gRed,omitempty"`
	// GALCZFMCBS é a CBS nas áreas de livre comércio e na Zona Franca de Manaus.
	GALCZFMCBS *ALCZFMCBS    `xml:"gALCZFMCBS,omitempty"`
	VCBS       tipos.Decimal `xml:"vCBS" dec:"2"`
}

// Diferimento é o diferimento do tributo (TDif).
type Diferimento struct {
	PDif tipos.Decimal `xml:"pDif" dec:"4"`
	VDif tipos.Decimal `xml:"vDif" dec:"2"`
}

// DevTributo é a devolução de tributo (TDevTrib).
type DevTributo struct {
	PDevTrib *tipos.Decimal `xml:"pDevTrib,omitempty" dec:"4"`
	VDevTrib tipos.Decimal  `xml:"vDevTrib" dec:"2"`
}

// Reducao é a redução de alíquota (TRed).
type Reducao struct {
	PRedAliq  tipos.Decimal `xml:"pRedAliq" dec:"4"`
	PAliqEfet tipos.Decimal `xml:"pAliqEfet" dec:"4"`
}

// ALCZFMCBS é a CBS nas áreas de livre comércio e na Zona Franca de Manaus (TALCZFMCBS_NFe).
type ALCZFMCBS struct {
	// TpALCZFMCBS é o tipo da operação: 1 ou 2.
	TpALCZFMCBS string `xml:"tpALCZFMCBS"`
	// NProcSuframa é o número do processo na SUFRAMA.
	NProcSuframa    string        `xml:"nProcSuframa,omitempty"`
	PAliqEfetRegCBS tipos.Decimal `xml:"pAliqEfetRegCBS" dec:"4"`
	VTribRegCBS     tipos.Decimal `xml:"vTribRegCBS" dec:"2"`
}

// TribRegular é a tributação regular de referência (TTribRegular).
type TribRegular struct {
	CSTReg             string        `xml:"CSTReg" norm:"num"`
	CClassTribReg      string        `xml:"cClassTribReg" norm:"num"`
	PAliqEfetRegIBSUF  tipos.Decimal `xml:"pAliqEfetRegIBSUF" dec:"4"`
	VTribRegIBSUF      tipos.Decimal `xml:"vTribRegIBSUF" dec:"2"`
	PAliqEfetRegIBSMun tipos.Decimal `xml:"pAliqEfetRegIBSMun" dec:"4"`
	VTribRegIBSMun     tipos.Decimal `xml:"vTribRegIBSMun" dec:"2"`
	PAliqEfetRegCBS    tipos.Decimal `xml:"pAliqEfetRegCBS" dec:"4"`
	VTribRegCBS        tipos.Decimal `xml:"vTribRegCBS" dec:"2"`
}

// TribCompraGov é a tributação na compra governamental (TTribCompraGov).
type TribCompraGov struct {
	PAliqIBSUF  tipos.Decimal `xml:"pAliqIBSUF" dec:"4"`
	VTribIBSUF  tipos.Decimal `xml:"vTribIBSUF" dec:"2"`
	PAliqIBSMun tipos.Decimal `xml:"pAliqIBSMun" dec:"4"`
	VTribIBSMun tipos.Decimal `xml:"vTribIBSMun" dec:"2"`
	PAliqCBS    tipos.Decimal `xml:"pAliqCBS" dec:"4"`
	VTribCBS    tipos.Decimal `xml:"vTribCBS" dec:"2"`
}

// TransfCred é a transferência de crédito (TTransfCred).
type TransfCred struct {
	// CompetApur é o ano e o mês da apuração, AAAA-MM.
	CompetApur string        `xml:"competApur"`
	VIBS       tipos.Decimal `xml:"vIBS" dec:"2"`
	VCBS       tipos.Decimal `xml:"vCBS" dec:"2"`
}

// AjusteCompet é o ajuste de competência (TAjusteCompet).
type AjusteCompet struct {
	// CompetApur é o ano e o mês da apuração, AAAA-MM.
	CompetApur string        `xml:"competApur"`
	VIBS       tipos.Decimal `xml:"vIBS" dec:"2"`
	VCBS       tipos.Decimal `xml:"vCBS" dec:"2"`
}

// TribSN são o IBS e a CBS de quem os recolhe pelo Simples Nacional (TTribSN).
type TribSN struct {
	// GIBSSN falta quando o emitente passou do sublimite (CRT 2) e recolhe o IBS pelo regime regular.
	GIBSSN *IBSSN `xml:"gIBSSN,omitempty"`
	GCBSSN CBSSN  `xml:"gCBSSN"`
}

// IBSSN é o IBS dentro do Simples Nacional.
type IBSSN struct {
	PIBSSN tipos.Decimal `xml:"pIBSSN" dec:"4"`
	VIBSSN tipos.Decimal `xml:"vIBSSN" dec:"2"`
}

// CBSSN é a CBS dentro do Simples Nacional.
type CBSSN struct {
	PCBSSN tipos.Decimal `xml:"pCBSSN" dec:"4"`
	VCBSSN tipos.Decimal `xml:"vCBSSN" dec:"2"`
}

// EstornoCred é o estorno de crédito de IBS e CBS (TEstornoCred_NFe).
type EstornoCred struct {
	VIBSEstCred tipos.Decimal `xml:"vIBSEstCred" dec:"2"`
	VCBSEstCred tipos.Decimal `xml:"vCBSEstCred" dec:"2"`
	// DPerda é a data do perecimento, da perda, do roubo ou do furto.
	DPerda *tipos.Data `xml:"dPerda,omitempty"`
}

// CredPresOper é o crédito presumido da operação (TCredPresOper).
type CredPresOper struct {
	VBCCredPres tipos.Decimal `xml:"vBCCredPres" dec:"2"`
	// CCredPres é o código do crédito presumido, dois dígitos.
	CCredPres string `xml:"cCredPres" norm:"num"`
	// XDecPag é a declaração de pagamento ao fornecedor: vazio ou [DeclaracaoPagamentoFornecedor].
	XDecPag      string    `xml:"xDecPag,omitempty" norm:"-"`
	GIBSCredPres *CredPres `xml:"gIBSCredPres,omitempty"`
	GCBSCredPres *CredPres `xml:"gCBSCredPres,omitempty"`
}

// CredPres é o crédito presumido de um tributo (TCredPres): exatamente um dos dois valores.
type CredPres struct {
	PCredPres tipos.Decimal  `xml:"pCredPres" dec:"4"`
	VCredPres *tipos.Decimal `xml:"vCredPres,omitempty" dec:"2"`
	// VCredPresCondSus é o crédito em condição suspensiva.
	VCredPresCondSus *tipos.Decimal `xml:"vCredPresCondSus,omitempty" dec:"2"`
}

// CredPresIBSZFM é o crédito presumido de IBS na Zona Franca de Manaus (TCredPresIBSZFM).
type CredPresIBSZFM struct {
	// CompetApur é o ano e o mês da apuração, AAAA-MM.
	CompetApur string `xml:"competApur"`
	// TpCredPresIBSZFM é a classificação do art. 450, § 1º, da LC 214/2025: 0 a 4.
	TpCredPresIBSZFM string        `xml:"tpCredPresIBSZFM"`
	VCredPresIBSZFM  tipos.Decimal `xml:"vCredPresIBSZFM" dec:"2"`
}

// CompraGov identifica a compra governamental (TCompraGov), no grupo ide.
type CompraGov struct {
	// TpEnteGov é o tipo do ente governamental.
	TpEnteGov string `xml:"tpEnteGov"`
	// PRedutor é o percentual de redução de alíquota da compra governamental.
	PRedutor tipos.Decimal `xml:"pRedutor" dec:"4"`
	// TpOperGov é o tipo da operação com o ente governamental.
	TpOperGov string `xml:"tpOperGov"`
	// RefDFeAnt são as chaves dos documentos anteriores relacionados.
	RefDFeAnt []string `xml:"refDFeAnt,omitempty" norm:"alnum"`
}

// ISTot é o total do Imposto Seletivo.
type ISTot struct {
	VIS tipos.Decimal `xml:"vIS" dec:"2"`
}

// IBSCBSTot são os totais do IBS e da CBS (TIBSCBSMonoTot), somados por [NFe.CalcularTotais].
type IBSCBSTot struct {
	VBCIBSCBS tipos.Decimal `xml:"vBCIBSCBS" dec:"2"`
	GIBS      *IBSTot       `xml:"gIBS,omitempty"`
	GCBS      *CBSTot       `xml:"gCBS,omitempty"`
	// GEstornoCred é o total dos estornos de crédito; o DPerda não existe no total.
	GEstornoCred *EstornoCredTot `xml:"gEstornoCred,omitempty"`
	GTribSN      *TribSNTot      `xml:"gTribSN,omitempty"`
}

// IBSTot é o total do IBS.
type IBSTot struct {
	GIBSUF           IBSUFTot      `xml:"gIBSUF"`
	GIBSMun          IBSMunTot     `xml:"gIBSMun"`
	VIBS             tipos.Decimal `xml:"vIBS" dec:"2"`
	VCredPres        tipos.Decimal `xml:"vCredPres" dec:"2"`
	VCredPresCondSus tipos.Decimal `xml:"vCredPresCondSus" dec:"2"`
}

// IBSUFTot é o total do IBS da unidade da federação.
type IBSUFTot struct {
	VDif     tipos.Decimal `xml:"vDif" dec:"2"`
	VDevTrib tipos.Decimal `xml:"vDevTrib" dec:"2"`
	VIBSUF   tipos.Decimal `xml:"vIBSUF" dec:"2"`
}

// IBSMunTot é o total do IBS do município.
type IBSMunTot struct {
	VDif     tipos.Decimal `xml:"vDif" dec:"2"`
	VDevTrib tipos.Decimal `xml:"vDevTrib" dec:"2"`
	VIBSMun  tipos.Decimal `xml:"vIBSMun" dec:"2"`
}

// CBSTot é o total da CBS.
type CBSTot struct {
	VDif             tipos.Decimal `xml:"vDif" dec:"2"`
	VDevTrib         tipos.Decimal `xml:"vDevTrib" dec:"2"`
	VCBS             tipos.Decimal `xml:"vCBS" dec:"2"`
	VCredPres        tipos.Decimal `xml:"vCredPres" dec:"2"`
	VCredPresCondSus tipos.Decimal `xml:"vCredPresCondSus" dec:"2"`
}

// EstornoCredTot é o total dos estornos de crédito.
type EstornoCredTot struct {
	VIBSEstCred tipos.Decimal `xml:"vIBSEstCred" dec:"2"`
	VCBSEstCred tipos.Decimal `xml:"vCBSEstCred" dec:"2"`
}

// TribSNTot são os totais do IBS e da CBS dentro do Simples Nacional.
type TribSNTot struct {
	VIBSSN tipos.Decimal `xml:"vIBSSN" dec:"2"`
	VCBSSN tipos.Decimal `xml:"vCBSSN" dec:"2"`
}

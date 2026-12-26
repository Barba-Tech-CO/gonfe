package cte

// TextoObrigatorioHomologacao é a razão social que o ambiente de homologação exige no remetente, no expedidor, no
// recebedor e no destinatário do CT-e, como no MOC 4.00, Anexo I (regras das rejeições 646, 647, 648 e 649).
const TextoObrigatorioHomologacao = "CTE EMITIDO EM AMBIENTE DE HOMOLOGACAO - SEM VALOR FISCAL"

// AjustarParaHomologacao aplica a exigência de conteúdo do ambiente de homologação: o xNome de cada parte presente
// (rem, exped, receb, dest) passa a ser [TextoObrigatorioHomologacao]. O tomador de fora das partes (toma4) e o
// emitente não mudam.
//
// A função não faz nada quando o ambiente do conhecimento é produção, o que a torna segura de chamar sempre:
//
//	c.InfCte.Ide.TpAmb = ambienteConfigurado
//	cte.AjustarParaHomologacao(c)
func AjustarParaHomologacao(c *CTe) {
	if c == nil || c.InfCte.Ide.TpAmb != Homologacao {
		return
	}
	inf := &c.InfCte
	if inf.Rem != nil {
		inf.Rem.XNome = TextoObrigatorioHomologacao
	}
	if inf.Exped != nil {
		inf.Exped.XNome = TextoObrigatorioHomologacao
	}
	if inf.Receb != nil {
		inf.Receb.XNome = TextoObrigatorioHomologacao
	}
	if inf.Dest != nil {
		inf.Dest.XNome = TextoObrigatorioHomologacao
	}
}

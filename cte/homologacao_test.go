package cte_test

import (
	"testing"

	"github.com/sisgt-sistemas/gonfe/cte"
)

// Em homologação, as quatro partes saem com o literal que a SEFAZ exige (rejeições 646 a 649); em produção, nada muda.
func TestAjustarParaHomologacao(t *testing.T) {
	c := conhecimentoExemplo()
	c.InfCte.Exped = &cte.Exped{XNome: "EXPEDIDOR"}
	c.InfCte.Receb = &cte.Receb{XNome: "RECEBEDOR"}
	emitente := c.InfCte.Emit.XNome
	cte.AjustarParaHomologacao(c)
	for parte, nome := range map[string]string{
		"rem": c.InfCte.Rem.XNome, "exped": c.InfCte.Exped.XNome, "receb": c.InfCte.Receb.XNome, "dest": c.InfCte.Dest.XNome,
	} {
		if nome != cte.TextoObrigatorioHomologacao {
			t.Errorf("%s.xNome = %q", parte, nome)
		}
	}
	if c.InfCte.Emit.XNome != emitente {
		t.Errorf("o emitente mudou: %q", c.InfCte.Emit.XNome)
	}

	producao := conhecimentoExemplo()
	producao.InfCte.Ide.TpAmb = cte.Producao
	nome := producao.InfCte.Rem.XNome
	cte.AjustarParaHomologacao(producao)
	if producao.InfCte.Rem.XNome != nome {
		t.Errorf("em produção o remetente mudou: %q", producao.InfCte.Rem.XNome)
	}
	cte.AjustarParaHomologacao(nil)
}

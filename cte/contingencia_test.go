package cte_test

import (
	"strings"
	"testing"

	"github.com/sisgt-sistemas/gonfe/cte"
	"github.com/sisgt-sistemas/gonfe/tipos"
)

func temErro(erros error, campo string) bool {
	return erros != nil && strings.Contains(erros.Error(), campo)
}

// A data de entrada e a justificativa vão só na contingência offline (NT 2026.004, G008 e G009): a SVC não as leva
// (o 586 recusaria), e a offline não sai sem elas.
func TestEntradaEmContingenciaSoNaOffline(t *testing.T) {
	svc := conhecimentoExemplo()
	svc.InfCte.Ide.TpEmis = cte.EmissaoSVCSP
	if err := svc.Validar(); temErro(err, "ide.dhCont") || temErro(err, "ide.xJust") {
		t.Fatalf("a SVC pediu a entrada em contingência: %v", err)
	}
	svc.InfCte.Ide.XJust = "SEFAZ de origem fora do ar"
	if err := svc.Validar(); !temErro(err, "ide.xJust") {
		t.Fatalf("a SVC aceitou a justificativa: %v", err)
	}

	offline := conhecimentoExemplo()
	offline.InfCte.Ide.TpEmis = cte.EmissaoContingenciaOffline
	if err := offline.Validar(); !temErro(err, "ide.dhCont") || !temErro(err, "ide.xJust") {
		t.Fatalf("a offline saiu sem a entrada: %v", err)
	}
	quando := tipos.DH("2026-12-15T10:00:00-03:00")
	offline.InfCte.Ide.DhCont, offline.InfCte.Ide.XJust = &quando, "SEFAZ de origem fora do ar desde as 9h"
	if err := offline.Validar(); temErro(err, "ide.dhCont") || temErro(err, "ide.xJust") {
		t.Fatalf("a offline completa foi recusada: %v", err)
	}
}

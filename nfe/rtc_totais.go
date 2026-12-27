package nfe

import "github.com/Barba-Tech-CO/gonfe/tipos"

// calcularTotaisRTC soma o Imposto Seletivo, o IBS e a CBS dos itens (regras W31 a W60 da NT 2025.002 e W59h a W59j da
// NT 2026.005). Cada grupo só existe quando algum item o tem. As regras não excluem o item com indTot zero.
func (n *NFe) calcularTotaisRTC() {
	total := &n.InfNFe.Total
	total.ISTot, total.IBSCBSTot, total.VNFTot = nil, nil, nil

	temVItem := len(n.InfNFe.Det) > 0
	var vNFTot tipos.Decimal
	for i := range n.InfNFe.Det {
		det := &n.InfNFe.Det[i]
		if det.VItem == nil {
			temVItem = false
		}
		vNFTot = vNFTot.Somar(valor(det.VItem))
		if is := det.Imposto.IS; is != nil {
			if total.ISTot == nil {
				total.ISTot = &ISTot{VIS: tipos.NovoDecimal(0, 2)}
			}
			somarEm(&total.ISTot.VIS, valor(is.VIS))
		}
		if g := det.Imposto.IBSCBS; g != nil {
			if total.IBSCBSTot == nil {
				total.IBSCBSTot = &IBSCBSTot{VBCIBSCBS: tipos.NovoDecimal(0, 2)}
			}
			total.IBSCBSTot.somar(g)
		}
	}
	// O vNFTot é a soma do vItem (regra W60-10): sem o vItem em todos os itens, ele não existe.
	if temVItem {
		total.VNFTot = tipos.Ptr(vNFTot.ComCasas(2))
	}
}

// somar acrescenta um item aos totais.
func (t *IBSCBSTot) somar(g *IBSCBS) {
	if g.GIBSCBS != nil || g.GCredPresOper != nil {
		if t.GIBS == nil {
			t.GIBS, t.GCBS = &IBSTot{}, &CBSTot{}
		}
	}
	if r := g.GIBSCBS; r != nil {
		somarEm(&t.VBCIBSCBS, r.VBC)
		somarSubgrupos(&t.GIBS.GIBSUF.VDif, &t.GIBS.GIBSUF.VDevTrib, r.GIBSUF.GDif, r.GIBSUF.GDevTrib)
		somarEm(&t.GIBS.GIBSUF.VIBSUF, r.GIBSUF.VIBSUF)
		somarSubgrupos(&t.GIBS.GIBSMun.VDif, &t.GIBS.GIBSMun.VDevTrib, r.GIBSMun.GDif, r.GIBSMun.GDevTrib)
		somarEm(&t.GIBS.GIBSMun.VIBSMun, r.GIBSMun.VIBSMun)
		somarEm(&t.GIBS.VIBS, r.VIBS)
		somarSubgrupos(&t.GCBS.VDif, &t.GCBS.VDevTrib, r.GCBS.GDif, r.GCBS.GDevTrib)
		somarEm(&t.GCBS.VCBS, r.GCBS.VCBS)
	}
	if c := g.GCredPresOper; c != nil {
		if p := c.GIBSCredPres; p != nil {
			somarEm(&t.GIBS.VCredPres, valor(p.VCredPres))
			somarEm(&t.GIBS.VCredPresCondSus, valor(p.VCredPresCondSus))
		}
		if p := c.GCBSCredPres; p != nil {
			somarEm(&t.GCBS.VCredPres, valor(p.VCredPres))
			somarEm(&t.GCBS.VCredPresCondSus, valor(p.VCredPresCondSus))
		}
	}
	if s := g.GTribSN; s != nil {
		if t.GTribSN == nil {
			t.GTribSN = &TribSNTot{}
		}
		if s.GIBSSN != nil {
			somarEm(&t.GTribSN.VIBSSN, s.GIBSSN.VIBSSN)
		}
		somarEm(&t.GTribSN.VCBSSN, s.GCBSSN.VCBSSN)
	}
	if est := g.GEstornoCred; est != nil {
		if t.GEstornoCred == nil {
			t.GEstornoCred = &EstornoCredTot{}
		}
		somarEm(&t.GEstornoCred.VIBSEstCred, est.VIBSEstCred)
		somarEm(&t.GEstornoCred.VCBSEstCred, est.VCBSEstCred)
	}
}

func somarSubgrupos(vDif, vDevTrib *tipos.Decimal, dif *Diferimento, dev *DevTributo) {
	if dif != nil {
		somarEm(vDif, dif.VDif)
	}
	if dev != nil {
		somarEm(vDevTrib, dev.VDevTrib)
	}
}

func somarEm(destino *tipos.Decimal, v tipos.Decimal) { *destino = destino.Somar(v) }

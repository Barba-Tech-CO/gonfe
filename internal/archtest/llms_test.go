package archtest

import (
	"flag"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// O llms.txt é o guia de uso para LLMs. Ele envelhece calado quando a API muda por nota técnica, então dois gates o
// prendem ao código: as receitas são cópias exatas dos trechos marcados de exemplos/transporte/main.go (que compila
// e cujo teste passa os documentos no esquema oficial), e todo identificador pacote.Nome citado existe.
const (
	guiaLLMs        = root + "/llms.txt"
	exemploDoGuia   = root + "/exemplos/transporte/main.go"
	marcaDoTrecho   = "<!-- trecho: "
	inicioDoTrecho  = "// llms:inicio "
	fimDoTrecho     = "// llms:fim"
	pacotesCitaveis = "certificado|chave|cte|cteos|ctesimp|danfe|dfe|evento|icpbrasil|mdfe|nfce|nfe|sefaz|tipos|uf|validacao|xmldsig|xsd"
)

// atualizarLLMs regrava os blocos do llms.txt a partir do exemplo: make llms.
var atualizarLLMs = flag.Bool("atualizar-llms", false, "regrava as receitas do llms.txt a partir do exemplo")

func TestLLMsTrazAsReceitasDoExemplo(t *testing.T) {
	guia := ler(t, guiaLLMs)
	trechos := trechosDoExemplo(t, ler(t, exemploDoGuia))
	if *atualizarLLMs {
		guia = regravarReceitas(t, guia, trechos)
		if err := os.WriteFile(guiaLLMs, []byte(guia), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	usados := map[string]bool{}
	for i, bloco := range strings.Split(guia, marcaDoTrecho)[1:] {
		nome, resto, ok := strings.Cut(bloco, " -->")
		if !ok {
			t.Fatalf("marca de trecho %d sem fechamento", i+1)
		}
		codigo, ok := blocoGo(resto)
		if !ok {
			t.Errorf("o trecho %q do llms.txt não é seguido de um bloco ```go", nome)
			continue
		}
		esperado, existe := trechos[nome]
		if !existe {
			t.Errorf("o llms.txt cita o trecho %q, que %s não marca", nome, exemploDoGuia)
			continue
		}
		usados[nome] = true
		if codigo != esperado {
			t.Errorf("o trecho %q do llms.txt difere do exemplo; copie de %s:\n%s", nome, exemploDoGuia, esperado)
		}
	}
	for nome := range trechos {
		if !usados[nome] {
			t.Errorf("o trecho %q do exemplo não está no llms.txt", nome)
		}
	}
}

func TestLLMsSoCitaIdentificadoresQueExistem(t *testing.T) {
	guia := ler(t, guiaLLMs)
	api := apiExportada(t)

	citacao := regexp.MustCompile(`\b(` + pacotesCitaveis + `)\.([A-Z]\w*)(?:\.([A-Z]\w*))?`)
	var faltam []string
	for _, m := range citacao.FindAllStringSubmatch(guia, -1) {
		pacote, nome, membro := m[1], m[2], m[3]
		if !api[pacote+"."+nome] {
			faltam = append(faltam, pacote+"."+nome)
			continue
		}
		// O membro só é conferido quando o nome é um tipo (uf.RS.Fuso é método de uma constante, não de um tipo).
		if membro != "" && api[pacote+"."+nome+"#tipo"] && !api[pacote+"."+nome+"."+membro] {
			faltam = append(faltam, pacote+"."+nome+"."+membro)
		}
	}
	if len(faltam) > 0 {
		sort.Strings(faltam)
		t.Errorf("o llms.txt cita identificadores que não existem:\n  %s", strings.Join(compactar(faltam), "\n  "))
	}
}

// regravarReceitas troca o bloco ```go que segue cada marca pelo trecho do exemplo.
func regravarReceitas(t *testing.T, guia string, trechos map[string]string) string {
	t.Helper()
	partes := strings.Split(guia, marcaDoTrecho)
	for i := 1; i < len(partes); i++ {
		nome, resto, _ := strings.Cut(partes[i], " -->")
		codigo, ok := blocoGo(resto)
		trecho, existe := trechos[nome]
		if !ok || !existe {
			continue // o teste aponta a marca sem bloco ou sem trecho
		}
		partes[i] = nome + " -->" + strings.Replace(resto, "```go\n"+codigo+"\n```", "```go\n"+trecho+"\n```", 1)
	}
	return strings.Join(partes, marcaDoTrecho)
}

// trechosDoExemplo lê os trechos entre as linhas "// llms:inicio <nome>" e "// llms:fim", sem as linhas em branco
// das pontas.
func trechosDoExemplo(t *testing.T, fonte string) map[string]string {
	t.Helper()
	trechos := map[string]string{}
	for _, parte := range strings.Split(fonte, "\n"+inicioDoTrecho)[1:] {
		nome, resto, _ := strings.Cut(parte, "\n")
		corpo, _, ok := strings.Cut("\n"+resto, "\n"+fimDoTrecho+"\n")
		if !ok {
			t.Fatalf("o trecho %q do exemplo não tem %q", nome, fimDoTrecho)
		}
		trechos[strings.TrimSpace(nome)] = strings.Trim(corpo, "\n")
	}
	if len(trechos) == 0 {
		t.Fatalf("%s não marca nenhum trecho", exemploDoGuia)
	}
	return trechos
}

// blocoGo devolve o conteúdo do primeiro bloco ```go, que precisa vir logo depois da marca.
func blocoGo(texto string) (string, bool) {
	texto = strings.TrimLeft(texto, "\n")
	if !strings.HasPrefix(texto, "```go\n") {
		return "", false
	}
	corpo, _, ok := strings.Cut(strings.TrimPrefix(texto, "```go\n"), "\n```")
	return corpo, ok
}

// apiExportada lista, dos pacotes públicos, "pacote.Nome" de cada declaração exportada, "pacote.Tipo#tipo" de cada
// tipo e "pacote.Tipo.Membro" de cada método e campo.
func apiExportada(t *testing.T) map[string]bool {
	t.Helper()
	api := map[string]bool{}
	for _, pacote := range strings.Split(pacotesCitaveis, "|") {
		fset := token.NewFileSet()
		arquivos, err := filepath.Glob(filepath.Join(root, pacote, "*.go"))
		if err != nil || len(arquivos) == 0 {
			t.Fatalf("pacote %s sem fontes: %v", pacote, err)
		}
		for _, caminho := range arquivos {
			if strings.HasSuffix(caminho, "_test.go") {
				continue
			}
			arquivo, err := parser.ParseFile(fset, caminho, nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			for _, decl := range arquivo.Decls {
				registrar(api, pacote, decl)
			}
		}
	}
	return api
}

func registrar(api map[string]bool, pacote string, decl ast.Decl) {
	switch d := decl.(type) {
	case *ast.FuncDecl:
		if d.Recv == nil {
			api[pacote+"."+d.Name.Name] = true
			return
		}
		if tipo := nomeDoReceptor(d.Recv.List[0].Type); tipo != "" {
			api[pacote+"."+tipo+"."+d.Name.Name] = true
		}
	case *ast.GenDecl:
		for _, spec := range d.Specs {
			switch s := spec.(type) {
			case *ast.TypeSpec:
				api[pacote+"."+s.Name.Name] = true
				api[pacote+"."+s.Name.Name+"#tipo"] = true
				if st, ok := s.Type.(*ast.StructType); ok {
					for _, campo := range st.Fields.List {
						for _, nome := range campo.Names {
							api[pacote+"."+s.Name.Name+"."+nome.Name] = true
						}
					}
				}
			case *ast.ValueSpec:
				for _, nome := range s.Names {
					api[pacote+"."+nome.Name] = true
				}
			}
		}
	}
}

func nomeDoReceptor(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.StarExpr:
		return nomeDoReceptor(e.X)
	case *ast.IndexExpr:
		return nomeDoReceptor(e.X)
	case *ast.Ident:
		return e.Name
	}
	return ""
}

func compactar(lista []string) []string {
	var unicos []string
	for i, item := range lista {
		if i == 0 || item != lista[i-1] {
			unicos = append(unicos, item)
		}
	}
	return unicos
}

func ler(t *testing.T, caminho string) string {
	t.Helper()
	dados, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatal(err)
	}
	return string(dados)
}

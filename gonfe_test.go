package gonfe_test

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/sisgt-sistemas/gonfe"
)

// A versão vem do VERSION, que só o commit de release muda: não envelhece como a constante antiga.
func TestVersaoAtualEhADoArquivo(t *testing.T) {
	arquivo, err := os.ReadFile("VERSION")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := gonfe.VersaoAtual(), strings.TrimSpace(string(arquivo)); got != want {
		t.Errorf("VersaoAtual() = %q, VERSION = %q", got, want)
	}
	if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(gonfe.VersaoAtual()) {
		t.Errorf("VersaoAtual() = %q, fora do SemVer", gonfe.VersaoAtual())
	}
}

// Command icpcheck confere as raízes embutidas no pacote icpbrasil contra o repositório do ITI: baixa o
// ACcompactado.zip, confere o SHA-512 que o ITI publica ao lado, acha as raízes ("Autoridade Certificadora Raiz
// Brasileira") e compara com as embutidas. Avisa raiz nova no ITI e raiz embutida que saiu do pacote; não reprova
// nada sozinho (depende da rede e do site do ITI): quem decide é quem lança. Roda em make icp-check e no release.
package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/sisgt-sistemas/gonfe/icpbrasil"
)

const (
	pacote = "https://acraiz.icpbrasil.gov.br/credenciadas/CertificadosAC-ICP-Brasil/ACcompactado.zip"
	resumo = "https://acraiz.icpbrasil.gov.br/credenciadas/CertificadosAC-ICP-Brasil/hashsha512.txt"
)

// conhecidas são as raízes do pacote do ITI deixadas de fora de propósito (icpbrasil/README.md), pela impressão
// SHA-256: não são de TLS. Raiz nova que não esteja aqui nem embutida é o aviso.
var conhecidas = map[string]string{
	"1406710058180fa4081aab3f246f1702429c552a11fa3143b84c88cb3ab8e5e7": "v11, assinatura de código",
	"3bdb9b509352f1d3d71c2bf64d9a38a4e6cebda27809d77f7ac476cbde6e314a": "v6, não usada em TLS",
	"5657e70580eb678983f3ed7dfce091d84cae6549389a47fccda8d0e4dc2cf576": "v7, não usada em TLS",
}

func main() {
	if err := conferir(os.Stdout); err != nil {
		_, _ = fmt.Fprintf(os.Stdout, "icp-check: não foi possível conferir (%v). As raízes embutidas seguem como estão.\n", err)
	}
}

func baixar(ctx context.Context, url string) ([]byte, error) {
	pedido, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resposta, err := http.DefaultClient.Do(pedido)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resposta.Body.Close() }()
	if resposta.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s respondeu %d", url, resposta.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resposta.Body, 20<<20))
}

func conferir(saida io.Writer) error {
	ctx, cancelar := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancelar()
	dados, err := baixar(ctx, pacote)
	if err != nil {
		return err
	}
	publicado, err := baixar(ctx, resumo)
	if err != nil {
		return err
	}
	soma := sha512.Sum512(dados)
	if !strings.Contains(strings.ToLower(string(publicado)), hex.EncodeToString(soma[:])) {
		return fmt.Errorf("o SHA-512 do pacote não confere com o publicado pelo ITI")
	}
	leitor, err := zip.NewReader(bytes.NewReader(dados), int64(len(dados)))
	if err != nil {
		return err
	}
	noITI := map[string]*x509.Certificate{}
	for _, arquivo := range leitor.File {
		aberto, err := arquivo.Open()
		if err != nil {
			continue
		}
		conteudo, _ := io.ReadAll(aberto)
		_ = aberto.Close()
		if bloco, _ := pem.Decode(conteudo); bloco != nil {
			conteudo = bloco.Bytes
		}
		c, err := x509.ParseCertificate(conteudo)
		if err != nil || !strings.HasPrefix(c.Subject.CommonName, "Autoridade Certificadora Raiz Brasileira") {
			continue
		}
		s := sha256.Sum256(c.Raw)
		noITI[hex.EncodeToString(s[:])] = c
	}
	embutidas, err := icpbrasil.Raizes()
	if err != nil {
		return err
	}
	temos := map[string]*x509.Certificate{}
	for _, c := range embutidas {
		s := sha256.Sum256(c.Raw)
		temos[hex.EncodeToString(s[:])] = c
	}
	var novas, saiu []string
	for impressao, c := range noITI {
		if temos[impressao] == nil && conhecidas[impressao] == "" && c.NotAfter.After(time.Now()) {
			novas = append(novas, fmt.Sprintf("%s (até %s, SHA-256 %s)", c.Subject.CommonName, c.NotAfter.Format("02/01/2006"), impressao))
		}
	}
	for impressao, c := range temos {
		if noITI[impressao] == nil {
			saiu = append(saiu, c.Subject.CommonName)
		}
	}
	sort.Strings(novas)
	sort.Strings(saiu)
	_, _ = fmt.Fprintf(saida, "icp-check: pacote do ITI conferido (SHA-512), %d raízes nele, %d embutidas, %d fora de propósito.\n",
		len(noITI), len(embutidas), len(conhecidas))
	for _, n := range novas {
		_, _ = fmt.Fprintf(saida, "  raiz no ITI que não está embutida: %s — conferir se é de TLS e, se for, embutir (icpbrasil/README.md)\n", n)
	}
	for _, s := range saiu {
		_, _ = fmt.Fprintf(saida, "  raiz embutida que saiu do pacote do ITI: %s — conferir se foi revogada\n", s)
	}
	if len(novas) == 0 && len(saiu) == 0 {
		_, _ = fmt.Fprintln(saida, "  as raízes embutidas são as do ITI: nada a fazer.")
	}
	return nil
}

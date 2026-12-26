// Package icpbrasil traz as raízes da ICP-Brasil que os servidores das SEFAZ usam no TLS. Elas não estão no
// repositório de autoridades do sistema (o do Mozilla, que as imagens e o Go usam): sem elas, a conexão com o
// autorizador falha com "certificate signed by unknown authority", antes de qualquer mensagem.
//
// As raízes são as do repositório oficial do ITI, conferidas por dois canais (o certificado avulso e o pacote
// ACcompactado.zip, este pelo SHA-512 que o ITI publica); origem e impressões em README.md.
package icpbrasil

import (
	"crypto/x509"
	"embed"
	"encoding/pem"
	"fmt"
	"io/fs"
	"sync"
)

//go:embed raizes/*.pem
var raizes embed.FS

// Raizes devolve as raízes embutidas da ICP-Brasil.
func Raizes() ([]*x509.Certificate, error) {
	arquivos, err := fs.Glob(raizes, "raizes/*.pem")
	if err != nil {
		return nil, err
	}
	certificados := make([]*x509.Certificate, 0, len(arquivos))
	for _, nome := range arquivos {
		dados, err := raizes.ReadFile(nome)
		if err != nil {
			return nil, err
		}
		bloco, _ := pem.Decode(dados)
		if bloco == nil || bloco.Type != "CERTIFICATE" {
			return nil, fmt.Errorf("icpbrasil: %s não é um certificado PEM", nome)
		}
		certificado, err := x509.ParseCertificate(bloco.Bytes)
		if err != nil {
			return nil, fmt.Errorf("icpbrasil: %s: %w", nome, err)
		}
		certificados = append(certificados, certificado)
	}
	return certificados, nil
}

var (
	pool     *x509.CertPool
	poolErro error
	poolUma  sync.Once
)

// Pool devolve as autoridades do sistema somadas às raízes da ICP-Brasil, para o RootCAs da conexão com a SEFAZ. O
// pool é montado uma vez e compartilhado: não o altere.
func Pool() (*x509.CertPool, error) {
	poolUma.Do(func() {
		base, err := x509.SystemCertPool()
		if err != nil || base == nil {
			// Sem repositório do sistema (imagem mínima), só as raízes da ICP-Brasil.
			base = x509.NewCertPool()
		}
		certificados, err := Raizes()
		if err != nil {
			poolErro = err
			return
		}
		for _, c := range certificados {
			base.AddCert(c)
		}
		pool = base
	})
	return pool, poolErro
}

// Package ber converte BER em DER: o comprimento indefinido vira definido e a string construída (o OCTET STRING em
// pedaços) vira primitiva, com os pedaços concatenados. Arquivos PKCS#12 exportados pelo Windows e por várias
// autoridades certificadoras vêm em BER, e o encoding/asn1 só lê DER.
//
// A conversão não reordena SET OF nem normaliza valores: só a forma do comprimento e das strings construídas, o que
// basta para o encoding/asn1 ler o que o OpenSSL lê.
package ber

import (
	"errors"
	"fmt"
)

// ErrMalformado é o BER que não se lê: comprimento além dos dados, fim de conteúdo faltando, tag truncada.
var ErrMalformado = errors.New("ber: codificação malformada")

// profundidadeMaxima limita o aninhamento, contra entrada hostil.
const profundidadeMaxima = 64

// DER devolve a mesma estrutura em DER. Entrada já em DER volta igual.
func DER(dados []byte) ([]byte, error) {
	saida, resto, err := elemento(dados, 0)
	if err != nil {
		return nil, err
	}
	if len(resto) != 0 {
		return nil, fmt.Errorf("%w: %d bytes depois do elemento", ErrMalformado, len(resto))
	}
	return saida, nil
}

// elemento converte o primeiro elemento de dados e devolve o resto.
func elemento(dados []byte, profundidade int) (der, resto []byte, err error) {
	if profundidade > profundidadeMaxima {
		return nil, nil, fmt.Errorf("%w: aninhamento além de %d", ErrMalformado, profundidadeMaxima)
	}
	tag, dados, err := lerTag(dados)
	if err != nil {
		return nil, nil, err
	}
	construido := tag[0]&0x20 != 0
	if len(dados) == 0 {
		return nil, nil, fmt.Errorf("%w: comprimento ausente", ErrMalformado)
	}
	var conteudo []byte
	if dados[0] == 0x80 {
		// Comprimento indefinido: só em construído, e o conteúdo vai até o fim de conteúdo (00 00).
		if !construido {
			return nil, nil, fmt.Errorf("%w: comprimento indefinido em tipo primitivo", ErrMalformado)
		}
		dados = dados[1:]
		var filhos [][]byte
		for {
			if len(dados) < 2 {
				return nil, nil, fmt.Errorf("%w: fim de conteúdo ausente", ErrMalformado)
			}
			if dados[0] == 0 && dados[1] == 0 {
				dados = dados[2:]
				break
			}
			var filho []byte
			if filho, dados, err = elemento(dados, profundidade+1); err != nil {
				return nil, nil, err
			}
			filhos = append(filhos, filho)
		}
		return montar(tag, filhos), dados, nil
	}
	n, dados, err := lerComprimento(dados)
	if err != nil {
		return nil, nil, err
	}
	if n > len(dados) {
		return nil, nil, fmt.Errorf("%w: comprimento %d além dos %d bytes", ErrMalformado, n, len(dados))
	}
	conteudo, resto = dados[:n], dados[n:]
	if !construido {
		return codificar(tag, conteudo), resto, nil
	}
	var filhos [][]byte
	for len(conteudo) > 0 {
		var filho []byte
		if filho, conteudo, err = elemento(conteudo, profundidade+1); err != nil {
			return nil, nil, err
		}
		filhos = append(filhos, filho)
	}
	return montar(tag, filhos), resto, nil
}

// montar codifica um construído com os filhos já em DER. A string construída universal (BIT, OCTET e as de texto) vira
// primitiva com o conteúdo dos pedaços concatenado; o resto continua construído.
func montar(tag []byte, filhos [][]byte) []byte {
	if len(tag) == 1 && tag[0]&0xC0 == 0 && stringConstruida(tag[0]&0x1F) {
		var conteudo []byte
		for _, filho := range filhos {
			_, depoisDaTag, _ := lerTag(filho)
			n, valor, _ := lerComprimento(depoisDaTag)
			if tag[0]&0x1F == 0x03 && len(conteudo) > 0 && n > 0 {
				// BIT STRING: só o primeiro pedaço leva o byte de bits não usados.
				valor = valor[1:n]
			} else {
				valor = valor[:n]
			}
			conteudo = append(conteudo, valor...)
		}
		return codificar([]byte{tag[0] &^ 0x20}, conteudo)
	}
	var conteudo []byte
	for _, filho := range filhos {
		conteudo = append(conteudo, filho...)
	}
	return codificar(tag, conteudo)
}

// stringConstruida diz se o número da tag universal é de um tipo string, que o DER sempre codifica primitivo.
func stringConstruida(numero byte) bool {
	switch numero {
	case 0x03, 0x04, 0x0C, 0x12, 0x13, 0x14, 0x15, 0x16, 0x19, 0x1A, 0x1B, 0x1C, 0x1E:
		return true
	}
	return false
}

func codificar(tag, conteudo []byte) []byte {
	saida := append([]byte(nil), tag...)
	saida = append(saida, comprimento(len(conteudo))...)
	return append(saida, conteudo...)
}

// comprimento é o comprimento definido na forma mínima do DER.
func comprimento(n int) []byte {
	if n < 0x80 {
		return []byte{byte(n)}
	}
	var bytes []byte
	for v := n; v > 0; v >>= 8 {
		bytes = append([]byte{byte(v)}, bytes...)
	}
	return append([]byte{0x80 | byte(len(bytes))}, bytes...)
}

// lerTag lê a tag inteira (a de mais de um byte também) e devolve os bytes dela e o resto.
func lerTag(dados []byte) (tag, resto []byte, err error) {
	if len(dados) == 0 {
		return nil, nil, fmt.Errorf("%w: tag ausente", ErrMalformado)
	}
	n := 1
	if dados[0]&0x1F == 0x1F {
		for {
			if n >= len(dados) {
				return nil, nil, fmt.Errorf("%w: tag truncada", ErrMalformado)
			}
			n++
			if dados[n-1]&0x80 == 0 {
				break
			}
		}
	}
	return dados[:n], dados[n:], nil
}

// lerComprimento lê o comprimento definido, curto ou longo.
func lerComprimento(dados []byte) (n int, resto []byte, err error) {
	if len(dados) == 0 {
		return 0, nil, fmt.Errorf("%w: comprimento ausente", ErrMalformado)
	}
	primeiro := dados[0]
	if primeiro < 0x80 {
		return int(primeiro), dados[1:], nil
	}
	quantos := int(primeiro & 0x7F)
	if quantos == 0 || quantos > 4 || quantos >= len(dados) {
		return 0, nil, fmt.Errorf("%w: comprimento longo inválido", ErrMalformado)
	}
	for _, b := range dados[1 : 1+quantos] {
		n = n<<8 | int(b)
	}
	return n, dados[1+quantos:], nil
}

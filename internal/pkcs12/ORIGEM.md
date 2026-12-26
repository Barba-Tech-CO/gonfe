# Origem

Cópia de `software.sslmate.com/src/go-pkcs12` v0.7.3 (BSD-3-Clause, `LICENSE` nesta pasta, com os avisos de copyright
originais), com duas mudanças, marcadas com `gonfe:` no código:

- `unmarshal` lê PKCS#12 em BER (comprimento indefinido, OCTET STRING em pedaços), convertendo para DER pelo
  `internal/ber` quando o `encoding/asn1` recusa. Muitos A1 brasileiros, exportados pelo Windows e por autoridades
  certificadoras, vêm assim, e a biblioteca original (até a v0.7.4) só lê DER.
- a chave PKCS#8 decifrada também é aceita em BER.

O MAC continua conferido sobre os bytes originais do conteúdo autenticado. Atualizar a cópia: trazer a versão nova e
reaplicar as duas mudanças.

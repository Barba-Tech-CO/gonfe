# Raízes da ICP-Brasil

Os servidores das SEFAZ apresentam certificados da cadeia ICP-Brasil, cuja raiz não está no repositório de
autoridades do sistema. O pacote `icpbrasil` embute as raízes usadas em TLS e as soma às do sistema
(`icpbrasil.Pool`); o cliente do `sefaz` as usa por padrão.

Origem: repositório oficial do ITI, <https://www.gov.br/iti/pt-br/assuntos/repositorio/repositorio-ac-raiz>, baixado em
14/11/2026 por dois canais, que conferem entre si:

1. o certificado avulso, `https://acraiz.icpbrasil.gov.br/credenciadas/RAIZ/ICP-Brasil<versão>.crt`;
2. o pacote `https://acraiz.icpbrasil.gov.br/credenciadas/CertificadosAC-ICP-Brasil/ACcompactado.zip`, conferido pelo
   `hashsha512.txt` publicado ao lado (`49c27502…3ae73040`).

| Arquivo | Certificado | SHA-256 do certificado (DER) | Validade |
|---|---|---|---|
| `raizes/ICP-Brasilv5.pem` | Autoridade Certificadora Raiz Brasileira v5 | `CA:A5:3F:C6:09:1C:69:51:88:7C:97:6E:37:8F:6E:F8:9A:A6:37:7C:55:D9:7B:64:75:42:2B:71:ED:7E:9B:17` | até 02/03/2029 |
| `raizes/ICP-Brasilv10.pem` | Autoridade Certificadora Raiz Brasileira v10 (SSL) | `6E:0B:FF:06:9A:26:99:4C:15:DE:2C:48:88:CC:54:AF:84:88:2E:54:95:B7:FB:F6:6B:E9:CC:FF:EC:74:89:F6` | até 01/07/2032 |
| `raizes/ICP-Brasilv12.pem` | Autoridade Certificadora Raiz Brasileira v12 | `D8:47:8E:37:CE:19:C6:90:CF:65:73:81:E6:8F:E6:00:E4:E1:A0:42:53:68:30:F0:68:47:E0:3E:55:4C:4B:01` | até 22/10/2037 |

Ficaram de fora: a v11 (assinatura de código), a v6 e a v7 (não usadas em TLS), as vencidas e revogadas, e a v13, que
o pacote ainda não traz (só um canal a confirma). Raiz nova entra com os dois canais conferidos, a impressão nesta
tabela e no `TestRaizesConferidas`.

## Quando atualizar

- **Vencimento:** `TestRaizesNaoVencemTaoCedo` reprova o `make ci` um ano antes de alguma raiz embutida vencer.
- **Raiz nova ou revogada:** `make icp-check` baixa o pacote do ITI, confere o SHA-512 publicado e compara as raízes;
  roda também em `make release-dry` e `make release`. Avisa, não reprova: raiz nova de TLS entra conferida pelos dois
  canais, com a impressão nesta tabela (`TestREADMEListaAsRaizes` confere o inventário).

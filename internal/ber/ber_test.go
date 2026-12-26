package ber

import (
	"bytes"
	"encoding/asn1"
	"encoding/hex"
	"errors"
	"testing"
)

func h(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// O comprimento indefinido vira definido, e o OCTET STRING em pedaços vira um só, como num PKCS#12 do Windows:
// SEQUENCE (indefinido) { INTEGER 3, [0] (indefinido) { OCTET STRING construído { "ab", "cd" } } }.
func TestDERConverteComprimentoIndefinidoEStringConstruida(t *testing.T) {
	entrada := h(t, "3080"+"020103"+"a080"+"2480"+"04026162"+"04026364"+"0000"+"0000"+"0000")
	got, err := DER(entrada)
	if err != nil {
		t.Fatal(err)
	}
	want := h(t, "300b"+"020103"+"a006"+"040461626364")
	if !bytes.Equal(got, want) {
		t.Fatalf("got %x, want %x", got, want)
	}
	var v struct {
		Version int
		Content []byte `asn1:"tag:0,explicit"`
	}
	if _, err := asn1.Unmarshal(got, &v); err != nil || v.Version != 3 || string(v.Content) != "abcd" {
		t.Fatalf("encoding/asn1 did not read the DER: %+v %v", v, err)
	}
}

// DER entra e sai igual; o comprimento longo é escrito na forma mínima.
func TestDERMantemOQueJaEDER(t *testing.T) {
	longo := append(h(t, "0481c8"), bytes.Repeat([]byte{0x41}, 200)...)
	for _, entrada := range [][]byte{h(t, "300602010302017f"), longo} {
		got, err := DER(entrada)
		if err != nil || !bytes.Equal(got, entrada) {
			t.Fatalf("%x became %x (%v)", entrada, got, err)
		}
	}
	// O mesmo conteúdo em comprimento longo desnecessário volta na forma mínima.
	got, err := DER(h(t, "04810141"))
	if err != nil || !bytes.Equal(got, h(t, "040141")) {
		t.Fatalf("got %x (%v)", got, err)
	}
}

// BIT STRING em pedaços: só o primeiro byte de bits não usados fica.
func TestDERJuntaBitStringEmPedacos(t *testing.T) {
	got, err := DER(h(t, "2380"+"030200ff"+"030200aa"+"0000"))
	if err != nil || !bytes.Equal(got, h(t, "030300ffaa")) {
		t.Fatalf("got %x (%v)", got, err)
	}
}

func TestDERRecusaOMalformado(t *testing.T) {
	for nome, entrada := range map[string]string{
		"sem fim de conteúdo":              "308002010",
		"comprimento além dos dados":       "3005020103",
		"indefinido em primitivo":          "0480616200",
		"sobra depois do elemento":         "020103ff",
		"vazio":                            "",
		"comprimento longo de cinco bytes": "0485ffffffffff",
	} {
		entrada := entrada
		if len(entrada)%2 == 1 {
			entrada += "0"
		}
		if _, err := DER(h(t, entrada)); !errors.Is(err, ErrMalformado) {
			t.Errorf("%s: %v", nome, err)
		}
	}
	profundo := bytes.Repeat([]byte{0x30, 0x80}, profundidadeMaxima+2)
	if _, err := DER(profundo); !errors.Is(err, ErrMalformado) {
		t.Errorf("deep nesting: %v", err)
	}
}

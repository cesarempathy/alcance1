package report

import (
	"strings"
	"testing"
)

// winansi: tabla de conversión UTF-8 → WinAnsi/CP1252. El bug de fondo:
// gofpdf v2 con core fonts NO convierte solo; un "—" UTF-8 se escribía como
// bytes crudos (E2 80 94) y el PDF se leía "â€”" en cualquier visor.
func TestWinansi(t *testing.T) {
	casos := []struct {
		nombre  string
		entrada string
		quiero  string
	}{
		{"ASCII pasa intacto", "abc 123 ok", "abc 123 ok"},
		{"em dash", "a—b", "a\x97b"},
		{"en dash", "a–b", "a\x96b"},
		{"acento agudo español", "Metalmecánica", "Metalmec\xe1nica"},
		{"euro", "€", "\x80"},
		{"tres puntos", "…", "\x85"},
		{"comillas latinas", "\u00AB\u201D", "\xab\x94"},
		{"apostrofo curva", "\u2018x\u2019", "\x92x\x92"},
		{"fuera de rango se sustituye", "🔥", "?"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := winansi(c.entrada)
			if got != c.quiero {
				t.Errorf("winansi(%q) = %q, quería %q", c.entrada, []byte(got), []byte(c.quiero))
			}
		})
	}
}

// TestWinansiSinBytesCrudosUTF8: ninguna cadena convertida puede contener
// bytes de secuencias UTF-8 residuales (C3 xx acentos, E2 80 xx guiones) ni
// el mojibake característico.
func TestWinansiSinBytesCrudosUTF8(t *testing.T) {
	muestras := []string{
		"Huella de carbono — Alcance 1",
		"Metalmecánica Demo S.L. — ejercicio 2025",
		"gasoil_c (litros) — caldera + maquinaria",
		"Fugas r410a (10% de 50 kg carga)",
		"Metodología: GHG Protocol Corporate Standard, alcance 1",
	}
	for _, s := range muestras {
		got := winansi(s)
		for _, b := range []byte(got) {
			if b >= 0xC3 && b < 0xE0 {
				t.Fatalf("byte UTF-8 residual 0x%02X en %q", b, got)
			}
		}
		if strings.Contains(got, "â") || strings.Contains(got, "Ã") {
			t.Fatalf("mojibake en %q", got)
		}
	}
}

package report

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/cesarempathy/alcance1/internal/calc"
	"github.com/jung-kurt/gofpdf/v2"
)

const emailContacto = "hola@ecopunk.es"

// winansi convierte UTF-8 a WinAnsi/CP1252: el encoding que esperan los core
// fonts de PDF (Helvetica). gofpdf v2 no lo hace solo: con un core font, un
// em dash UTF-8 (E2 80 94) queda como bytes crudos y se ve "â€”" en cualquier
// visor. Fuera de rango → '?', nunca bytes crudos (regla: mejor leerse mal
// que romperse).
func winansi(s string) string {
	var b []byte
	for _, r := range s {
		switch {
		case r < 0x100:
			b = append(b, byte(r))
		default:
			switch r {
			case 0x20AC: // €
				b = append(b, 0x80)
			case 0x2026: // …
				b = append(b, 0x85)
			case 0x2013: // –
				b = append(b, 0x96)
			case 0x2014: // —
				b = append(b, 0x97)
			case 0x2018, 0x2019: // ' '
				b = append(b, 0x92)
			case 0x201C, 0x201D: // " "
				if r == 0x201C {
					b = append(b, 0x93)
				} else {
					b = append(b, 0x94)
				}
			case 0x2122: // ®
				b = append(b, 0x99)
			default:
				b = append(b, '?')
			}
		}
	}
	return string(b)
}

// Escribir: genera result.json, respuesta.txt e informe.pdf en dir.
func Escribir(dir string, r calc.Resultado) (map[string]string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}

	// 1. result.json (trazabilidad completa)
	jsonPath := filepath.Join(dir, "result.json")
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(jsonPath, append(data, '\n'), 0o644); err != nil {
		return nil, err
	}

	// 2. respuesta.txt (pegable en el cuestionario)
	txtPath := filepath.Join(dir, "respuesta.txt")
	if err := os.WriteFile(txtPath, []byte(respuestaTexto(r)), 0o644); err != nil {
		return nil, err
	}

	// 3. informe.pdf (una página)
	pdfPath := filepath.Join(dir, "informe.pdf")
	if err := pdf(r, pdfPath); err != nil {
		return nil, err
	}

	return map[string]string{
		"result.json":   jsonPath,
		"respuesta.txt": txtPath,
		"informe.pdf":   pdfPath,
	}, nil
}

func respuestaTexto(r calc.Resultado) string {
	var b []byte
	t := func(s string) { b = append(b, []byte(s+"\n")...) }

	t(fmt.Sprintf("%s — Huella de carbono, alcance 1, ejercicio %d", r.Empresa, r.Año))
	t("==========================================================")
	t("")
	t("Emisiones alcance 1 (tCO2e) por categoría:")
	actual := map[string]float64{}
	orden := []string{}
	for _, l := range r.Lineas {
		if _, visto := actual[l.Categoria]; !visto {
			orden = append(orden, l.Categoria)
		}
		actual[l.Categoria] += l.EmisionesKG
	}
	for _, cat := range orden {
		t(fmt.Sprintf("  %s: %.2f", cat, actual[cat]/1000))
	}
	t(fmt.Sprintf("TOTAL ALCANCE 1: %.2f tCO2e", r.TotalKg/1000))
	t("")
	t("Metodología: " + r.Metodologia)
	t("Generado con alcance1 v1 — hecho en Luarca, Asturias. Contacto: " + emailContacto)
	return string(b)
}

func pdf(r calc.Resultado, path string) error {
	p := gofpdf.New("P", "mm", "A4", "")
	p.SetTitle(winansi(fmt.Sprintf("Alcance 1 — %s %d", r.Empresa, r.Año)), false)
	p.AddPage()

	p.SetFont("Helvetica", "B", 18)
	p.CellFormat(0, 12, winansi("Huella de carbono — Alcance 1"), "LT", 1, "L", false, 0, "")
	p.SetFont("Helvetica", "", 11)
	p.CellFormat(0, 8, winansi(fmt.Sprintf("%s — ejercicio %d", r.Empresa, r.Año)), "L", 1, "L", false, 0, "")
	p.Ln(4)

	p.SetFont("Helvetica", "B", 10)
	p.CellFormat(80, 8, winansi("Descripción"), "1", 0, "L", false, 0, "")
	p.CellFormat(45, 8, "Factor", "1", 0, "L", false, 0, "")
	p.CellFormat(30, 8, "kg CO2e", "1", 1, "R", false, 0, "")
	p.SetDrawColor(180, 180, 180)
	p.Line(10, p.GetY(), 200, p.GetY())
	p.Ln(1)

	p.SetFont("Helvetica", "", 9)
	for _, l := range r.Lineas {
		p.CellFormat(80, 7, winansi(l.Descripcion), "L", 0, "L", false, 0, "")
		p.CellFormat(45, 7, winansi(l.Factor), "L", 0, "L", false, 0, "")
		p.CellFormat(30, 7, fmt.Sprintf("%.2f", l.EmisionesKG), "L", 1, "R", false, 0, "")
	}

	p.Ln(3)
	p.SetFont("Helvetica", "B", 11)
	p.CellFormat(0, 9, winansi(fmt.Sprintf("TOTAL ALCANCE 1: %.2f tCO2e", r.TotalKg/1000)), "L", 1, "L", false, 0, "")
	p.Ln(5)

	p.SetFont("Helvetica", "", 8)
	p.MultiCell(190, 5, winansi("Metodología: "+r.Metodologia), "0", "L", false)
	p.Ln(3)
	p.SetFont("Helvetica", "I", 9)
	p.CellFormat(0, 6, winansi("Este cálculo cubre el alcance 1. El alcance 2 (electricidad) y la"), "L", 1, "L", false, 0, "")
	p.CellFormat(0, 6, winansi("validación para el cuestionario de su cliente están disponibles bajo petición:"), "L", 1, "L", false, 0, "")
	p.CellFormat(0, 6, emailContacto, "L", 1, "L", false, 0, "")
	p.Ln(4)
	p.SetFont("Helvetica", "", 8)
	p.CellFormat(0, 5, winansi("Generado con alcance1 v1 — hecho en Luarca, Asturias"), "L", 0, "L", false, 0, "")

	return p.OutputFileAndClose(path)
}

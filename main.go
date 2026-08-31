// alcance1 — calcula el alcance 1 de la huella de carbono de una empresa
// con factores oficiales españoles (MITECO/IPCC AR6) y da la respuesta
// lista para el cuestionario de sostenibilidad de su cliente.
//
// Uso:
//
//	alcance1 calc inventario.json [-o salida/]
//
// Salida: result.json (trazabilidad), respuesta.txt (pegable), informe.pdf.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/cesarempathy/alcance1/internal/calc"
	"github.com/cesarempathy/alcance1/internal/report"
)

const usage = `alcance1 v1 — huella de carbono alcance 1 (factores MITECO 2025 / IPCC AR6)

Uso:
  alcance1 calc inventario.json [-o DIR]

  Lee el inventario JSON, calcula las emisiones y escribe en DIR
  (por defecto ./salida):
    result.json   desglose con trazabilidad de factores
    respuesta.txt texto plano listo para pegar en el cuestionario
    informe.pdf   una página con metodología citada

Ejemplo de inventario.json:
  {
    "empresa": "Nombre Industrial S.L.",
    "año": 2025,
    "combustión": [
      {"tipo": "gasoil_c", "unidad": "litros", "cantidad": 12000, "nota": "caldera"},
      {"tipo": "gas_natural", "unidad": "kwh_pcs", "cantidad": 40000}
    ],
    "flota": [
      {"tipo": "gasoil_a", "unidad": "litros", "cantidad": 3500, "nota": "flota diésel"}
    ],
    "frio": [
      {"gas": "r410a", "fugas_pct": 10, "carga_kg": 50}
    ]
  }

Tipos de combustible válidos: gasoil_a, gasoil_c, gasolina_95, gasolina_98,
gas_natural (unidad kwh_pcs). Gases válidos: r134a, r32, r407c, r410a, r404a, sf6.
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}

	switch os.Args[1] {
	case "calc":
		if err := runCalc(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	case "help", "-h", "--help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "subcomando desconocido %q\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
}

func runCalc(args []string) error {
	// Go's flag stops at the first positional, so split flags/positional first.
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "-o" || a == "--o" {
			if i+1 >= len(args) {
				return fmt.Errorf("-o necesita un valor")
			}
			flags = append(flags, a, args[i+1])
			i++
		} else if len(a) > 1 && a[0] == '-' {
			flags = append(flags, a)
		} else {
			pos = append(pos, a)
		}
	}
	fs := flag.NewFlagSet("calc", flag.ExitOnError)
	out := fs.String("o", "salida", "directorio de salida")
	fs.Parse(flags)
	if len(pos) != 1 {
		return fmt.Errorf("falta el archivo de inventario (usage: alcance1 calc inventario.json [-o DIR])")
	}
	archivo := pos[0]

	raw, err := os.ReadFile(archivo)
	if err != nil {
		return fmt.Errorf("no se puede leer %s: %w", archivo, err)
	}

	var inv calc.Inventario
	if err := json.Unmarshal(raw, &inv); err != nil {
		return fmt.Errorf("JSON inválido en %s: %w", filepath.Base(archivo), err)
	}

	res, err := calc.Calcular(inv)
	if err != nil {
		return err
	}

	paths, err := report.Escribir(*out, res)
	if err != nil {
		return fmt.Errorf("escribiendo salida: %w", err)
	}

	fmt.Printf("%s — alcance 1, ejercicio %d: %.2f tCO2e\n", res.Empresa, res.Año, res.TotalKg/1000)
	for _, l := range res.Lineas {
		fmt.Printf("  %-52s %10.2f kg CO2e\n", l.Descripcion, l.EmisionesKG)
	}
	for _, p := range paths {
		fmt.Println(" →", p)
	}
	return nil
}

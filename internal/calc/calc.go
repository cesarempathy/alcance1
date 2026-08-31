package calc

import (
	"fmt"
	"math"

	"github.com/cesarempathy/alcance1/internal/factors"
)

// Inventario: datos de entrada (JSON).
type Inventario struct {
	Empresa    string      `json:"empresa"`
	Año        int         `json:"año"`
	Combustion []Actividad `json:"combustión,omitempty"`
	Flota      []Actividad `json:"flota,omitempty"`
	Frio       []Fuga      `json:"frio,omitempty"`
}

// Actividad: un dato de actividad con su combustible.
//
// Unidades válidas por combustible:
//   - gasoil_a, gasoil_c, gasolina_95, gasolina_98: "litros"
//   - gas_natural: "kwh_pcs" (factor en kg CO2e/kWh PCS)
type Actividad struct {
	Tipo     string  `json:"tipo"`
	Unidad   string  `json:"unidad"`
	Cantidad float64 `json:"cantidad"`
	Nota     string  `json:"nota,omitempty"`
}

// Fuga: fuga anual de fluido refrigerante (alcance 1, categoría fugal).
type Fuga struct {
	Gas      string  `json:"gas"` // p. ej. "r410a"
	FugasPct float64 `json:"fugas_pct"`
	CargaKg  float64 `json:"carga_kg"`
}

// Linea: un resultado calculado con trazabilidad.
type Linea struct {
	Descripcion string  `json:"descripcion"`
	Categoria   string  `json:"categoria"`
	Factor      string  `json:"factor"`
	Fuente      string  `json:"fuente"`
	EmisionesKG float64 `json:"emisiones_kg"`
}

// Resultado: salida completa.
type Resultado struct {
	Empresa     string  `json:"empresa"`
	Año         int     `json:"año"`
	Lineas      []Linea `json:"lineas"`
	TotalKg     float64 `json:"total_kg"`
	Metodologia string  `json:"metodologia"`
}

// Metodologia — línea citable en respuesta.txt, result.json e informe.pdf
// (spec-alcance1.md, regla 4: el informe debe decir qué edición de factores usó).
const Metodologia = "GHG Protocol Corporate Standard, alcance 1 (combustión estacionaria, flota propia, fugas de refrigerantes). Factores: " + factors.Edicion + " (combustibles y flota), GWP a 100 años IPCC AR6 (refrigerantes). Cálculo: alcance1 v1."

// Calcular: actividad × factor, por línea, y total.
func Calcular(inv Inventario) (Resultado, error) {
	if inv.Empresa == "" {
		return Resultado{}, fmt.Errorf("falta el campo \"empresa\"")
	}
	if inv.Año < 2000 || inv.Año > 2100 {
		return Resultado{}, fmt.Errorf("año inválido: %d", inv.Año)
	}

	res := Resultado{Empresa: inv.Empresa, Año: inv.Año, Metodologia: Metodologia}

	// Combustión estacionaria y flota: misma tabla de factores.
	tags := []struct {
		tags   []Actividad
		nombre string
	}{
		{inv.Combustion, "Combustión estacionaria"},
		{inv.Flota, "Flota propia"},
	}
	for _, t := range tags {
		for i, a := range t.tags {
			if err := validarActividad(a); err != nil {
				return Resultado{}, fmt.Errorf("%s [%d]: %w", t.nombre, i+1, err)
			}
			f, err := factors.Combustible(a.Tipo)
			if err != nil {
				return Resultado{}, fmt.Errorf("%s [%d]: %w", t.nombre, i+1, err)
			}
			emisiones := a.Cantidad * f.Valor
			desc := fmt.Sprintf("%s (%s) — %s", a.Tipo, a.Unidad, a.Nota)
			if a.Nota == "" {
				desc = fmt.Sprintf("%s (%s)", a.Tipo, a.Unidad)
			}
			res.Lineas = append(res.Lineas, Linea{
				Descripcion: desc,
				Categoria:   t.nombre,
				Factor:      fmt.Sprintf("%.3f %s", f.Valor, f.Unidad),
				Fuente:      f.Fuente,
				EmisionesKG: round2(emisiones),
			})
		}
	}

	// Fugas de refrigerantes: carga × % fugas × GWP.
	for i, f := range inv.Frio {
		gwp, ok := factors.GWP(f.Gas)
		if !ok {
			return Resultado{}, fmt.Errorf("frio [%d]: gas desconocido %q", i+1, f.Gas)
		}
		if f.FugasPct < 0 || f.FugasPct > 100 {
			return Resultado{}, fmt.Errorf("frio [%d]: fugas_pct fuera de [0,100]", i+1)
		}
		if f.CargaKg < 0 {
			return Resultado{}, fmt.Errorf("frio [%d]: carga_kg negativa", i+1)
		}
		emisiones := f.CargaKg * (f.FugasPct / 100) * gwp
		res.Lineas = append(res.Lineas, Linea{
			Descripcion: fmt.Sprintf("Fugas %s (%.0f%% de %.0f kg carga)", f.Gas, f.FugasPct, f.CargaKg),
			Categoria:   "Fugas de refrigerantes",
			Factor:      fmt.Sprintf("GWP100 %s = %.0f (IPCC AR6)", f.Gas, gwp),
			Fuente:      "IPCC AR6 — GWP a 100 años",
			EmisionesKG: round2(emisiones),
		})
	}

	if len(res.Lineas) == 0 {
		return Resultado{}, fmt.Errorf("el inventario está vacío: al menos una línea de combustión, flota o frio")
	}
	for _, l := range res.Lineas {
		res.TotalKg += l.EmisionesKG
	}
	res.TotalKg = round2(res.TotalKg)
	return res, nil
}

func validarActividad(a Actividad) error {
	if a.Tipo == "" {
		return fmt.Errorf("falta \"tipo\"")
	}
	if a.Cantidad <= 0 {
		return fmt.Errorf("cantidad debe ser > 0")
	}
	if _, err := factors.Combustible(a.Tipo); err != nil {
		return err
	}
	unidadEsperada := "litros"
	if a.Tipo == "gas_natural" {
		unidadEsperada = "kwh_pcs"
	}
	if a.Unidad != unidadEsperada {
		return fmt.Errorf("unidad %q no válida para %s (esperado: %q)", a.Unidad, a.Tipo, unidadEsperada)
	}
	return nil
}

func round2(x float64) float64 {
	return math.Round(x*100) / 100
}
